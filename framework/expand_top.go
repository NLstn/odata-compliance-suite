package framework

import (
	"fmt"
	"net/http"
	"net/url"
	"reflect"
	"strconv"
)

// CheckExpandedTopWithSelect verifies that a client limit is applied per
// parent even when either level of the response is projected.
func CheckExpandedTopWithSelect(ctx *TestContext, protocol string) error {
	expected := map[string][]string{
		"Laptop":         {"EN", "DE"},
		"Wireless Mouse": {"FR", "EN"},
	}
	for _, tc := range []struct {
		parentSelect bool
		childSelect  bool
		top          int
		metadata     string
		count        bool
	}{
		{true, true, 1, "minimal", false},
		{true, true, 1, "minimal", true},
		{true, false, 1, "minimal", false},
		{false, true, 1, "minimal", false},
		{false, false, 1, "minimal", false},
		{true, true, 0, "minimal", false},
		{true, true, 2, "minimal", false},
		{true, true, 1, "full", false},
		{true, true, 1, "none", false},
	} {
		opts := "$filter=LanguageKey ne 'ZZ';$orderby=LanguageKey desc;$top=" + strconv.Itoa(tc.top)
		if tc.childSelect {
			opts += ";$select=LanguageKey"
		}
		if tc.count {
			opts += ";$count=true"
		}
		q := url.Values{
			"$filter": {"Name eq 'Laptop' or Name eq 'Wireless Mouse'"},
			"$expand": {"Descriptions(" + opts + "),Category($select=Name)"},
		}
		if tc.parentSelect {
			q.Set("$select", "Name")
		}
		resp, err := ctx.GET("/Products?"+q.Encode(),
			Header{Key: "OData-MaxVersion", Value: protocol},
			Header{Key: "Accept", Value: "application/json;odata.metadata=" + tc.metadata},
		)
		if err != nil {
			return err
		}
		if err := ctx.AssertStatusCode(resp, http.StatusOK); err != nil {
			return err
		}
		if err := ctx.AssertHeader(resp, "OData-Version", protocol); err != nil {
			return err
		}
		var payload struct {
			NextLink      string `json:"@odata.nextLink"`
			ShortNextLink string `json:"@nextLink"`
			Value         []struct {
				Name                      string
				Descriptions              []struct{ LanguageKey string }
				DescriptionsNextLink      string `json:"Descriptions@odata.nextLink"`
				DescriptionsShortNextLink string `json:"Descriptions@nextLink"`
				DescriptionsCount         *int   `json:"Descriptions@odata.count"`
				DescriptionsShortCount    *int   `json:"Descriptions@count"`
				Category                  map[string]interface{}
			}
		}
		if err := ctx.GetJSON(resp, &payload); err != nil {
			return err
		}
		if len(payload.Value) == 0 || len(payload.Value) > len(expected) ||
			(len(payload.Value) < len(expected) && payload.NextLink == "" && payload.ShortNextLink == "") {
			return fmt.Errorf("want %d parent fixtures or a partial page with continuation, got %d", len(expected), len(payload.Value))
		}
		seen := make(map[string]bool)
		for _, product := range payload.Value {
			want, ok := expected[product.Name]
			if !ok || seen[product.Name] || product.Category == nil {
				return fmt.Errorf("unexpected or incomplete parent fixture %q", product.Name)
			}
			seen[product.Name] = true
			if tc.count {
				count := product.DescriptionsCount
				if count == nil {
					count = product.DescriptionsShortCount
				}
				if count == nil || *count != len(want) {
					return fmt.Errorf("%s: expanded count must include all %d matching descriptions before the client limit", product.Name, len(want))
				}
			}
			if product.Descriptions == nil {
				return fmt.Errorf("expected Descriptions array for %s", product.Name)
			}
			got := make([]string, len(product.Descriptions))
			for i, child := range product.Descriptions {
				got[i] = child.LanguageKey
			}
			// A server-driven page may be shorter than the client limit, but
			// it must still be a prefix of the ordered, limited collection.
			hasContinuation := product.DescriptionsNextLink != "" || product.DescriptionsShortNextLink != ""
			if len(got) == tc.top && hasContinuation {
				return fmt.Errorf("%s: final expanded page must not continue beyond client top %d", product.Name, tc.top)
			}
			if len(got) > tc.top || (len(got) < tc.top && !hasContinuation) ||
				!reflect.DeepEqual(got, want[:len(got)]) {
				return fmt.Errorf("%s in OData %s (parentSelect=%t childSelect=%t metadata=%s): nested $top=%d got %v, want %v", product.Name, protocol, tc.parentSelect, tc.childSelect, tc.metadata, tc.top, got, want[:tc.top])
			}
		}
	}
	return nil
}
