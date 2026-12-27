package framework

import (
	"fmt"
	"net/url"
)

// AddExpandLevelsTests uses the stable hierarchy 4 -> 2 -> 1 -> null, not
// unrelated entity types or a merely present navigation property as an oracle.
func AddExpandLevelsTests(suite *TestSuite, version string) {
	type levelCase struct {
		name, expand, mode string
		distance           int
	}
	cases := []levelCase{
		{"named_one", "Parent($levels=1)", "keyed", 1},
		{"named_two", "Parent($levels=2)", "keyed", 2},
		{"named_max", "Parent($levels=max)", "keyed", 2},
		{"named_projection", "Parent($levels=2;$select=Name)", "projected", 2},
		{"named_collection", "Parent($levels=2)", "collection", 2},
		{"wildcard_one", "*($levels=1)", "keyed", 1},
		{"wildcard_two", "*($levels=2)", "keyed", 2},
		{"wildcard_max", "*($levels=max)", "keyed", 2},
		{"wildcard_collection", "*($levels=2)", "collection", 2},
		{"wildcard_projected", "*($levels=2)", "projected", 2},
		{"explicit_after", "*($levels=2),Parent", "keyed", 1},
		{"explicit_before", "Parent,*($levels=2)", "keyed", 1},
		{"explicit_deeper", "Parent($levels=2),*($levels=1)", "keyed", 2},
		{"explicit_ref", "*($levels=2),Parent/$ref", "ref", 0},
		{"wildcard_at_nested_level", "Parent($expand=*($levels=1))", "keyed", 2},
		{"named_three_null", "Parent($levels=3)", "keyed", 2},
	}
	if version != "4.0" {
		cases = append(cases, levelCase{"normalized_wildcard", "*(LEVELS=2)", "keyed", 2}, levelCase{"normalized_named", "Parent(LEVELS=2)", "keyed", 2})
	}
	for _, tc := range cases {
		suite.AddTest("test_expand_levels_"+tc.name, "Recursive expansion: "+tc.name, func(ctx *TestContext) error {
			q := url.Values{"$expand": {tc.expand}}
			path := "/HierarchyNodes(4)"
			if tc.mode == "projected" {
				q.Set("$select", "Name")
			}
			if tc.mode == "collection" {
				path = "/HierarchyNodes"
				q.Set("$filter", "ID eq 4")
			}
			r, e := ctx.GET(path+"?"+q.Encode(), Header{Key: "OData-MaxVersion", Value: version}, Header{Key: "Accept", Value: "application/json;odata.metadata=minimal"})
			if e != nil {
				return e
			}
			if e = ctx.AssertStatusCode(r, 200); e != nil {
				return e
			}
			if e = ctx.AssertHeader(r, "OData-Version", version); e != nil {
				return e
			}
			var body map[string]interface{}
			if e = ctx.GetJSON(r, &body); e != nil {
				return e
			}
			// The context URL describes recursive named expansion with "+"
			// and the originally selected properties, not the generated repeat.
			var expectedContext string
			if tc.name == "named_projection" {
				expectedContext = "HierarchyNodes(Name,Parent+(Name))/$entity"
			}
			if version != "4.0" && tc.name == "named_two" {
				expectedContext = "HierarchyNodes(Parent+())/$entity"
			}
			if version != "4.0" && tc.name == "named_collection" {
				expectedContext = "HierarchyNodes(Parent+())"
			}
			if expectedContext != "" {
				raw, ok := body["@odata.context"].(string)
				if !ok && version != "4.0" {
					raw, ok = body["@context"].(string)
				}
				actual, e := url.Parse(raw)
				if !ok || e != nil || actual.Fragment != expectedContext {
					return fmt.Errorf("recursive context %q, want %q", raw, expectedContext)
				}
			}
			if tc.mode == "collection" {
				rows, ok := body["value"].([]interface{})
				if !ok || len(rows) != 1 {
					return fmt.Errorf("expected Node 4 fixture")
				}
				body, ok = rows[0].(map[string]interface{})
				if !ok {
					return fmt.Errorf("invalid root node")
				}
			}
			if body["Name"] != "Node 4" {
				return fmt.Errorf("wrong root %v", body)
			}
			if tc.mode == "ref" {
				parent, ok := body["Parent"].(map[string]interface{})
				if !ok {
					return fmt.Errorf("missing parent reference")
				}
				id, ok := parent["@odata.id"].(string)
				if !ok && version != "4.0" {
					id, ok = parent["@id"].(string)
				}
				if !ok && !(version == "4.02" && parent["ID"] == float64(2)) {
					return fmt.Errorf("missing parent reference ID")
				}
				if ok {
					base, e := url.Parse(ctx.ServerURL() + "/")
					if e != nil {
						return e
					}
					ref, e := url.Parse(id)
					if e != nil {
						return e
					}
					ref = base.ResolveReference(ref)
					expected := base.ResolveReference(&url.URL{Path: "HierarchyNodes(2)"})
					if ref.Scheme != expected.Scheme || ref.Host != expected.Host || ref.User != nil || ref.Path != expected.Path {
						return fmt.Errorf("wrong parent reference %q", id)
					}
				}
				if _, present := parent["Name"]; present {
					return fmt.Errorf("reference contains entity body")
				}
				return nil
			}
			for i := 0; i < tc.distance; i++ {
				child, ok := body["Parent"].(map[string]interface{})
				want := []string{"Node 2", "Node 1"}[i]
				if !ok || child["Name"] != want {
					return fmt.Errorf("level %d: want %s, got %v", i+1, want, body["Parent"])
				}
				body = child
			}
			// The final expanded node must not contain yet another entity.
			if body["Parent"] != nil {
				return fmt.Errorf("expanded past requested depth: %v", body)
			}
			return nil
		})
	}
	suite.AddTest("test_expand_levels_wildcard_cross_type", "Wildcard distance expands related entities of other types and their relations", func(ctx *TestContext) error {
		q := url.Values{"$filter": {"Name eq 'Laptop'"}, "$expand": {"*($levels=2)"}}
		r, e := ctx.GET("/Products?"+q.Encode(), Header{Key: "OData-MaxVersion", Value: version})
		if e != nil {
			return e
		}
		if e = ctx.AssertStatusCode(r, 200); e != nil {
			return e
		}
		rows, e := ctx.ParseEntityCollection(r)
		if e != nil {
			return e
		}
		if len(rows) != 1 || rows[0]["Name"] != "Laptop" {
			return fmt.Errorf("missing Laptop fixture")
		}
		laptop := rows[0]
		category, ok := laptop["Category"].(map[string]interface{})
		if !ok || category["Name"] != "Electronics" {
			return fmt.Errorf("missing expanded Electronics category")
		}
		products, ok := category["Products"].([]interface{})
		if !ok || len(products) != 5 {
			return fmt.Errorf("missing second-level category products")
		}
		expected := map[string]bool{"Laptop": true, "Premium Laptop Pro": true, "Smartphone": true, "Gaming Mouse Ultra": true, "Wireless Mouse": true}
		for _, raw := range products {
			row, ok := raw.(map[string]interface{})
			if !ok {
				return fmt.Errorf("invalid product")
			}
			name, ok := row["Name"].(string)
			if !ok || !expected[name] {
				return fmt.Errorf("wrong second-level product %v", row)
			}
			delete(expected, name)
			if row["Category"] != nil {
				return fmt.Errorf("expanded third level")
			}
		}
		descriptions, ok := laptop["Descriptions"].([]interface{})
		if !ok || len(descriptions) == 0 {
			return fmt.Errorf("missing expanded descriptions")
		}
		for _, raw := range descriptions {
			row, ok := raw.(map[string]interface{})
			if !ok {
				return fmt.Errorf("invalid description")
			}
			product, ok := row["Product"].(map[string]interface{})
			if !ok || product["ID"] != laptop["ID"] || product["Name"] != "Laptop" {
				return fmt.Errorf("wrong second-level description product")
			}
			if product["Category"] != nil {
				return fmt.Errorf("expanded third level from description")
			}
		}
		return nil
	})
	invalid := []struct{ name, entity, expand string }{
		{"named_zero", "HierarchyNodes", "Parent($levels=0)"},
		{"named_negative", "HierarchyNodes", "Parent($levels=-2)"},
		{"named_text", "HierarchyNodes", "Parent($levels=bad)"},
		{"named_plus", "HierarchyNodes", "Parent($levels=+2)"},
		{"named_leading_zero", "HierarchyNodes", "Parent($levels=02)"},
		{"wildcard_zero", "HierarchyNodes", "*($levels=0)"},
		{"wildcard_invalid_option", "HierarchyNodes", "*($top=1)"},
		{"wildcard_extra_option", "HierarchyNodes", "*($levels=2;$top=1)"},
		{"duplicate_levels", "HierarchyNodes", "Parent($levels=1;$levels=2)"},
		{"noncyclic", "Products", "Descriptions($levels=2)"},
	}
	for _, tc := range invalid {
		suite.AddTest("test_expand_levels_"+tc.name, "Invalid recursive expansion: "+tc.name, func(ctx *TestContext) error {
			r, e := ctx.GET("/"+tc.entity+"?"+url.Values{"$expand": {tc.expand}}.Encode(), Header{Key: "OData-MaxVersion", Value: version})
			if e != nil {
				return e
			}
			return ctx.AssertStatusCode(r, 400)
		})
	}
}
