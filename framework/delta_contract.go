package framework

import (
	"fmt"
	"net/url"
	"strings"
)

func DeltaContractTests(version, spec string) *TestSuite {
	suite := NewTestSuite("Delta link and deletion contract ("+version+")", "Follow opaque links and verify version-specific deleted entity representation at every metadata level.", spec)
	max := Header{Key: "OData-MaxVersion", Value: version}
	getControl := func(body map[string]interface{}, name string) interface{} {
		if v, ok := body["@odata."+name]; ok {
			return v
		}
		if version != "4.0" {
			return body["@"+name]
		}
		return nil
	}
	for _, level := range []string{"minimal", "full", "none"} {
		suite.AddTestWithCapabilities("delta_"+level, "Track creation, update and deletion across opaque continuation links ("+level+")", []RequiredCapability{Require(CapInsert, "Products"), Require(CapUpdate, "Products"), Require(CapDelete, "Products")}, func(ctx *TestContext) error {
			accept := Header{Key: "Accept", Value: "application/json;odata.metadata=" + level}
			prefer := Header{Key: "Prefer", Value: "odata.track-changes"}
			follow := func(r *HTTPResponse, extra ...Header) ([]map[string]interface{}, string, error) {
				entries := []map[string]interface{}{}
				for pages := 0; ; pages++ {
					if e := ctx.AssertStatusCode(r, 200); e != nil {
						return nil, "", e
					}
					if e := ctx.AssertHeader(r, "OData-Version", version); e != nil {
						return nil, "", e
					}
					var b map[string]interface{}
					if e := ctx.GetJSON(r, &b); e != nil {
						return nil, "", e
					}
					rows, ok := b["value"].([]interface{})
					if !ok {
						return nil, "", fmt.Errorf("missing delta value collection")
					}
					for _, raw := range rows {
						row, ok := raw.(map[string]interface{})
						if !ok {
							return nil, "", fmt.Errorf("invalid delta entry")
						}
						entries = append(entries, row)
					}
					next, _ := getControl(b, "nextLink").(string)
					delta, _ := getControl(b, "deltaLink").(string)
					if next == "" {
						if delta == "" {
							return nil, "", fmt.Errorf("final page is missing delta link")
						}
						return entries, delta, nil
					}
					if delta != "" {
						return nil, "", fmt.Errorf("partial page returned both next and delta links")
					}
					if pages >= 20 {
						return nil, "", fmt.Errorf("unexpected continuation chain")
					}
					var e error
					h := append([]Header{max, accept}, extra...)
					r, e = ctx.GETNextLink(next, h...)
					if e != nil {
						return nil, "", e
					}
				}
			}
			r, e := ctx.GET("/Products", max, accept, prefer)
			if e != nil {
				return e
			}
			if e = ctx.AssertStatusCode(r, 200); e != nil {
				return e
			}
			if !strings.Contains(strings.ToLower(r.Headers.Get("Preference-Applied")), "track-changes") {
				return fmt.Errorf("track-changes preference was not applied")
			}
			_, link, e := follow(r, prefer)
			if e != nil {
				return e
			}
			name := "Delta contract fixture " + version + " " + level
			created, e := ctx.POST("/Products", map[string]interface{}{"Name": name, "Price": 42.42, "Status": 1}, max)
			if e != nil {
				return e
			}
			if e = ctx.AssertStatusCode(created, 201); e != nil {
				return e
			}
			var product struct{ ID string }
			if e = ctx.GetJSON(created, &product); e != nil {
				return e
			}
			if product.ID == "" {
				return fmt.Errorf("created fixture missing ID")
			}
			path := "/Products(" + product.ID + ")"
			deleted := false
			defer func() {
				if !deleted {
					_, _ = ctx.DELETE(path, max, Header{Key: "If-Match", Value: "*"})
				}
			}()
			get := func(link string) ([]map[string]interface{}, string, error) {
				r, e := ctx.GETNextLink(link, max, accept)
				if e != nil {
					return nil, "", e
				}
				return follow(r)
			}
			entries, link, e := get(link)
			if e != nil {
				return e
			}
			if len(entries) != 1 || entries[0]["ID"] != product.ID || entries[0]["Name"] != name {
				return fmt.Errorf("wrong added entry: %v", entries)
			}
			// Patch only our newly created fixture. An existing resource's
			// unconditional concurrency semantics are tracked elsewhere.
			changedName := name + " updated"
			updated, e := ctx.PATCH(path, map[string]interface{}{"Name": changedName}, max, Header{Key: "If-Match", Value: "*"})
			if e != nil {
				return e
			}
			if updated.StatusCode != 200 && updated.StatusCode != 204 {
				return fmt.Errorf("update failed status %d", updated.StatusCode)
			}
			entries, link, e = get(link)
			if e != nil {
				return e
			}
			if len(entries) != 1 || entries[0]["ID"] != product.ID || entries[0]["Name"] != changedName {
				return fmt.Errorf("wrong updated entry: %v", entries)
			}
			removal, e := ctx.DELETE(path, max, Header{Key: "If-Match", Value: "*"})
			if e != nil {
				return e
			}
			if e = ctx.AssertStatusCode(removal, 204); e != nil {
				return e
			}
			deleted = true
			entries, link, e = get(link)
			if e != nil {
				return e
			}
			if len(entries) != 1 {
				return fmt.Errorf("expected exactly one deletion, got %v", entries)
			}
			entry := entries[0]
			if version == "4.0" {
				context, _ := entry["@odata.context"].(string)
				if !strings.HasSuffix(context, "#Products/$deletedEntity") {
					return fmt.Errorf("4.0 deleted entry missing deleted-entity context: %v", entry)
				}
				id, _ := entry["id"].(string)
				u, e := url.Parse(id)
				if e != nil || !strings.HasSuffix("/"+strings.TrimPrefix(u.Path, "/"), path) {
					return fmt.Errorf("wrong deleted 4.0 entity id %q", id)
				}
				if _, ok := entry["@odata.removed"]; ok {
					return fmt.Errorf("4.0 deleted entry contains 4.01 removed control")
				}
				if reason, ok := entry["reason"]; ok && reason != "deleted" {
					return fmt.Errorf("wrong reason %v", reason)
				}
			} else {
				removed, ok := getControl(entry, "removed").(map[string]interface{})
				if !ok {
					return fmt.Errorf("missing removed control: %v", entry)
				}
				if reason, ok := removed["reason"]; ok && reason != "deleted" {
					return fmt.Errorf("wrong reason %v", reason)
				}
				if id, ok := getControl(entry, "id").(string); ok {
					u, e := url.Parse(id)
					if e != nil || !strings.HasSuffix("/"+strings.TrimPrefix(u.Path, "/"), path) {
						return fmt.Errorf("wrong removed ID %q", id)
					}
				} else if entry["ID"] != product.ID {
					return fmt.Errorf("deleted entry missing entity identity")
				}
				if level == "full" {
					context, _ := getControl(entry, "context").(string)
					if !strings.HasSuffix(context, "#Products/$deletedEntity") {
						return fmt.Errorf("full metadata deletion missing context")
					}
				}
			}
			entries, _, e = get(link)
			if e != nil {
				return e
			}
			if len(entries) != 0 {
				return fmt.Errorf("unexpected additional changes: %v", entries)
			}
			return nil
		})
	}
	return suite
}
