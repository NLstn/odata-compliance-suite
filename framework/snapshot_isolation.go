package framework

import (
	"fmt"
	"net/http"
	"net/url"
	"time"
)

// CheckSnapshotIsolation verifies the unsupported response or checks that a
// continuation remains stable after an external write. It never mutates seed data.
func CheckSnapshotIsolation(ctx *TestContext, header, maxVersion string) error {
	version := Header{Key: "OData-MaxVersion", Value: maxVersion}
	headers := []Header{version, {Key: header, Value: "snapshot"}}
	probe, err := ctx.GET("/Products?$top=1", headers...)
	if err != nil {
		return err
	}
	if probe.StatusCode == http.StatusPreconditionFailed {
		if err := ctx.AssertODataError(probe, http.StatusPreconditionFailed, ""); err != nil {
			return err
		}
		return checkRejectedSnapshotWrite(ctx, headers, version)
	}
	if err := ctx.AssertStatusCode(probe, http.StatusOK); err != nil {
		return err
	}

	prefix := fmt.Sprintf("SnapshotFixture%d", time.Now().UnixNano())
	var ids [2]string
	for i := range ids {
		resp, err := ctx.POST("/Products", map[string]any{
			"Name": fmt.Sprintf("%s%d", prefix, i), "Price": 1.0, "Status": 1,
		}, version, Header{Key: "Prefer", Value: "return=representation"})
		if err != nil {
			return err
		}
		if err := ctx.AssertStatusCode(resp, http.StatusCreated); err != nil {
			return err
		}
		var entity struct{ ID string }
		if err := ctx.GetJSON(resp, &entity); err != nil {
			return err
		}
		if entity.ID == "" {
			return fmt.Errorf("created snapshot fixture has no ID")
		}
		ids[i] = entity.ID
		defer func(id string) {
			_, _ = ctx.DELETE(fmt.Sprintf("/Products(%s)", id), version)
		}(entity.ID)
	}

	q := url.Values{"$filter": {"startswith(Name,'" + prefix + "')"}, "$orderby": {"Name"}, "$top": {"2"}}
	preference := "maxpagesize=1"
	if maxVersion == "4.0" {
		preference = "odata." + preference
	}
	resp, err := ctx.GET("/Products?"+q.Encode(), append(headers, Header{Key: "Prefer", Value: preference})...)
	if err != nil {
		return err
	}
	if err := ctx.AssertStatusCode(resp, http.StatusOK); err != nil {
		return err
	}
	type product struct{ ID string }
	var page struct {
		Value      []product
		NextLink   string `json:"@odata.nextLink"`
		NextLink41 string `json:"@nextLink"`
	}
	if err := ctx.GetJSON(resp, &page); err != nil {
		return err
	}
	next := page.NextLink
	if next == "" {
		next = page.NextLink41
	}
	if len(page.Value) == 2 && page.Value[0].ID == ids[0] && page.Value[1].ID == ids[1] && next == "" {
		return ctx.Skip("service did not split the fixture into pages")
	}
	if len(page.Value) != 1 || page.Value[0].ID != ids[0] || next == "" {
		return fmt.Errorf("expected first snapshot fixture and a continuation, got %+v", page)
	}
	dropped, err := ctx.DELETE(fmt.Sprintf("/Products(%s)", ids[1]), version)
	if err != nil {
		return err
	}
	if err := ctx.AssertStatusCode(dropped, http.StatusNoContent); err != nil {
		return err
	}
	// The protocol says clients need not repeat the isolation header.
	resp, err = ctx.GETNextLink(next, version)
	if err != nil {
		return err
	}
	if resp.StatusCode == http.StatusGone || resp.StatusCode == http.StatusNotFound {
		return nil // the snapshot is no longer available
	}
	if err := ctx.AssertStatusCode(resp, http.StatusOK); err != nil {
		return err
	}
	var continuation struct{ Value []product }
	if err := ctx.GetJSON(resp, &continuation); err != nil {
		return err
	}
	if len(continuation.Value) != 1 || continuation.Value[0].ID != ids[1] {
		return fmt.Errorf("snapshot continuation lost the fixture deleted after page one: got %+v", continuation.Value)
	}
	return nil
}

// A request rejected for unsupported isolation must not reach the write path.
func checkRejectedSnapshotWrite(ctx *TestContext, headers []Header, version Header) error {
	name := fmt.Sprintf("RejectedSnapshot%d", time.Now().UnixNano())
	resp, err := ctx.POST("/Products", map[string]any{"Name": name, "Price": 1.0, "Status": 1}, headers...)
	if err != nil {
		return err
	}
	query := url.Values{"$filter": {"Name eq '" + name + "'"}}
	read, err := ctx.GET("/Products?"+query.Encode(), version)
	if err != nil {
		return err
	}
	if err := ctx.AssertStatusCode(read, http.StatusOK); err != nil {
		return err
	}
	var result struct{ Value []struct{ ID string } }
	if err := ctx.GetJSON(read, &result); err != nil {
		return err
	}
	if len(result.Value) != 0 {
		for _, row := range result.Value {
			if row.ID != "" {
				_, _ = ctx.DELETE(fmt.Sprintf("/Products(%s)", row.ID), version)
			}
		}
		return fmt.Errorf("snapshot request wrote %d rows despite unsupported isolation (POST status %d)", len(result.Value), resp.StatusCode)
	}
	return ctx.AssertODataError(resp, http.StatusPreconditionFailed, "")
}
