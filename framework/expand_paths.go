package framework

import (
	"fmt"
	"net/url"
	"strings"
)

// AddExpandPathTests checks explicit-path uniqueness and wildcard precedence
// against the declared navigation properties of the reference fixtures.
func AddExpandPathTests(suite *TestSuite, version string) {
	headers := []Header{{Key: "OData-MaxVersion", Value: version}, {Key: "Accept", Value: "application/json;odata.metadata=minimal"}}
	for _, tc := range []struct{ name, path, expand string }{
		{"duplicate_bare", "Categories", "Products,Products"},
		{"duplicate_options", "Categories", "Products($top=1),Products($top=2)"},
		{"duplicate_ref", "Categories", "Products/$ref,Products/$ref"},
		{"duplicate_nested", "Products", "Category($expand=Products,Products)"},
		{"duplicate_with_wildcard", "Categories", "*,Products,Products($top=1)"},
	} {
		suite.AddTest("test_expand_path_"+tc.name, "Reject duplicate explicit expansion: "+tc.name, func(ctx *TestContext) error {
			r, e := ctx.GET("/"+tc.path+"?"+url.Values{"$expand": {tc.expand}}.Encode(), headers...)
			if e != nil {
				return e
			}
			return ctx.AssertStatusCode(r, 400)
		})
	}
	for _, tc := range []struct {
		name, expand         string
		categoryRef, descRef bool
	}{
		{"wildcard_ref", "*/$ref", true, true},
		{"explicit_entity_after", "*/$ref,Category", false, true},
		{"explicit_entity_before", "Category,*/$ref", false, true},
		{"explicit_reference_after", "*,Category/$ref", true, false},
		{"explicit_reference_before", "Category/$ref,*", true, false},
	} {
		suite.AddTest("test_expand_path_"+tc.name, "Wildcard and explicit expansion precedence: "+tc.name, func(ctx *TestContext) error {
			read := func(expand string) (map[string]interface{}, error) {
				q := url.Values{"$filter": {"Name eq 'Laptop'"}, "$expand": {expand}}
				r, e := ctx.GET("/Products?"+q.Encode(), headers...)
				if e != nil {
					return nil, e
				}
				if e = ctx.AssertStatusCode(r, 200); e != nil {
					return nil, e
				}
				if e = ctx.AssertHeader(r, "OData-Version", version); e != nil {
					return nil, e
				}
				var body map[string]interface{}
				if e = ctx.GetJSON(r, &body); e != nil {
					return nil, e
				}
				v, ok := body["value"].([]interface{})
				if !ok || len(v) != 1 {
					return nil, fmt.Errorf("expected exactly one Laptop fixture")
				}
				row, ok := v[0].(map[string]interface{})
				if !ok || row["Name"] != "Laptop" {
					return nil, fmt.Errorf("expected Laptop")
				}
				return row, nil
			}
			baseline, e := read("Category,Descriptions")
			if e != nil {
				return e
			}
			row, e := read(tc.expand)
			if e != nil {
				return e
			}
			service, e := url.Parse(strings.TrimRight(ctx.ServerURL(), "/") + "/")
			if e != nil {
				return e
			}
			verify := func(got, want interface{}, set string, ref bool) error {
				g, ok := got.(map[string]interface{})
				if !ok {
					return fmt.Errorf("missing %s object", set)
				}
				w, ok := want.(map[string]interface{})
				if !ok {
					return fmt.Errorf("missing %s fixture", set)
				}
				keys := []string{"ID"}
				paths := []string{fmt.Sprintf("%s(%v)", set, w["ID"])}
				if set == "ProductDescriptions" {
					keys = []string{"ProductID", "LanguageKey"}
					paths = []string{fmt.Sprintf("%s(ProductID=%v,LanguageKey='%v')", set, w["ProductID"], w["LanguageKey"]), fmt.Sprintf("%s(LanguageKey='%v',ProductID=%v)", set, w["LanguageKey"], w["ProductID"])}
				}
				keyMatch := true
				for _, k := range keys {
					if w[k] == nil {
						return fmt.Errorf("missing %s fixture key %s", set, k)
					}
					if g[k] != w[k] {
						keyMatch = false
					}
				}
				if !ref {
					if !keyMatch {
						return fmt.Errorf("wrong %s key", set)
					}
					bodyKey := "Name"
					if set == "ProductDescriptions" {
						bodyKey = "Description"
					}
					if g[bodyKey] == nil || g[bodyKey] != w[bodyKey] {
						return fmt.Errorf("missing or wrong %s entity body", set)
					}
					return nil
				}
				id, hasID := g["@odata.id"].(string)
				if !hasID && version != "4.0" {
					id, hasID = g["@id"].(string)
				}
				if !hasID && (version != "4.02" || !keyMatch) {
					return fmt.Errorf("missing %s reference ID", set)
				}
				if hasID {
					u, e := url.Parse(id)
					if e != nil {
						return e
					}
					target := service.ResolveReference(u)
					matched := false
					for _, path := range paths {
						expected := service.ResolveReference(&url.URL{Path: path})
						if target.Scheme == expected.Scheme && target.Host == expected.Host && target.User == nil && target.Path == expected.Path {
							matched = true
							break
						}
					}
					if !matched {
						return fmt.Errorf("wrong %s reference %s", set, id)
					}
				}
				for k := range g {
					if strings.HasPrefix(k, "@") {
						continue
					}
					if version == "4.02" && keyMatch && (k == "ID" || k == "ProductID" || k == "LanguageKey") {
						continue
					}
					return fmt.Errorf("unexpected reference member %s", k)
				}
				return nil
			}
			if e = verify(row["Category"], baseline["Category"], "Categories", tc.categoryRef); e != nil {
				return e
			}
			got, ok := row["Descriptions"].([]interface{})
			if !ok {
				return fmt.Errorf("missing Descriptions")
			}
			want, ok := baseline["Descriptions"].([]interface{})
			if !ok || len(want) == 0 || len(got) != len(want) {
				return fmt.Errorf("wrong descriptions count")
			}
			seen := map[interface{}]bool{}
			for _, g := range got {
				matched := false
				for _, w := range want {
					wm, ok := w.(map[string]interface{})
					if !ok || seen[wm["LanguageKey"]] {
						continue
					}
					if verify(g, w, "ProductDescriptions", tc.descRef) == nil {
						seen[wm["LanguageKey"]] = true
						matched = true
						break
					}
				}
				if !matched {
					return fmt.Errorf("unexpected description representation %v", g)
				}
			}
			return nil
		})
	}
}
