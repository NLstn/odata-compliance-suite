package framework

import (
	"fmt"
	"net/http"
)

// MutationPreconditionTests verifies ordinary conditional writes even when a
// resource does not advertise an ETag. Each case creates its own fixture.
func MutationPreconditionTests(version, spec string) *TestSuite {
	suite := NewTestSuite("Mutation preconditions ("+version+")", "Existence preconditions apply independently of ETag support.", spec)
	for _, tc := range []struct {
		name, method, header, value string
		success                     bool
	}{
		{"patch_none_match_any", "PATCH", "If-None-Match", "*", false},
		{"put_none_match_any", "PUT", "If-None-Match", "*", false},
		{"delete_none_match_any", "DELETE", "If-None-Match", "*", false},
		{"patch_match_tag", "PATCH", "If-Match", `"not-a-current-tag"`, false},
		{"put_match_tag", "PUT", "If-Match", `"not-a-current-tag"`, false},
		{"delete_match_tag", "DELETE", "If-Match", `"not-a-current-tag"`, false},
		{"patch_match_any", "PATCH", "If-Match", "*", true},
		{"put_match_any", "PUT", "If-Match", "*", true},
		{"delete_match_any", "DELETE", "If-Match", "*", true},
		{"patch_none_match_tag", "PATCH", "If-None-Match", `"not-a-current-tag"`, true},
	} {
		suite.AddTestWithCapabilities(tc.name, "Conditional "+tc.method+" on a fixture with no ETag", []RequiredCapability{
			Require(CapInsert, "Products"), Require(CapInsert, "ProductDescriptions"),
			Require(CapUpdate, "ProductDescriptions"), Require(CapDelete, "ProductDescriptions"),
		}, func(ctx *TestContext) error {
			max := Header{Key: "OData-MaxVersion", Value: version}
			created, err := ctx.POST("/Products", map[string]interface{}{"Name": "Conditional Write Fixture", "Price": 15, "Status": 1}, max)
			if err != nil {
				return err
			}
			if err = ctx.AssertStatusCode(created, 201); err != nil {
				return err
			}
			var parent struct{ ID string }
			if err = ctx.GetJSON(created, &parent); err != nil {
				return err
			}
			if parent.ID == "" {
				return fmt.Errorf("missing parent key")
			}
			parentPath := "/Products(" + parent.ID + ")"
			defer func() { _, _ = ctx.DELETE(parentPath, max, Header{Key: "If-Match", Value: "*"}) }()
			path := fmt.Sprintf("/ProductDescriptions(ProductID=%s,LanguageKey='ZA')", parent.ID)
			const original = "Before conditional write"
			payload := map[string]interface{}{"ProductID": parent.ID, "LanguageKey": "ZA", "Description": original}
			resp, err := ctx.POST("/ProductDescriptions", payload, max)
			if err != nil {
				return err
			}
			if err = ctx.AssertStatusCode(resp, 201); err != nil {
				return err
			}
			defer func() { _, _ = ctx.DELETE(path, max, Header{Key: "If-Match", Value: "*"}) }()
			read, err := ctx.GET(path, max)
			if err != nil {
				return err
			}
			if err = ctx.AssertStatusCode(read, 200); err != nil {
				return err
			}
			if read.Headers.Get("ETag") != "" {
				return fmt.Errorf("fixture unexpectedly advertises an ETag")
			}
			var before map[string]interface{}
			if err = ctx.GetJSON(read, &before); err != nil {
				return err
			}
			if before["Description"] != original {
				return fmt.Errorf("incorrect initial description")
			}
			// Composite-key DELETE must leave a sibling sharing one key intact.
			siblingPath := fmt.Sprintf("/ProductDescriptions(ProductID=%s,LanguageKey='ZB')", parent.ID)
			if tc.success && tc.method == "DELETE" {
				sibling, err := ctx.POST("/ProductDescriptions", map[string]interface{}{"ProductID": parent.ID, "LanguageKey": "ZB", "Description": "Sibling"}, max)
				if err != nil {
					return err
				}
				if err := ctx.AssertStatusCode(sibling, 201); err != nil {
					return err
				}
				defer func() { _, _ = ctx.DELETE(siblingPath, max, Header{Key: "If-Match", Value: "*"}) }()
			}
			header := Header{Key: tc.header, Value: tc.value}
			const changed = "After conditional write"
			switch tc.method {
			case "PATCH":
				resp, err = ctx.PATCH(path, map[string]interface{}{"Description": changed}, max, header)
			case "PUT":
				resp, err = ctx.PUT(path, map[string]interface{}{"Description": changed, "CustomName": "Fixture"}, max, header)
			case "DELETE":
				resp, err = ctx.DELETE(path, max, header)
			default:
				return fmt.Errorf("unsupported test method")
			}
			if err != nil {
				return err
			}
			if tc.success {
				if resp.StatusCode != 204 && (tc.method == "DELETE" || resp.StatusCode != 200) {
					return fmt.Errorf("existing resource should satisfy precondition, status %d: %s", resp.StatusCode, resp.Body)
				}
			} else if err = ctx.AssertStatusCode(resp, http.StatusPreconditionFailed); err != nil {
				return err
			}
			read, err = ctx.GET(path, max)
			if err != nil {
				return err
			}
			if tc.success && tc.method == "DELETE" {
				if err := ctx.AssertStatusCode(read, 404); err != nil {
					return err
				}
				sibling, err := ctx.GET(siblingPath, max)
				if err != nil {
					return err
				}
				if err := ctx.AssertStatusCode(sibling, 200); err != nil {
					return err
				}
				var retained map[string]interface{}
				if err := ctx.GetJSON(sibling, &retained); err != nil {
					return err
				}
				if retained["Description"] != "Sibling" || retained["ProductID"] != parent.ID || retained["LanguageKey"] != "ZB" {
					return fmt.Errorf("composite-key delete changed sibling")
				}
				return nil
			}
			if err = ctx.AssertStatusCode(read, 200); err != nil {
				return err
			}
			var after map[string]interface{}
			if err = ctx.GetJSON(read, &after); err != nil {
				return err
			}
			want := original
			if tc.success {
				want = changed
			}
			if after["Description"] != want || after["ProductID"] != parent.ID || after["LanguageKey"] != "ZA" {
				return fmt.Errorf("write changed persisted identity or description incorrectly")
			}
			return nil
		})
	}
	return suite
}
