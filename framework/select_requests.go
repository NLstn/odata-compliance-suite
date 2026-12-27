package framework

import (
	"encoding/base64"
	"fmt"
	"net/url"
	"strings"
)

// SelectRequestTests verifies the semantics of requested properties and
// control information. Additional, accurately represented properties are
// permitted by Protocol 11.2.4 (4.0) / 11.2.5 (4.01+).
func SelectRequestTests(version, spec string) *TestSuite {
	suite := NewTestSuite("Selected properties ("+version+")", "Verify actual selected values, navigation links and named-stream controls.", spec)
	headers := func(metadata string) []Header {
		return []Header{{Key: "OData-Version", Value: version}, {Key: "OData-MaxVersion", Value: version}, {Key: "Accept", Value: "application/json;odata.metadata=" + metadata}}
	}
	read := func(ctx *TestContext, path string, params url.Values, level string, collection bool) (map[string]interface{}, error) {
		if len(params) > 0 {
			path += "?" + params.Encode()
		}
		resp, err := ctx.GET(path, headers(level)...)
		if err != nil {
			return nil, err
		}
		if err = ctx.AssertStatusCode(resp, 200); err != nil {
			return nil, err
		}
		if err = ctx.AssertHeader(resp, "OData-Version", version); err != nil {
			return nil, err
		}
		if collection {
			rows, err := ctx.ParseEntityCollection(resp)
			if err != nil {
				return nil, err
			}
			if len(rows) != 1 {
				return nil, fmt.Errorf("expected exactly one fixture; got %d", len(rows))
			}
			return rows[0], nil
		}
		var body map[string]interface{}
		err = ctx.GetJSON(resp, &body)
		return body, err
	}
	fixture := func(ctx *TestContext) (map[string]interface{}, error) {
		p, err := read(ctx, "/Products", url.Values{"$filter": {"Name eq 'Laptop'"}}, "full", true)
		if err != nil {
			return nil, err
		}
		if p["Name"] != "Laptop" || p["ID"] == nil || p["CategoryID"] == nil {
			return nil, fmt.Errorf("missing seeded Laptop or its category")
		}
		return p, nil
	}
	entityPath := func(p map[string]interface{}) string { return fmt.Sprintf("/Products(%v)", p["ID"]) }
	projection := func(ctx *TestContext, p map[string]interface{}, selectExpr, expand, level string, single bool) (map[string]interface{}, error) {
		params := url.Values{"$select": {selectExpr}}
		if expand != "" {
			params.Set("$expand", expand)
		}
		if single {
			return read(ctx, entityPath(p), params, level, false)
		}
		params.Set("$filter", "Name eq 'Laptop'")
		return read(ctx, "/Products", params, level, true)
	}
	control := func(obj map[string]interface{}, prop, term string) (string, bool) {
		v, ok := obj[prop+"@odata."+term].(string)
		if !ok && version != "4.0" {
			v, ok = obj[prop+"@"+term].(string)
		}
		return v, ok && v != ""
	}
	// Never follow an arbitrary or external URL returned by a reference test
	// service. Resolve local control information using the payload URL.
	follow := func(ctx *TestContext, responsePath, link, accept string) (*HTTPResponse, error) {
		base, err := url.Parse(strings.TrimRight(ctx.ServerURL(), "/") + responsePath)
		if err != nil {
			return nil, err
		}
		relative, err := url.Parse(link)
		if err != nil {
			return nil, err
		}
		resolved := base.ResolveReference(relative)
		service, err := url.Parse(strings.TrimRight(ctx.ServerURL(), "/") + "/")
		if err != nil {
			return nil, err
		}
		if resolved.Scheme != service.Scheme || resolved.Host != service.Host || resolved.User != nil || !strings.HasPrefix(resolved.Path, service.Path) {
			return nil, fmt.Errorf("fixture control link leaves the reference service")
		}
		return ctx.GETNextLink(resolved.String(), Header{Key: "OData-MaxVersion", Value: version}, Header{Key: "Accept", Value: accept})
	}
	suite.AddTest("scalar_values", "Selected Name and Price have their exact fixture values", func(ctx *TestContext) error {
		p, err := fixture(ctx)
		if err != nil {
			return err
		}
		for _, single := range []bool{false, true} {
			obj, err := projection(ctx, p, "Name,Price", "", "full", single)
			if err != nil {
				return err
			}
			if obj["Name"] != "Laptop" || obj["Price"] != float64(999.99) {
				return fmt.Errorf("incorrect selected Name/Price")
			}
		}
		return nil
	})
	suite.AddTest("default_keys", "Default representation includes the actual key, including composite keys", func(ctx *TestContext) error {
		p, err := fixture(ctx)
		if err != nil {
			return err
		}
		obj, err := read(ctx, entityPath(p), nil, "minimal", false)
		if err != nil {
			return err
		}
		if obj["ID"] != p["ID"] || obj["Name"] != "Laptop" {
			return fmt.Errorf("wrong default entity key or value")
		}
		row, err := read(ctx, "/ProductDescriptions", url.Values{"$top": {"1"}}, "minimal", true)
		if err != nil {
			return err
		}
		if row["ProductID"] == nil || row["LanguageKey"] == nil {
			return fmt.Errorf("default composite key incomplete")
		}
		return nil
	})
	suite.AddTest("wildcard_structural", "Wildcard projection returns known structural fixture values", func(ctx *TestContext) error {
		p, err := fixture(ctx)
		if err != nil {
			return err
		}
		for _, single := range []bool{false, true} {
			obj, err := projection(ctx, p, "*", "", "full", single)
			if err != nil {
				return err
			}
			for _, name := range []string{"ID", "Name", "Price", "Rating", "Quantity", "Temperature", "Weight", "Data", "CreatedAt", "ReleaseDate", "Status", "ProductType"} {
				if got, ok := obj[name]; !ok || got != p[name] {
					return fmt.Errorf("wildcard property %s differs from baseline", name)
				}
			}
			dimensions, ok := obj["Dimensions"].(map[string]interface{})
			if !ok || dimensions["Length"] != float64(35.5) {
				return fmt.Errorf("wildcard omitted or changed complex Dimensions")
			}
		}
		return nil
	})
	suite.AddTest("complex_path", "Selecting a complex member returns the requested logical value", func(ctx *TestContext) error {
		p, err := fixture(ctx)
		if err != nil {
			return err
		}
		for _, single := range []bool{false, true} {
			obj, err := projection(ctx, p, "Dimensions/Length", "", "full", single)
			if err != nil {
				return err
			}
			val, ok := obj["Dimensions"].(map[string]interface{})
			if !ok || val["Length"] != float64(35.5) {
				return fmt.Errorf("incorrect selected complex member")
			}
		}
		return nil
	})
	suite.AddTest("collection_property", "Selected primitive collection has the actual array and item values", func(ctx *TestContext) error {
		obj, err := read(ctx, "/Company", url.Values{"$select": {"Labels"}}, "minimal", false)
		if err != nil {
			return err
		}
		values, ok := obj["Labels"].([]interface{})
		if !ok || len(values) != 2 || values[0] != "one" || values[1] != "two" {
			return fmt.Errorf("wrong selected collection %v", obj["Labels"])
		}
		return nil
	})
	suite.AddTest("select_expand_additive", "Explicit selection of an expanded relationship preserves its correct inline entity", func(ctx *TestContext) error {
		p, err := fixture(ctx)
		if err != nil {
			return err
		}
		for _, expr := range []string{"Name", "Name,Category"} {
			obj, err := projection(ctx, p, expr, "Category($select=Name)", "minimal", false)
			if err != nil {
				return err
			}
			c, ok := obj["Category"].(map[string]interface{})
			if !ok || c["Name"] != "Electronics" || obj["Name"] != "Laptop" {
				return fmt.Errorf("selection %s changed expanded relationship", expr)
			}
		}
		return nil
	})
	for _, single := range []bool{false, true} {
		id := "collection"
		if single {
			id = "entity"
		}
		suite.AddTest("navigation_link_"+id, "Selected non-null navigation property has a usable link ("+id+")", func(ctx *TestContext) error {
			p, err := fixture(ctx)
			if err != nil {
				return err
			}
			obj, err := projection(ctx, p, "Name,Category", "", "full", single)
			if err != nil {
				return err
			}
			// Extra inline data is permitted, but cannot falsely represent a
			// known non-null relationship as null or a different entity.
			if v, present := obj["Category"]; present {
				c, ok := v.(map[string]interface{})
				if !ok {
					return fmt.Errorf("non-null Category incorrectly represented as %v", v)
				}
				if got, ok := c["Name"]; ok && got != "Electronics" {
					return fmt.Errorf("incorrect inline Category name %v", got)
				}
				if got, ok := c["ID"]; ok && got != p["CategoryID"] {
					return fmt.Errorf("incorrect inline Category key")
				}
			}
			link, ok := control(obj, "Category", "navigationLink")
			if !ok {
				return fmt.Errorf("full metadata missing selected Category navigation link")
			}
			path := "/Products"
			if single {
				path = entityPath(p)
			}
			r, err := follow(ctx, path, link, "application/json")
			if err != nil {
				return err
			}
			if err = ctx.AssertStatusCode(r, 200); err != nil {
				return err
			}
			var cat map[string]interface{}
			if err = ctx.GetJSON(r, &cat); err != nil {
				return err
			}
			if cat["ID"] != p["CategoryID"] || cat["Name"] != "Electronics" {
				return fmt.Errorf("selected navigation link returned wrong entity")
			}
			return nil
		})
		suite.AddTest("stream_link_"+id, "Selected named stream has usable control information ("+id+")", func(ctx *TestContext) error {
			p, err := fixture(ctx)
			if err != nil {
				return err
			}
			obj, err := projection(ctx, p, "Photo", "", "full", single)
			if err != nil {
				return err
			}
			if v, present := obj["Photo"]; present {
				if version == "4.0" {
					return fmt.Errorf("4.0 stream must be represented by control information, not inline value")
				}
				// If the service provides additional inline stream bytes, those must
				// be an actual valid representation, never the Go marker's empty object.
				text, ok := v.(string)
				if !ok {
					return fmt.Errorf("invalid non-null inline stream value %v", v)
				}
				decoded, decodeErr := base64.RawURLEncoding.DecodeString(strings.TrimRight(text, "="))
				mt, ok := control(obj, "Photo", "mediaContentType")
				if decodeErr != nil || !ok || mt != "image/png" || string(decoded) != "fixture-photo" {
					return fmt.Errorf("invalid inline named stream data")
				}
			}
			link, ok := control(obj, "Photo", "mediaReadLink")
			if !ok {
				return fmt.Errorf("full metadata missing selected Photo read link")
			}
			path := "/Products"
			if single {
				path = entityPath(p)
			}
			r, err := follow(ctx, path, link, "image/png")
			if err != nil {
				return err
			}
			if err = ctx.AssertStatusCode(r, 200); err != nil {
				return err
			}
			if string(r.Body) != "fixture-photo" || !strings.HasPrefix(r.Headers.Get("Content-Type"), "image/png") {
				return fmt.Errorf("selected named stream link returned wrong representation")
			}
			return nil
		})
	}
	suite.AddTest("minimal_navigation", "Minimum metadata does not fabricate a null for a selected non-null relation", func(ctx *TestContext) error {
		p, err := fixture(ctx)
		if err != nil {
			return err
		}
		for _, single := range []bool{false, true} {
			obj, err := projection(ctx, p, "Category", "", "minimal", single)
			if err != nil {
				return err
			}
			if v, present := obj["Category"]; present && v == nil {
				return fmt.Errorf("non-null relationship incorrectly returned null")
			}
			path := entityPath(p)
			responsePath := "/Products"
			if single {
				responsePath = path
			}
			link, ok := control(obj, "Category", "navigationLink")
			if !ok {
				link = strings.TrimRight(ctx.ServerURL(), "/") + path + "/Category"
			}
			r, err := follow(ctx, responsePath, link, "application/json")
			if err != nil {
				return err
			}
			if err = ctx.AssertStatusCode(r, 200); err != nil {
				return err
			}
			var category map[string]interface{}
			if err = ctx.GetJSON(r, &category); err != nil {
				return err
			}
			if category["Name"] != "Electronics" || category["ID"] != p["CategoryID"] {
				return fmt.Errorf("incorrect selected relationship")
			}
		}
		return nil
	})
	suite.AddTest("minimal_stream", "Selected stream remains addressable in minimal metadata without a fabricated object", func(ctx *TestContext) error {
		p, err := fixture(ctx)
		if err != nil {
			return err
		}
		for _, single := range []bool{false, true} {
			obj, err := projection(ctx, p, "Photo", "", "minimal", single)
			if err != nil {
				return err
			}
			if v, present := obj["Photo"]; present {
				if version == "4.0" {
					return fmt.Errorf("unexpected inline 4.0 stream")
				}
				text, ok := v.(string)
				if !ok {
					return fmt.Errorf("invalid inline named stream value")
				}
				b, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(text, "="))
				mt, ok := control(obj, "Photo", "mediaContentType")
				if err != nil || !ok || mt != "image/png" || string(b) != "fixture-photo" {
					return fmt.Errorf("incorrect inline named stream data")
				}
			}
			path := entityPath(p)
			responsePath := "/Products"
			if single {
				responsePath = path
			}
			link, ok := control(obj, "Photo", "mediaReadLink")
			if !ok {
				link = strings.TrimRight(ctx.ServerURL(), "/") + path + "/Photo"
			}
			r, err := follow(ctx, responsePath, link, "image/png")
			if err != nil {
				return err
			}
			if err = ctx.AssertStatusCode(r, 200); err != nil {
				return err
			}
			if string(r.Body) != "fixture-photo" {
				return fmt.Errorf("incorrect selected stream bytes")
			}
		}
		return nil
	})
	// Select options on complex and primitive/complex collection properties
	// are standardized beginning with 4.01, not 4.0.
	if version != "4.0" {
		for _, tc := range []struct{ id, expr string }{
			{"nested_complex_selection", "Dimensions($select=Length)"},
			{"nested_complex_case_insensitive", "Dimensions(SeLeCt=Length)"},
			{"nested_complex_union", "Dimensions($select=Length),Dimensions/Width"},
		} {
			suite.AddTest(tc.id, "Nested complex selection returns the requested logical value", func(ctx *TestContext) error {
				p, err := fixture(ctx)
				if err != nil {
					return err
				}
				for _, single := range []bool{false, true} {
					obj, err := projection(ctx, p, tc.expr, "", "minimal", single)
					if err != nil {
						return err
					}
					d, ok := obj["Dimensions"].(map[string]interface{})
					if !ok || d["Length"] != float64(35.5) {
						return fmt.Errorf("incorrect nested complex selection: %v", d)
					}
					if tc.id == "nested_complex_union" {
						base, ok := p["Dimensions"].(map[string]interface{})
						w, present := d["Width"]
						if !ok || !present || w != base["Width"] {
							return fmt.Errorf("nested union lost requested Width")
						}
					}
				}
				return nil
			})
		}
		for _, tc := range []struct{ id, expr, expand string }{
			{"nested_duplicate_option", "Dimensions($select=Length;$select=Width)", ""},
			{"nested_duplicate_option_case", "Dimensions($select=Length;SeLeCt=Width)", ""},
			{"nested_duplicate_property", "Dimensions($select=Length),Dimensions($select=Width)", ""},
			{"nested_empty_select", "Dimensions($select=)", ""},
			{"nested_wildcard_invalid_member", "Dimensions($select=*,MissingFixtureMember)", ""},
			{"nested_scalar_options", "Name($select=Length)", ""},
			{"nested_select_expand_option", "Dimensions($expand=Length)", ""},
			{"nested_navigation_options", "Category($select=Name)", ""},
			{"nested_collection_navigation_options", "Descriptions($filter=LanguageKey eq 'EN';$select=LanguageKey;$top=1)", ""},
			{"nested_navigation_conflict", "Category($select=Name)", "Category($select=ID)"},
		} {
			suite.AddTest(tc.id, "Reject malformed or conflicting select options: "+tc.expr, func(ctx *TestContext) error {
				p, err := fixture(ctx)
				if err != nil {
					return err
				}
				params := url.Values{"$select": {tc.expr}}
				if tc.expand != "" {
					params.Set("$expand", tc.expand)
				}
				r, err := ctx.GET(entityPath(p)+"?"+params.Encode(), headers("minimal")...)
				if err != nil {
					return err
				}
				return ctx.AssertStatusCode(r, 400)
			})
		}
	}
	return suite
}
