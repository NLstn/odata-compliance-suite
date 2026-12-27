package framework

import (
	"fmt"
	"net/url"
	"reflect"
	"strings"
)

// AddExpandSearchTests uses the stable reference Product.Name search fixtures.
// Match semantics are service-defined; these terms distinguish the fixture
// records without depending on stemming, scores or backend-specific ranking.
func AddExpandSearchTests(suite *TestSuite, version string) {
	type testCase struct {
		name, mode, options string
		count               int
		want                []string
	}
	empty := []string{}
	laptop := []string{"Laptop", "Premium Laptop Pro"}
	mouse := []string{"Gaming Mouse Ultra", "Wireless Mouse"}
	cases := []testCase{
		{"term", "collection", "$search=Laptop", 2, laptop},
		{"phrase", "collection", `$search="Wireless Mouse"`, 1, mouse[1:]},
		{"or", "collection", "$search=Laptop OR Mouse", 4, []string{"Gaming Mouse Ultra", "Laptop", "Premium Laptop Pro", "Wireless Mouse"}},
		{"and", "collection", "$search=Mouse AND Wireless", 1, mouse[1:]},
		{"precedence", "collection", "$search=Laptop OR Mouse AND Wireless", 3, []string{"Laptop", "Premium Laptop Pro", "Wireless Mouse"}},
		{"without_count", "no_count", "$search=Mouse;$top=1", 2, mouse[:1]},
		{"implicit_and", "collection", "$search=Mouse Wireless", 1, mouse[1:]},
		{"not", "collection", "$search=NOT Laptop", 3, []string{"Gaming Mouse Ultra", "Smartphone", "Wireless Mouse"}},
		{"group", "collection", "$search=(Laptop OR Mouse) AND NOT Wireless", 3, []string{"Gaming Mouse Ultra", "Laptop", "Premium Laptop Pro"}},
		{"zero", "collection", "$search=Unmatchedword", 0, empty},
		{"filtered", "collection", "$search=Laptop;$filter=Name ne 'Laptop'", 1, laptop[1:]},
		{"projected_top", "projected", "$search=Mouse;$top=1;$select=Name", 2, mouse[:1]},
		{"keyed_skip", "keyed", "$search=Mouse;$skip=1;$top=1", 2, mouse[1:]},
		{"keyed_top_zero", "keyed", "$search=Mouse;$top=0", 2, empty},
		{"nested", "nested", "$search=Laptop;$select=Name", 2, laptop},
		{"all_parents", "all", "$search=Mouse", 2, mouse},
		{"ref", "ref", "$search=Wireless AND Mouse", 1, mouse[1:]},
		{"ref_zero", "ref", "$search=Mouse;$top=0", 2, empty},
		{"count_only", "count", "$search=Laptop", 2, nil},
		{"count_only_filter", "count", "$search=Laptop;$filter=Name ne 'Laptop'", 1, nil},
		{"count_only_zero", "count", "$search=Unmatchedword", 0, nil},
	}
	if version != "4.0" {
		cases = append(cases,
			testCase{"normalized", "keyed", "SEARCH=Mouse;TOP=1", 2, mouse[:1]},
			testCase{"incomplete_literal", "collection", "$search='Wireless Mouse'", 1, mouse[1:]})
	}
	for _, tc := range cases {
		suite.AddTest("test_expand_search_"+tc.name, "Expanded search: "+tc.name, func(ctx *TestContext) error {
			headers := []Header{{Key: "OData-MaxVersion", Value: version}, {Key: "Accept", Value: "application/json;odata.metadata=minimal"}}
			read := func(path string, q url.Values) (map[string]interface{}, error) {
				if len(q) > 0 {
					path += "?" + q.Encode()
				}
				var r *HTTPResponse
				var e error
				if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
					r, e = ctx.GETNextLink(path, headers...)
				} else {
					r, e = ctx.GET(path, headers...)
				}
				if e != nil {
					return nil, e
				}
				if e = ctx.AssertStatusCode(r, 200); e != nil {
					return nil, e
				}
				if e = ctx.AssertHeader(r, "OData-Version", version); e != nil {
					return nil, e
				}
				var out map[string]interface{}
				e = ctx.GetJSON(r, &out)
				return out, e
			}
			one := func(body map[string]interface{}, name string) (map[string]interface{}, error) {
				vals, ok := body["value"].([]interface{})
				if !ok || len(vals) != 1 {
					return nil, fmt.Errorf("expected one %s fixture", name)
				}
				row, ok := vals[0].(map[string]interface{})
				if !ok || row["Name"] != name {
					return nil, fmt.Errorf("wrong %s fixture", name)
				}
				return row, nil
			}
			expansion := "Products(" + tc.options + ";$count=true;$orderby=Name)"
			if tc.mode == "no_count" {
				expansion = "Products(" + tc.options + ";$orderby=Name)"
			}
			if tc.mode == "ref" {
				expansion = "Products/$ref(" + tc.options + ";$count=true)"
			}
			if tc.mode == "count" {
				expansion = "Products/$count(" + tc.options + ")"
			}
			q := url.Values{"$expand": {expansion}, "$filter": {"Name eq 'Electronics'"}}
			path := "/Categories"
			var rows []map[string]interface{}
			if tc.mode == "keyed" || tc.mode == "ref" {
				seed, e := read(path, url.Values{"$filter": {"Name eq 'Electronics'"}, "$select": {"ID,Name"}})
				if e != nil {
					return e
				}
				row, e := one(seed, "Electronics")
				if e != nil {
					return e
				}
				if row["ID"] == nil {
					return fmt.Errorf("missing category ID")
				}
				q.Del("$filter")
				body, e := read(fmt.Sprintf("/Categories(%v)", row["ID"]), q)
				if e != nil {
					return e
				}
				rows = []map[string]interface{}{body}
			} else if tc.mode == "nested" {
				q.Set("$filter", "Name eq 'Laptop'")
				q.Set("$expand", "Category($expand="+expansion+")")
				body, e := read("/Products", q)
				if e != nil {
					return e
				}
				row, e := one(body, "Laptop")
				if e != nil {
					return e
				}
				cat, ok := row["Category"].(map[string]interface{})
				if !ok || cat["Name"] != "Electronics" {
					return fmt.Errorf("missing Electronics category")
				}
				rows = []map[string]interface{}{cat}
			} else {
				if tc.mode == "all" {
					q.Del("$filter")
				}
				if tc.mode == "projected" {
					q.Set("$select", "Name")
				}
				body, e := read(path, q)
				if e != nil {
					return e
				}
				if tc.mode == "all" {
					vals, ok := body["value"].([]interface{})
					if !ok || len(vals) != 3 {
						return fmt.Errorf("expected three categories")
					}
					seen := map[string]bool{}
					for _, v := range vals {
						row, ok := v.(map[string]interface{})
						if !ok {
							return fmt.Errorf("invalid category")
						}
						name, ok := row["Name"].(string)
						if !ok || seen[name] || (name != "Electronics" && name != "Furniture" && name != "Kitchen") {
							return fmt.Errorf("unexpected category %v", row["Name"])
						}
						seen[name] = true
						rows = append(rows, row)
					}
				} else {
					row, e := one(body, "Electronics")
					if e != nil {
						return e
					}
					rows = []map[string]interface{}{row}
				}
			}
			for _, row := range rows {
				want, count := tc.want, tc.count
				if tc.mode == "all" && row["Name"] != "Electronics" {
					want, count = empty, 0
				}
				raw, ok := row["Products@odata.count"]
				if !ok && version != "4.0" {
					raw, ok = row["Products@count"]
				}
				if tc.mode != "no_count" && (!ok || raw != float64(count)) {
					return fmt.Errorf("expanded count = %v, want %d", raw, count)
				}
				next := func(obj map[string]interface{}, prefix string) (string, error) {
					for _, key := range []string{prefix + "@odata.nextLink", prefix + "@nextLink"} {
						if raw, ok := obj[key]; ok {
							link, ok := raw.(string)
							if !ok || link == "" {
								return "", fmt.Errorf("invalid continuation")
							}
							return link, nil
						}
					}
					return "", nil
				}
				link, e := next(row, "Products")
				if e != nil {
					return e
				}
				if tc.mode == "count" {
					if _, ok := row["Products"]; ok || link != "" {
						return fmt.Errorf("count-only has child body or continuation")
					}
					continue
				}
				items, ok := row["Products"].([]interface{})
				if !ok {
					return fmt.Errorf("missing expanded array")
				}
				got := make([]string, 0, len(items))
				service, e := url.Parse(strings.TrimRight(ctx.ServerURL(), "/") + "/")
				if e != nil {
					return e
				}
				collect := func(items []interface{}) error {
					for _, item := range items {
						child, ok := item.(map[string]interface{})
						if !ok {
							return fmt.Errorf("invalid child")
						}
						if tc.mode != "ref" {
							name, ok := child["Name"].(string)
							if !ok {
								return fmt.Errorf("missing child name")
							}
							got = append(got, name)
							continue
						}
						// Compare the actual entity reference to an independent keyed fixture.
						seed, e := read("/Products", url.Values{"$filter": {"Name eq 'Wireless Mouse'"}, "$select": {"ID,Name"}})
						if e != nil {
							return e
						}
						fixture, e := one(seed, "Wireless Mouse")
						if e != nil {
							return e
						}
						if fixture["ID"] == nil {
							return fmt.Errorf("missing reference fixture key")
						}
						id, ok := child["@odata.id"].(string)
						if !ok && version != "4.0" {
							id, ok = child["@id"].(string)
						}
						if !ok && (version != "4.02" || child["ID"] != fixture["ID"]) {
							return fmt.Errorf("missing reference ID")
						}
						if ok {
							ref, e := url.Parse(id)
							if e != nil {
								return e
							}
							ref = service.ResolveReference(ref)
							expected := service.ResolveReference(&url.URL{Path: fmt.Sprintf("Products(%v)", fixture["ID"])})
							if ref.Scheme != expected.Scheme || ref.Host != expected.Host || ref.User != nil || ref.Path != expected.Path {
								return fmt.Errorf("wrong reference %s", id)
							}
						}
						for key := range child {
							if strings.HasPrefix(key, "@") || (version == "4.02" && key == "ID" && child["ID"] == fixture["ID"]) {
								continue
							}
							return fmt.Errorf("reference contains non-reference member %s", key)
						}
						got = append(got, "Wireless Mouse")
					}
					return nil
				}
				if e = collect(items); e != nil {
					return e
				}
				seen := map[string]bool{}
				for link != "" {
					if len(got) >= len(want) {
						return fmt.Errorf("unexpected continuation after final page")
					}
					u, e := url.Parse(link)
					if e != nil {
						return e
					}
					u = service.ResolveReference(u)
					if u.Scheme != service.Scheme || u.Host != service.Host || u.User != nil || !strings.HasPrefix(u.Path, service.Path) || seen[u.String()] || len(seen) >= 10 {
						return fmt.Errorf("invalid or cyclic continuation")
					}
					seen[u.String()] = true
					page, e := read(u.String(), nil)
					if e != nil {
						return e
					}
					more, ok := page["value"].([]interface{})
					if !ok {
						return fmt.Errorf("invalid continuation collection")
					}
					if e = collect(more); e != nil {
						return e
					}
					link, e = next(page, "")
					if e != nil {
						return e
					}
				}
				if !reflect.DeepEqual(got, want) {
					return fmt.Errorf("expanded names %v, want %v", got, want)
				}
			}
			return nil
		})
	}
	invalid := []struct{ name, expand string }{
		{"empty", "Products($search=)"},
		{"empty_group", "Products($search=())"},
		{"unclosed", "Products($search=(Laptop)"},
		{"duplicate", "Products($search=Laptop;$search=Mouse)"},
		{"count_duplicate", "Products/$count($search=Mouse;$search=Laptop)"},
	}
	if version != "4.0" {
		invalid = append(invalid, struct{ name, expand string }{"duplicate_normalized", "Products($search=Laptop;SEARCH=Mouse)"})
	}
	for _, tc := range invalid {
		suite.AddTest("test_expand_search_"+tc.name, "Invalid expanded search: "+tc.name, func(ctx *TestContext) error {
			r, e := ctx.GET("/Categories?"+url.Values{"$expand": {tc.expand}}.Encode(), Header{Key: "OData-MaxVersion", Value: version})
			if e != nil {
				return e
			}
			return ctx.AssertStatusCode(r, 400)
		})
	}
}
