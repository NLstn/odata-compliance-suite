package framework

import (
	"fmt"
	"net/url"
	"reflect"
	"strings"
)

// AddExpandedClientLimitTests checks the final page boundary independently of
// the service's internal page size. A client $top is a limit on the entire
// expanded result, not a page-size hint.
func AddExpandedClientLimitTests(suite *TestSuite, version string) {
	for _, tc := range []struct {
		name, options, level string
		want                 []string
	}{
		{"zero", "$orderby=LanguageKey;$top=0", "minimal", []string{}},
		{"one", "$orderby=LanguageKey;$top=1", "minimal", []string{"DE"}},
		{"one_full", "$orderby=LanguageKey desc;$top=1", "full", []string{"EN"}},
		{"one_none", "$orderby=LanguageKey;$top=1", "none", []string{"DE"}},
		{"filtered_projection", "$filter=LanguageKey ne 'ZZ';$orderby=LanguageKey desc;$select=LanguageKey;$top=1", "minimal", []string{"EN"}},
		{"offset", "$orderby=LanguageKey;$skip=1;$top=1", "minimal", []string{"EN"}},
		{"beyond_available", "$orderby=LanguageKey;$skip=2;$top=1", "minimal", []string{}},
	} {
		suite.AddTest("test_expanded_client_limit_"+tc.name, "Keyed expanded collection ends at the requested client limit ("+tc.name+")", func(ctx *TestContext) error {
			headers := []Header{{Key: "OData-MaxVersion", Value: version}, {Key: "Accept", Value: "application/json;odata.metadata=" + tc.level}}
			read := func(path string) (map[string]interface{}, error) {
				var resp *HTTPResponse
				var err error
				if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
					resp, err = ctx.GETNextLink(path, headers...)
				} else {
					resp, err = ctx.GET(path, headers...)
				}
				if err != nil {
					return nil, err
				}
				if err = ctx.AssertStatusCode(resp, 200); err != nil {
					return nil, err
				}
				if err = ctx.AssertHeader(resp, "OData-Version", version); err != nil {
					return nil, err
				}
				var body map[string]interface{}
				err = ctx.GetJSON(resp, &body)
				return body, err
			}
			fixture, err := read("/Products?" + url.Values{"$filter": {"Name eq 'Laptop'"}, "$select": {"ID,Name"}}.Encode())
			if err != nil {
				return err
			}
			rows, ok := fixture["value"].([]interface{})
			if !ok || len(rows) != 1 {
				return fmt.Errorf("missing Laptop fixture")
			}
			product, ok := rows[0].(map[string]interface{})
			if !ok || product["Name"] != "Laptop" || product["ID"] == nil {
				return fmt.Errorf("invalid Laptop fixture")
			}
			path := fmt.Sprintf("/Products(%v)?", product["ID"]) + url.Values{"$expand": {"Descriptions(" + tc.options + ")"}}.Encode()
			body, err := read(path)
			if err != nil {
				return err
			}
			values, ok := body["Descriptions"].([]interface{})
			if !ok {
				return fmt.Errorf("expected expanded Descriptions array")
			}
			got := make([]string, 0, len(tc.want))
			seen := map[string]bool{}
			collect := func(values []interface{}) error {
				for _, v := range values {
					row, ok := v.(map[string]interface{})
					if !ok {
						return fmt.Errorf("invalid expanded row")
					}
					key, ok := row["LanguageKey"].(string)
					if !ok {
						return fmt.Errorf("missing LanguageKey")
					}
					got = append(got, key)
				}
				return nil
			}
			if err = collect(values); err != nil {
				return err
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
			link, err := next(body, "Descriptions")
			if err != nil {
				return err
			}
			service, err := url.Parse(strings.TrimRight(ctx.ServerURL(), "/") + "/")
			if err != nil {
				return err
			}
			for link != "" {
				if len(got) >= len(tc.want) {
					return fmt.Errorf("final expanded page must not have a next link after %d requested items: %s", len(got), link)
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
				page, e := read(u.String())
				if e != nil {
					return e
				}
				values, ok = page["value"].([]interface{})
				if !ok {
					return fmt.Errorf("invalid continuation collection")
				}
				if e = collect(values); e != nil {
					return e
				}
				link, e = next(page, "")
				if e != nil {
					return e
				}
			}
			if !reflect.DeepEqual(got, tc.want) {
				return fmt.Errorf("expanded client limit returned %v, want %v", got, tc.want)
			}
			return nil
		})
	}
}
