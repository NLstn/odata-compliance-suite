package framework

import (
	"fmt"
	"net/url"
	"reflect"
	"strconv"
	"strings"
)

// AddExpandedCountTests verifies counts against the fixed reference fixtures,
// independently of the size and shape of the returned expanded array.
func AddExpandedCountTests(suite *TestSuite, version string) {
	all := []string{"Gaming Mouse Ultra", "Laptop", "Premium Laptop Pro", "Smartphone", "Wireless Mouse"}
	for _, tc := range []struct {
		name, options, mode, level string
		count                      int
		want                       []string
	}{
		{"collection_all", "", "collection", "minimal", 5, all},
		{"collection_top", ";$top=1", "collection", "minimal", 5, all[:1]},
		{"projected_top", ";$top=1;$select=Name", "projected", "minimal", 5, all[:1]},
		{"collection_zero", ";$top=0", "collection", "minimal", 5, []string{}},
		{"projected_zero", ";$top=0;$select=Name", "projected", "minimal", 5, []string{}},
		{"keyed_offset", ";$skip=1;$top=1", "keyed", "minimal", 5, all[1:2]},
		{"keyed_projected_offset", ";$skip=1;$top=2;$select=Name", "keyed_projected", "full", 5, all[1:3]},
		{"keyed_skip_only", ";$skip=3", "keyed", "none", 5, all[3:]},
		{"empty_remainder", ";$skip=10;$top=1", "projected", "minimal", 5, []string{}},
		{"filtered_top", ";$filter=Name ne 'Laptop';$top=1", "collection", "minimal", 4, all[:1]},
		{"filtered_skip", ";$filter=Name ne 'Laptop';$skip=1;$top=1;$select=Name", "keyed_projected", "minimal", 4, all[2:3]},
		{"filtered_empty", ";$filter=Name eq 'Not a fixture';$top=1", "keyed", "minimal", 0, []string{}},
		{"nested", ";$top=1;$select=Name", "nested", "minimal", 5, all[:1]},
		{"nested_projected", ";$top=0;$select=Name", "nested_projected", "minimal", 5, []string{}},
		{"ieee754", ";$top=1", "projected", "minimal;IEEE754Compatible=true", 5, all[:1]},
		{"keyed_ieee754", ";$top=1", "keyed_projected", "minimal;IEEE754Compatible=true", 5, all[:1]},
		{"navigation_nested", ";$top=1;$select=Name", "navigation_nested", "minimal", 5, all[:1]},
		{"ref_zero", ";$top=0", "ref_keyed", "minimal", 5, []string{}},
		{"ref_filtered", ";$filter=Name eq 'Laptop';$top=1", "ref_keyed", "minimal", 1, []string{"Laptop"}},
	} {
		suite.AddTest("test_expanded_count_"+tc.name, "Expanded count precedes client pagination and projection ("+tc.name+")", func(ctx *TestContext) error {
			headers := []Header{{Key: "OData-MaxVersion", Value: version}, {Key: "Accept", Value: "application/json;odata.metadata=" + tc.level}}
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
				var body map[string]interface{}
				e = ctx.GetJSON(r, &body)
				return body, e
			}
			one := func(body map[string]interface{}, name string) (map[string]interface{}, error) {
				rows, ok := body["value"].([]interface{})
				if !ok || len(rows) != 1 {
					return nil, fmt.Errorf("missing fixture %s", name)
				}
				row, ok := rows[0].(map[string]interface{})
				if !ok || row["Name"] != name || row["ID"] == nil {
					return nil, fmt.Errorf("invalid fixture %s", name)
				}
				return row, nil
			}
			expand := "Products($count=true;$orderby=Name" + tc.options + ")"
			if tc.mode == "ref_keyed" {
				expand = "Products/$ref($count=true" + tc.options + ")"
			}
			q := url.Values{"$expand": {expand}, "$filter": {"Name eq 'Electronics'"}}
			path := "/Categories"
			var body map[string]interface{}
			var err error
			switch tc.mode {
			case "keyed", "keyed_projected", "ref_keyed", "navigation_nested":
				f, e := read(path, url.Values{"$filter": {"Name eq 'Electronics'"}, "$select": {"ID,Name"}})
				if e != nil {
					return e
				}
				row, e := one(f, "Electronics")
				if e != nil {
					return e
				}
				path = fmt.Sprintf("/Categories(%v)", row["ID"])
				q.Del("$filter")
				if tc.mode == "keyed_projected" {
					q.Set("$select", "Name")
				}
				if tc.mode == "navigation_nested" {
					q.Set("$filter", "Name eq 'Laptop'")
					q.Set("$expand", "Category($expand="+expand+")")
					f, e = read(path+"/Products", q)
					if e != nil {
						return e
					}
					row, e = one(f, "Laptop")
					if e != nil {
						return e
					}
					var ok bool
					body, ok = row["Category"].(map[string]interface{})
					if !ok {
						return fmt.Errorf("missing expanded Category")
					}
				} else {
					body, err = read(path, q)
				}
			case "nested", "nested_projected":
				q.Set("$filter", "Name eq 'Laptop'")
				q.Set("$expand", "Category($expand="+expand+")")
				if tc.mode == "nested_projected" {
					q.Set("$select", "Name")
					q.Set("$expand", "Category($select=Name;$expand="+expand+")")
				}
				f, e := read("/Products", q)
				if e != nil {
					return e
				}
				row, e := one(f, "Laptop")
				if e != nil {
					return e
				}
				var ok bool
				body, ok = row["Category"].(map[string]interface{})
				if !ok {
					return fmt.Errorf("missing expanded Category")
				}
			default:
				if tc.mode == "projected" {
					q.Set("$select", "Name")
				}
				f, e := read(path, q)
				if e != nil {
					return e
				}
				body, err = one(f, "Electronics")
			}
			if err != nil {
				return err
			}
			raw, ok := body["Products@odata.count"]
			if !ok {
				raw, ok = body["Products@count"]
			}
			if !ok {
				return fmt.Errorf("missing expanded count")
			}
			if strings.Contains(tc.level, "IEEE754Compatible=true") {
				if raw != strconv.Itoa(tc.count) {
					return fmt.Errorf("IEEE754 expanded count = %v (%T), want string %d", raw, raw, tc.count)
				}
			} else if raw != float64(tc.count) {
				return fmt.Errorf("expanded count = %v, want %d", raw, tc.count)
			}
			rows, ok := body["Products"].([]interface{})
			if !ok {
				return fmt.Errorf("missing expanded Products array")
			}
			got := make([]string, 0, len(tc.want))
			var refID string
			if tc.mode == "ref_keyed" && len(tc.want) > 0 {
				f, e := read("/Products", url.Values{"$filter": {"Name eq 'Laptop'"}, "$select": {"ID,Name"}})
				if e != nil {
					return e
				}
				row, e := one(f, "Laptop")
				if e != nil {
					return e
				}
				refID = fmt.Sprintf("Products(%v)", row["ID"])
			}
			service, e := url.Parse(strings.TrimRight(ctx.ServerURL(), "/") + "/")
			if e != nil {
				return e
			}
			collect := func(rows []interface{}) error {
				for _, item := range rows {
					row, ok := item.(map[string]interface{})
					if !ok {
						return fmt.Errorf("invalid child")
					}
					if tc.mode == "ref_keyed" {
						raw, ok := row["@odata.id"].(string)
						if !ok {
							raw, ok = row["@id"].(string)
						}
						if !ok {
							return fmt.Errorf("missing entity reference ID")
						}
						link, e := url.Parse(raw)
						if e != nil {
							return e
						}
						resolved := service.ResolveReference(link)
						if resolved.Scheme != service.Scheme || resolved.Host != service.Host || resolved.User != nil || resolved.Path != service.ResolveReference(&url.URL{Path: refID}).Path {
							return fmt.Errorf("unexpected reference %s", raw)
						}
						got = append(got, "Laptop")
					} else {
						name, ok := row["Name"].(string)
						if !ok {
							return fmt.Errorf("missing child name")
						}
						got = append(got, name)
					}
				}
				return nil
			}
			if e = collect(rows); e != nil {
				return e
			}
			next := func(obj map[string]interface{}, prefix string) (string, error) {
				for _, key := range []string{prefix + "@odata.nextLink", prefix + "@nextLink"} {
					if raw, ok := obj[key]; ok {
						link, ok := raw.(string)
						if !ok || link == "" {
							return "", fmt.Errorf("invalid %s", key)
						}
						return link, nil
					}
				}
				return "", nil
			}
			link, e := next(body, "Products")
			if e != nil {
				return e
			}
			seen := map[string]bool{}
			for link != "" {
				if len(got) >= len(tc.want) {
					return fmt.Errorf("unexpected continuation after final expanded page")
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
				rows, ok = page["value"].([]interface{})
				if !ok {
					return fmt.Errorf("invalid continuation collection")
				}
				if e = collect(rows); e != nil {
					return e
				}
				link, e = next(page, "")
				if e != nil {
					return e
				}
			}

			if !reflect.DeepEqual(got, tc.want) {
				return fmt.Errorf("expanded values %v, want %v", got, tc.want)
			}
			return nil
		})
	}
	for _, tc := range []struct{ name, option string }{
		{"select", "$select=Name"},
		{"expand", "$expand=Category"},
	} {
		suite.AddTest("test_expanded_ref_invalid_"+tc.name, "Reference expansion cannot request expanded entity "+tc.name+" fields", func(ctx *TestContext) error {
			path := "/Categories?" + url.Values{"$expand": {"Products/$ref($count=true;" + tc.option + ")"}}.Encode()
			resp, e := ctx.GET(path, Header{Key: "OData-MaxVersion", Value: version})
			if e != nil {
				return e
			}
			return ctx.AssertStatusCode(resp, 400)
		})
	}

}
