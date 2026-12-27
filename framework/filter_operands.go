package framework

import (
	"fmt"
	"net/url"
	"reflect"
	"slices"
	"strings"
)

// FilterOperandTests checks that literal text is not reinterpreted as a
// property path, while a genuine identifier remains a column operand.
func FilterOperandTests(version, spec string) *TestSuite {
	suite := NewTestSuite("Filter operand identity ("+version+")", "Distinguish literals, aliases and property references against known fixtures.", spec)
	headers := []Header{{Key: "OData-MaxVersion", Value: version}, {Key: "Accept", Value: "application/json;odata.metadata=minimal"}}
	all := []string{"Coffee Mug", "Gaming Mouse Ultra", "Laptop", "Office Chair", "Premium Laptop Pro", "Smartphone", "Wireless Mouse"}
	allCategories := []string{"Electronics", "Furniture", "Kitchen"}
	empty := []string{}
	read := func(ctx *TestContext, path string, q url.Values) (map[string]interface{}, error) {
		r, e := ctx.GET(path+"?"+q.Encode(), headers...)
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
	names := func(ctx *TestContext, path string, q url.Values, want []string) error {
		body, e := read(ctx, path, q)
		if e != nil {
			return e
		}
		got := []string{}
		seen := map[string]bool{}
		for pages := 0; ; pages++ {
			rows, ok := body["value"].([]interface{})
			if !ok {
				return fmt.Errorf("missing collection")
			}
			for _, raw := range rows {
				row, ok := raw.(map[string]interface{})
				if !ok {
					return fmt.Errorf("invalid row")
				}
				name, ok := row["Name"].(string)
				if !ok || seen[name] {
					return fmt.Errorf("missing or duplicate fixture name: %v", row)
				}
				seen[name] = true
				got = append(got, name)
			}
			next, ok := body["@odata.nextLink"].(string)
			if !ok && version != "4.0" {
				next, _ = body["@nextLink"].(string)
			}
			if next == "" {
				break
			}
			if pages >= 20 {
				return fmt.Errorf("unexpected continuation chain")
			}
			r, e := ctx.GETNextLink(next, headers...)
			if e != nil {
				return e
			}
			if e = ctx.AssertStatusCode(r, 200); e != nil {
				return e
			}
			body = map[string]interface{}{}
			if e = ctx.GetJSON(r, &body); e != nil {
				return e
			}
		}
		slices.Sort(got)
		if !reflect.DeepEqual(got, want) {
			return fmt.Errorf("got names %v, want %v", got, want)
		}
		return nil
	}
	cases := []struct {
		name, expr, alias, path string
		want                    []string
	}{
		{"literal_eq_property_name", "Name eq 'Name'", "", "/Products", empty},
		{"literal_ne_property_name", "Name ne 'Name'", "", "/Products", all},
		{"literal_other_property", "Name eq 'Price'", "", "/Products", empty},
		{"literal_navigation_path", "Name eq 'Category/Name'", "", "/Products", empty},
		{"literal_navigation_ne", "Name ne 'Category/Name'", "", "/Products", all},
		{"literal_unknown_name", "Name eq 'UnmappedOperand'", "", "/Products", empty},
		{"literal_group", "Name eq ('Name')", "", "/Products", empty},
		{"identifier_eq", "Name eq Name", "", "/Products", all},
		{"identifier_ne", "Name ne Name", "", "/Products", empty},
		{"identifier_group", "Name eq (Name)", "", "/Products", all},
		{"numeric_identifier", "Price eq Price", "", "/Products", all},
		{"function_literal_eq", "concat(Name,'') eq 'Name'", "", "/Products", empty},
		{"function_literal_ne", "concat(Name,'') ne 'Name'", "", "/Products", all},
		{"function_identifier", "concat(Name,'') eq Name", "", "/Products", all},
		{"alias_literal_eq", "Name eq @p", "'Name'", "/Products", empty},
		{"alias_literal_ne", "Name ne @p", "'Name'", "/Products", all},
		{"alias_navigation_literal", "Name eq @p", "'Category/Name'", "/Products", empty},
		{"alias_fixture_literal", "Name eq @p", "'Laptop'", "/Products", []string{"Laptop"}},
	}
	if version != "4.0" {
		cases = append(cases, struct {
			name, expr, alias, path string
			want                    []string
		}{"filtered_count_literal", "Products/$count($filter=Name eq 'Name') eq 0", "", "/Categories", allCategories})
	}
	for _, tc := range cases {
		suite.AddTest(tc.name, "Filter operand: "+tc.name, func(ctx *TestContext) error {
			q := url.Values{"$filter": {tc.expr}, "$select": {"Name"}}
			if tc.alias != "" {
				q.Set("@p", tc.alias)
			}
			return names(ctx, tc.path, q, tc.want)
		})
	}
	if version != "4.0" {
		for _, tc := range []struct{ name, expr string }{
			{"computed_rhs", "Price lt Raised"},
			{"computed_lhs", "Raised gt Price"},
		} {
			suite.AddTest(tc.name, "Computed alias operand: "+tc.name, func(ctx *TestContext) error {
				return names(ctx, "/Products", url.Values{"$compute": {"Price add 1 as Raised"}, "$filter": {tc.expr}, "$select": {"Name"}}, all)
			})
		}
	}
	for _, tc := range []struct{ name, expr string }{
		{"unknown_identifier", "Name eq UnmappedOperand"},
		{"unknown_function_identifier", "concat(Name,'') eq UnmappedOperand"},
		{"incompatible_identifier", "Name eq Price"},
		{"incompatible_literal", "Price eq 'Price'"},
	} {
		suite.AddTest(tc.name, "Invalid filter operand: "+tc.name, func(ctx *TestContext) error {
			r, e := ctx.GET("/Products?"+url.Values{"$filter": {tc.expr}}.Encode(), headers...)
			if e != nil {
				return e
			}
			return ctx.AssertODataError(r, 400, "")
		})
	}
	for _, tc := range []struct{ name, expr, want string }{
		{"count_literal_eq", "Name eq 'Name'", "0"},
		{"count_identifier_eq", "Name eq Name", "7"},
	} {
		suite.AddTest(tc.name, "Count uses the same operand identity: "+tc.name, func(ctx *TestContext) error {
			r, e := ctx.GET("/Products/$count?"+url.Values{"$filter": {tc.expr}}.Encode(), Header{Key: "OData-MaxVersion", Value: version})
			if e != nil {
				return e
			}
			if e = ctx.AssertStatusCode(r, 200); e != nil {
				return e
			}
			if strings.TrimSpace(string(r.Body)) != tc.want {
				return fmt.Errorf("count %s, want %s", r.Body, tc.want)
			}
			return nil
		})
	}
	for _, tc := range []struct {
		name, expr string
		want       []string
	}{
		{"nested_literal_eq", "LanguageKey eq 'LanguageKey'", empty},
		{"nested_identifier_eq", "LanguageKey eq LanguageKey", []string{"DE", "EN"}},
	} {
		suite.AddTest(tc.name, "Expanded filter operand: "+tc.name, func(ctx *TestContext) error {
			body, e := read(ctx, "/Products", url.Values{"$filter": {"Name eq 'Laptop'"}, "$expand": {"Descriptions($filter=" + tc.expr + ";$select=LanguageKey;$count=true)"}})
			if e != nil {
				return e
			}
			rows, ok := body["value"].([]interface{})
			if !ok || len(rows) != 1 {
				return fmt.Errorf("expected Laptop")
			}
			row, ok := rows[0].(map[string]interface{})
			if !ok || row["Name"] != "Laptop" {
				return fmt.Errorf("wrong fixture")
			}
			children, ok := row["Descriptions"].([]interface{})
			if !ok {
				return fmt.Errorf("missing Descriptions")
			}
			got := []string{}
			for _, raw := range children {
				child, ok := raw.(map[string]interface{})
				if !ok {
					return fmt.Errorf("invalid description")
				}
				language, ok := child["LanguageKey"].(string)
				if !ok {
					return fmt.Errorf("missing language")
				}
				got = append(got, language)
			}
			slices.Sort(got)
			if !reflect.DeepEqual(got, tc.want) {
				return fmt.Errorf("description languages %v, want %v", got, tc.want)
			}
			count, ok := row["Descriptions@odata.count"]
			if !ok && version != "4.0" {
				count = row["Descriptions@count"]
			}
			if count != float64(len(tc.want)) {
				return fmt.Errorf("wrong expanded count %v", count)
			}
			return nil
		})
	}
	return suite
}
