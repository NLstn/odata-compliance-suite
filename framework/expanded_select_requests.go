package framework

import (
	"fmt"
	"net/url"
)

// ExpandedSelectRequestTests verifies the requested child fields, not just
// the presence of the expanded relationship. Parent projection is independent.
func ExpandedSelectRequestTests(version, spec string) *TestSuite {
	suite := NewTestSuite("Selection inside expand ("+version+")", "Verify complex member paths and structural wildcards on expanded entities.", spec)
	headers := []Header{{Key: "OData-Version", Value: version}, {Key: "OData-MaxVersion", Value: version}, {Key: "Accept", Value: "application/json;odata.metadata=minimal"}}
	get := func(ctx *TestContext, path string, params url.Values, collection bool) (map[string]interface{}, error) {
		resp, err := ctx.GET(path+"?"+params.Encode(), headers...)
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
				return nil, fmt.Errorf("expected one fixture, got %d", len(rows))
			}
			return rows[0], nil
		}
		var row map[string]interface{}
		err = ctx.GetJSON(resp, &row)
		return row, err
	}
	type testCase struct {
		id, child, selection string
		dimensions           map[string]interface{}
		wildcard             bool
	}
	cases := []testCase{
		{"complex_member", "Laptop", "Dimensions/Length", map[string]interface{}{"Length": 35.5}, false},
		{"complex_members", "Laptop", "Dimensions/Length,Dimensions/Width", map[string]interface{}{"Length": 35.5, "Width": float64(25)}, false},
		{"complex_union", "Laptop", "Dimensions,Dimensions/Length", map[string]interface{}{"Length": 35.5, "Width": float64(25), "Unit": "cm"}, false},
		{"null_complex", "Office Chair", "Dimensions/Length", nil, false},
		{"nullable_leaf", "Coffee Mug", "Dimensions/SampleCount", map[string]interface{}{"SampleCount": nil}, false},
		{"wildcard", "Laptop", "*", map[string]interface{}{"Length": 35.5, "Width": float64(25), "Unit": "cm"}, true},
		{"wildcard_union", "Laptop", "*,Dimensions/Length", map[string]interface{}{"Length": 35.5, "Width": float64(25), "Unit": "cm"}, true},
	}
	if version != "4.0" {
		cases = append(cases,
			testCase{"nested_complex", "Laptop", "Dimensions($select=Length)", map[string]interface{}{"Length": 35.5}, false},
			testCase{"nested_case", "Laptop", "Dimensions(SeLeCt=Length,Width)", map[string]interface{}{"Length": 35.5, "Width": float64(25)}, false},
			testCase{"nested_wildcard", "Laptop", "Dimensions($select=*)", map[string]interface{}{"Length": 35.5, "Width": float64(25), "Unit": "cm"}, false},
			testCase{"nested_null", "Office Chair", "Dimensions($select=Length)", nil, false})
	}

	for _, tc := range cases {
		suite.AddTest(tc.id, "Preserve the represented child values: "+tc.selection, func(ctx *TestContext) error {
			child, err := get(ctx, "/Products", url.Values{"$filter": {"Name eq '" + tc.child + "'"}, "$select": {"ID,Name,CategoryID"}}, true)
			if err != nil {
				return err
			}
			if child["Name"] != tc.child || child["ID"] == nil || child["CategoryID"] == nil {
				return fmt.Errorf("missing known child fixture")
			}
			for _, single := range []bool{false, true} {
				for _, selectParent := range []bool{false, true} {
					params := url.Values{"$expand": {"Products($filter=Name eq '" + tc.child + "';$select=" + tc.selection + ")"}}
					path := "/Categories"
					if single {
						path += fmt.Sprintf("(%v)", child["CategoryID"])
					} else {
						params.Set("$filter", fmt.Sprintf("ID eq %v", child["CategoryID"]))
					}
					if selectParent {
						params.Set("$select", "Name")
					}
					parent, err := get(ctx, path, params, !single)
					if err != nil {
						return err
					}
					products, ok := parent["Products"].([]interface{})
					if !ok || len(products) != 1 {
						return fmt.Errorf("expected one matching expanded child")
					}
					p, ok := products[0].(map[string]interface{})
					if !ok {
						return fmt.Errorf("expanded child was not an entity")
					}
					if id, exists := p["ID"]; exists && id != child["ID"] {
						return fmt.Errorf("expanded child key mismatch")
					}
					d, present := p["Dimensions"]
					if tc.dimensions == nil {
						if !present || d != nil {
							return fmt.Errorf("known absent Dimensions was not represented as null")
						}
					} else {
						obj, ok := d.(map[string]interface{})
						if !ok {
							return fmt.Errorf("requested complex value is missing: %v", d)
						}
						for k, want := range tc.dimensions {
							if got, exists := obj[k]; !exists || got != want {
								return fmt.Errorf("Dimensions/%s = %v (present=%t), want %v", k, got, exists, want)
							}
						}
					}
					if tc.wildcard {
						if p["Name"] != "Laptop" || p["Price"] != 999.99 {
							return fmt.Errorf("wildcard lost scalar values")
						}
						labels, ok := p["Labels"].([]interface{})
						if !ok || len(labels) != 2 || labels[0] != "portable" || labels[1] != "featured" {
							return fmt.Errorf("wildcard lost structural string collection")
						}
					}
				}
			}
			return nil
		})
	}
	suite.AddTest("nested_expand_preserved", "Complex member selection and nested expansion retain their requested values", func(ctx *TestContext) error {
		p, err := get(ctx, "/Products", url.Values{"$filter": {"Name eq 'Laptop'"}, "$select": {"ID,Name,CategoryID"}}, true)
		if err != nil {
			return err
		}
		if p["ID"] == nil || p["CategoryID"] == nil {
			return fmt.Errorf("missing Laptop fixture")
		}
		for _, parentSelect := range []string{"", "Name"} {
			params := url.Values{"$expand": {"Products($filter=Name eq 'Laptop';$select=Dimensions/Length;$expand=Descriptions($filter=LanguageKey eq 'EN';$select=ProductID,LanguageKey,Description))"}}
			if parentSelect != "" {
				params.Set("$select", parentSelect)
			}
			parent, err := get(ctx, fmt.Sprintf("/Categories(%v)", p["CategoryID"]), params, false)
			if err != nil {
				return err
			}
			children, ok := parent["Products"].([]interface{})
			if !ok || len(children) != 1 {
				return fmt.Errorf("missing expanded Laptop")
			}
			child, ok := children[0].(map[string]interface{})
			if !ok {
				return fmt.Errorf("invalid child")
			}
			d, ok := child["Dimensions"].(map[string]interface{})
			if !ok || d["Length"] != 35.5 {
				return fmt.Errorf("missing selected complex leaf")
			}
			desc, ok := child["Descriptions"].([]interface{})
			if !ok || len(desc) != 1 {
				return fmt.Errorf("missing filtered nested expansion")
			}
			row, ok := desc[0].(map[string]interface{})
			if !ok || row["ProductID"] != p["ID"] || row["LanguageKey"] != "EN" || row["Description"] != "High-performance laptop for productivity and gaming" {
				return fmt.Errorf("incorrect nested expanded description/key values")
			}
		}
		return nil
	})
	suite.AddTest("single_navigation", "Complex member selection works on expanded single-valued navigation", func(ctx *TestContext) error {
		p, err := get(ctx, "/Products", url.Values{"$filter": {"Name eq 'Laptop'"}, "$select": {"ID,Name"}}, true)
		if err != nil {
			return err
		}
		if p["ID"] == nil {
			return fmt.Errorf("missing Laptop fixture")
		}
		for _, single := range []bool{false, true} {
			for _, selection := range []string{"Dimensions/Length", "*"} {
				params := url.Values{"$select": {"Description"}, "$expand": {"Product($select=" + selection + ")"}}
				path := "/ProductDescriptions"
				if single {
					path += fmt.Sprintf("(ProductID=%v,LanguageKey='EN')", p["ID"])
				} else {
					params.Set("$filter", fmt.Sprintf("ProductID eq %v and LanguageKey eq 'EN'", p["ID"]))
				}
				description, err := get(ctx, path, params, !single)
				if err != nil {
					return err
				}
				child, ok := description["Product"].(map[string]interface{})
				if !ok {
					return fmt.Errorf("missing related product")
				}
				dimensions, ok := child["Dimensions"].(map[string]interface{})
				if !ok || dimensions["Length"] != 35.5 {
					return fmt.Errorf("incorrect selected complex member")
				}
				if selection == "*" && (child["Name"] != "Laptop" || child["Price"] != 999.99) {
					return fmt.Errorf("wildcard lost scalar values")
				}
			}
		}
		return nil
	})
	type invalidCase struct{ id, selection string }
	invalid := []invalidCase{{"unknown_member", "Dimensions/UnknownMember"}, {"wildcard_unknown", "*,UnknownFixtureProperty"}}
	if version != "4.0" {
		invalid = append(invalid, invalidCase{"nested_empty", "Dimensions($select=)"}, invalidCase{"nested_duplicate_option", "Dimensions($select=Length;select=Width)"}, invalidCase{"nested_duplicate_path", "Dimensions($select=Length),Dimensions($select=Width)"}, invalidCase{"nested_wildcard_unknown", "Dimensions($select=*,UnknownMember)"})
	}
	for _, tc := range invalid {
		suite.AddTest(tc.id, "Reject malformed selection inside expand: "+tc.selection, func(ctx *TestContext) error {
			resp, err := ctx.GET("/Categories?"+url.Values{"$expand": {"Products($select=" + tc.selection + ")"}}.Encode(), headers...)
			if err != nil {
				return err
			}
			return ctx.AssertStatusCode(resp, 400)
		})
	}

	return suite
}
