package framework

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// AddExpandCountOnlyTests checks count-only expansions against independently known
// reference data. The JSON navigation property itself must not be included.
func AddExpandCountOnlyTests(suite *TestSuite, version string) {
	for _, tc := range []struct {
		name, mode, condition, metadata string
		count                           int
	}{
		{"collection", "collection", "", "minimal", 5},
		{"collection_projected", "projected", "", "minimal", 5},
		{"collection_filtered", "collection", "($filter=Name ne 'Laptop')", "minimal", 4},
		{"collection_empty", "collection", "($filter=Name eq 'Not a fixture')", "minimal", 0},
		{"keyed", "keyed", "", "minimal", 5},
		{"keyed_projected", "keyed_projected", "($filter=Name ne 'Laptop')", "full", 4},
		{"keyed_empty", "keyed", "($filter=Name eq 'Not a fixture')", "none", 0},
		{"ieee754", "projected", "", "minimal;IEEE754Compatible=true", 5},
		{"keyed_ieee754", "keyed_projected", "", "minimal;IEEE754Compatible=true", 5},
		{"nested", "nested", "", "minimal", 5},
		{"nested_projected", "nested_projected", "($filter=Name ne 'Laptop')", "minimal", 4},
		{"related_collection", "related", "", "minimal", 5},
		{"all_parents", "all", "", "minimal", 0},
		{"all_parents_filtered", "all", "($filter=Name ne 'Laptop')", "minimal", 0},
	} {
		suite.AddTest("test_expand_count_only_"+tc.name, "Count-only navigation expansion: "+tc.name, func(ctx *TestContext) error {
			headers := []Header{{Key: "OData-MaxVersion", Value: version}, {Key: "Accept", Value: "application/json;odata.metadata=" + tc.metadata}}
			read := func(path string, q url.Values) (map[string]interface{}, error) {
				if len(q) > 0 {
					path += "?" + q.Encode()
				}
				resp, e := ctx.GET(path, headers...)
				if e != nil {
					return nil, e
				}
				if e = ctx.AssertStatusCode(resp, 200); e != nil {
					return nil, e
				}
				if e = ctx.AssertHeader(resp, "OData-Version", version); e != nil {
					return nil, e
				}
				var row map[string]interface{}
				e = ctx.GetJSON(resp, &row)
				return row, e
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
			check := func(row map[string]interface{}, want int) error {
				if _, present := row["Products"]; present {
					return fmt.Errorf("count-only expansion included entity collection")
				}
				for _, suffix := range []string{"@odata.nextLink", "@nextLink"} {
					if _, present := row["Products"+suffix]; present {
						return fmt.Errorf("unexpected count-only continuation")
					}
				}
				raw, ok := row["Products@odata.count"]
				if !ok && version != "4.0" {
					raw, ok = row["Products@count"]
				}
				if !ok {
					return fmt.Errorf("missing count-only annotation")
				}
				if strings.Contains(tc.metadata, "IEEE754Compatible=true") {
					if raw != strconv.Itoa(want) {
						return fmt.Errorf("count %v (%T), want string %d", raw, raw, want)
					}
				} else if raw != float64(want) {
					return fmt.Errorf("count %v, want %d", raw, want)
				}
				return nil
			}
			expansion := "Products/$count" + tc.condition
			q := url.Values{"$expand": {expansion}, "$filter": {"Name eq 'Electronics'"}}
			path := "/Categories"
			if tc.mode == "projected" || tc.mode == "keyed_projected" {
				q.Set("$select", "Name")
			}
			if tc.mode == "all" {
				q.Del("$filter")
				q.Set("$select", "Name")
				body, e := read(path, q)
				if e != nil {
					return e
				}
				values, ok := body["value"].([]interface{})
				if !ok || len(values) != 3 {
					return fmt.Errorf("expected three categories")
				}
				want := map[string]int{"Electronics": 5, "Kitchen": 1, "Furniture": 1}
				if tc.condition != "" {
					want["Electronics"] = 4
				}
				for _, v := range values {
					row, ok := v.(map[string]interface{})
					if !ok {
						return fmt.Errorf("invalid category")
					}
					name, ok := row["Name"].(string)
					n, exists := want[name]
					if !ok || !exists {
						return fmt.Errorf("unexpected category %v", row["Name"])
					}
					if e = check(row, n); e != nil {
						return e
					}
					delete(want, name)
				}
				return nil
			}
			if tc.mode == "nested" || tc.mode == "nested_projected" || tc.mode == "related" {
				if tc.mode == "related" {
					data, e := read(path, url.Values{"$filter": {"Name eq 'Electronics'"}, "$select": {"ID,Name"}})
					if e != nil {
						return e
					}
					row, e := one(data, "Electronics")
					if e != nil {
						return e
					}
					if row["ID"] == nil {
						return fmt.Errorf("missing category key")
					}
					path = fmt.Sprintf("/Categories(%v)/Products", row["ID"])
				} else {
					path = "/Products"
				}
				q.Set("$filter", "Name eq 'Laptop'")
				q.Set("$expand", "Category($expand="+expansion+")")
				if tc.mode == "nested_projected" {
					q.Set("$select", "Name")
					q.Set("$expand", "Category($select=Name;$expand="+expansion+")")
				}
				body, e := read(path, q)
				if e != nil {
					return e
				}
				row, e := one(body, "Laptop")
				if e != nil {
					return e
				}
				category, ok := row["Category"].(map[string]interface{})
				if !ok || category["Name"] != "Electronics" {
					return fmt.Errorf("missing expanded Electronics category")
				}
				return check(category, tc.count)
			}
			if strings.HasPrefix(tc.mode, "keyed") {
				data, e := read(path, url.Values{"$filter": {"Name eq 'Electronics'"}, "$select": {"ID,Name"}})
				if e != nil {
					return e
				}
				row, e := one(data, "Electronics")
				if e != nil {
					return e
				}
				if row["ID"] == nil {
					return fmt.Errorf("missing key")
				}
				path = fmt.Sprintf("/Categories(%v)", row["ID"])
				q.Del("$filter")
				row, e = read(path, q)
				if e != nil {
					return e
				}
				return check(row, tc.count)
			}
			body, e := read(path, q)
			if e != nil {
				return e
			}
			row, e := one(body, "Electronics")
			if e != nil {
				return e
			}
			return check(row, tc.count)
		})
	}
	for _, tc := range []struct{ name, path, expand string }{
		{"invalid_single", "Products", "Category/$count"},
		{"invalid_top", "Categories", "Products/$count($top=1)"},
		{"invalid_select", "Categories", "Products/$count($select=Name)"},
		{"invalid_count", "Categories", "Products/$count($count=false)"},
		{"invalid_nested", "Categories", "Products/$count($expand=Descriptions)"},
	} {
		suite.AddTest("test_expand_count_only_"+tc.name, "Invalid count-only navigation expansion: "+tc.name, func(ctx *TestContext) error {
			r, e := ctx.GET("/"+tc.path+"?"+url.Values{"$expand": {tc.expand}}.Encode(), Header{Key: "OData-MaxVersion", Value: version})
			if e != nil {
				return e
			}
			return ctx.AssertStatusCode(r, 400)
		})
	}
}
