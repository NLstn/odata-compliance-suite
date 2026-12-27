package framework

import (
	"encoding/xml"
	"fmt"
	"math"
	"net/url"
	"strings"
)

func OperationSelectionRequestTests(version, spec string) *TestSuite {
	suite := NewTestSuite("Selected bound operations and aliases ("+version+")", "Verify available bound operation advertisements and usable function parameter aliases.", spec)
	headers := func(level string) []Header {
		return []Header{{Key: "OData-Version", Value: version}, {Key: "OData-MaxVersion", Value: version}, {Key: "Accept", Value: "application/json;odata.metadata=" + level}}
	}
	get := func(ctx *TestContext, path string, params url.Values, level string) (map[string]interface{}, error) {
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
		var body map[string]interface{}
		err = ctx.GetJSON(resp, &body)
		return body, err
	}
	one := func(obj map[string]interface{}) (map[string]interface{}, error) {
		rows, ok := obj["value"].([]interface{})
		if !ok || len(rows) != 1 {
			return nil, fmt.Errorf("expected exactly one fixture")
		}
		row, ok := rows[0].(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("invalid fixture")
		}
		return row, nil
	}
	fixture := func(ctx *TestContext) (string, float64, error) {
		body, err := get(ctx, "/Products", url.Values{"$filter": {"Name eq 'Laptop'"}, "$select": {"ID,Name,Price"}}, "minimal")
		if err != nil {
			return "", 0, err
		}
		row, err := one(body)
		if err != nil {
			return "", 0, err
		}
		price, ok := row["Price"].(float64)
		if !ok || row["ID"] == nil || row["Name"] != "Laptop" || math.Abs(price-999.99) > 0.001 {
			return "", 0, fmt.Errorf("missing known Laptop fixture")
		}
		return fmt.Sprintf("/Products(%v)", row["ID"]), price, nil
	}
	selectEntity := func(ctx *TestContext, path, expr, level string, collection bool) (map[string]interface{}, error) {
		params := url.Values{"$select": {expr}}
		if collection {
			path = "/Products"
			params.Set("$filter", "Name eq 'Laptop'")
		}
		obj, err := get(ctx, path, params, level)
		if err != nil {
			return nil, err
		}
		if collection {
			return one(obj)
		}
		return obj, nil
	}
	advertisement := func(row map[string]interface{}, name string, params []string) (map[string]interface{}, error) {
		bare := "#ComplianceService." + name
		qualified := bare + "(" + strings.Join(params, ",") + ")"
		for _, key := range []string{qualified, bare} {
			if raw, ok := row[key]; ok {
				if ad, ok := raw.(map[string]interface{}); ok {
					return ad, nil
				}
			}
		}
		return nil, fmt.Errorf("missing available %s advertisement", qualified)
	}
	// Resolve only within the configured reference service and never invoke
	// a mutating action. An arbitrary external target is not a valid test URL.
	target := func(ctx *TestContext, ad map[string]interface{}, fallback, level string) (*url.URL, error) {
		service, err := url.Parse(strings.TrimRight(ctx.ServerURL(), "/") + "/")
		if err != nil {
			return nil, err
		}
		raw, hasTarget := ad["target"].(string)
		if level == "full" {
			title, ok := ad["title"].(string)
			if !ok || title == "" || !hasTarget || raw == "" {
				return nil, fmt.Errorf("full metadata advertisement lacks title or target")
			}
		}
		if !hasTarget || raw == "" {
			raw = strings.TrimPrefix(fallback, "/")
		}
		link, err := url.Parse(raw)
		if err != nil {
			return nil, err
		}
		resolved := service.ResolveReference(link)
		if resolved.Scheme != service.Scheme || resolved.Host != service.Host || resolved.User != nil || !strings.HasPrefix(resolved.Path, service.Path) {
			return nil, fmt.Errorf("operation target leaves reference service")
		}
		return resolved, nil
	}
	invoke := func(ctx *TestContext, ad map[string]interface{}, fallback, level string, aliases url.Values, want float64) error {
		u, err := target(ctx, ad, fallback, level)
		if err != nil {
			return err
		}
		q := u.Query()
		for k, vals := range aliases {
			for _, v := range vals {
				q.Add(k, v)
			}
		}
		u.RawQuery = q.Encode()
		// The target must identify the exact fixture and read-only function,
		// not just any endpoint whose numeric result happens to match.
		expectedBinding, expectedCall, ok := strings.Cut(fallback, "/ComplianceService.")
		if !ok {
			return fmt.Errorf("invalid expected function URL")
		}
		expectedName, _, _ := strings.Cut(expectedCall, "(")
		lastSlash := strings.LastIndex(u.Path, "/")
		if lastSlash < 0 || !strings.HasSuffix(u.Path[:lastSlash], expectedBinding) {
			return fmt.Errorf("advertised target is not bound to the fixture")
		}
		actualName, _, _ := strings.Cut(u.Path[lastSlash+1:], "(")
		if actualName != expectedName && actualName != "ComplianceService."+expectedName {
			return fmt.Errorf("advertised target is not the selected function")
		}
		resp, err := ctx.GETNextLink(u.String(), headers("minimal")...)
		if err != nil {
			return err
		}
		if err = ctx.AssertStatusCode(resp, 200); err != nil {
			return err
		}
		var body map[string]interface{}
		if err = ctx.GetJSON(resp, &body); err != nil {
			return err
		}
		val, ok := body["value"].(float64)
		if !ok || math.Abs(val-want) > 0.001 {
			return fmt.Errorf("function target yielded %v, want %v", body["value"], want)
		}
		return nil
	}
	for _, level := range []string{"full", "minimal"} {
		suite.AddTest("function_"+level, "Selected bound function provides usable invocation information", func(ctx *TestContext) error {
			path, price, err := fixture(ctx)
			if err != nil {
				return err
			}
			for _, collection := range []bool{false, true} {
				obj, err := selectEntity(ctx, path, "Name,ComplianceService.GetTotalPrice", level, collection)
				if err != nil {
					return err
				}
				if obj["Name"] != "Laptop" {
					return fmt.Errorf("requested scalar lost")
				}
				if !collection {
					context, ok := obj["@odata.context"].(string)
					if !ok {
						context, ok = obj["@context"].(string)
					}
					if !ok || !strings.Contains(context, "ComplianceService.GetTotalPrice") || !strings.Contains(context, "Name") {
						return fmt.Errorf("context does not describe the selected function and scalar")
					}
				}
				ad, err := advertisement(obj, "GetTotalPrice", []string{"taxRate"})
				if err != nil {
					return err
				}
				if err = invoke(ctx, ad, path+"/ComplianceService.GetTotalPrice(taxRate=@taxRate)", level, url.Values{"@taxRate": {"0.2"}}, price*1.2); err != nil {
					return err
				}
			}
			return nil
		})
		suite.AddTest("action_"+level, "Selected action advertises a bound target without executing it", func(ctx *TestContext) error {
			path, price, err := fixture(ctx)
			if err != nil {
				return err
			}
			for _, collection := range []bool{false, true} {
				obj, err := selectEntity(ctx, path, "Name,ComplianceService.ApplyDiscount", level, collection)
				if err != nil {
					return err
				}
				if obj["Name"] != "Laptop" {
					return fmt.Errorf("requested scalar lost")
				}
				ad, err := advertisement(obj, "ApplyDiscount", nil)
				if err != nil {
					return err
				}
				u, err := target(ctx, ad, path+"/ComplianceService.ApplyDiscount", level)
				if err != nil {
					return err
				}
				if !(strings.HasSuffix(u.Path, path+"/ComplianceService.ApplyDiscount") || strings.HasSuffix(u.Path, path+"/ApplyDiscount")) {
					return fmt.Errorf("action target not bound to known Laptop")
				}
			}
			obj, err := get(ctx, path, url.Values{"$select": {"Price"}}, "minimal")
			if err != nil {
				return err
			}
			if obj["Price"] != price {
				return fmt.Errorf("GET advertisement mutated persisted Price")
			}
			return nil
		})
	}
	suite.AddTest("specific_overload", "Request an explicitly named function overload", func(ctx *TestContext) error {
		path, price, err := fixture(ctx)
		if err != nil {
			return err
		}
		obj, err := selectEntity(ctx, path, "Name,ComplianceService.CalculatePrice(discount,tax)", "full", false)
		if err != nil {
			return err
		}
		ad, ok := obj["#ComplianceService.CalculatePrice(discount,tax)"].(map[string]interface{})
		if !ok {
			// Parameter-name order is not significant to overload identity.
			ad, ok = obj["#ComplianceService.CalculatePrice(tax,discount)"].(map[string]interface{})
		}
		if !ok {
			return fmt.Errorf("specific overload was not distinguished in its advertisement name")
		}
		return invoke(ctx, ad, path+"/ComplianceService.CalculatePrice(discount=@discount,tax=@tax)", "full", url.Values{"@discount": {"10"}, "@tax": {"5"}}, price*0.9*1.05)
	})
	suite.AddTest("overloads", "Qualified function selection includes applicable overload invocation information", func(ctx *TestContext) error {
		path, price, err := fixture(ctx)
		if err != nil {
			return err
		}
		obj, err := selectEntity(ctx, path, "Name,ComplianceService.CalculatePrice", "full", false)
		if err != nil {
			return err
		}
		ad, err := advertisement(obj, "CalculatePrice", []string{"discount"})
		if err != nil {
			return err
		}
		if err = invoke(ctx, ad, path+"/ComplianceService.CalculatePrice(discount=@discount)", "full", url.Values{"@discount": {"10"}}, price*0.9); err != nil {
			return err
		}
		ad, err = advertisement(obj, "CalculatePrice", []string{"discount", "tax"})
		if err != nil {
			return err
		}
		return invoke(ctx, ad, path+"/ComplianceService.CalculatePrice(discount=@discount,tax=@tax)", "full", url.Values{"@discount": {"10"}, "@tax": {"5"}}, price*0.9*1.05)
	})
	suite.AddTest("operations_only", "Operation-only select is accepted", func(ctx *TestContext) error {
		path, price, err := fixture(ctx)
		if err != nil {
			return err
		}
		obj, err := selectEntity(ctx, path, "ComplianceService.GetTotalPrice", "full", true)
		if err != nil {
			return err
		}
		ad, err := advertisement(obj, "GetTotalPrice", []string{"taxRate"})
		if err != nil {
			return err
		}
		return invoke(ctx, ad, path+"/ComplianceService.GetTotalPrice(taxRate=@taxRate)", "full", url.Values{"@taxRate": {"0.2"}}, price*1.2)
	})
	suite.AddTest("schema_wildcard", "Advertise all declared applicable entity-bound operation names in schema", func(ctx *TestContext) error {
		path, _, err := fixture(ctx)
		if err != nil {
			return err
		}
		resp, err := ctx.GET("/$metadata", Header{Key: "OData-MaxVersion", Value: version}, Header{Key: "Accept", Value: "application/xml"})
		if err != nil {
			return err
		}
		if err = ctx.AssertStatusCode(resp, 200); err != nil {
			return err
		}
		type operation struct {
			Name    string `xml:"Name,attr"`
			IsBound bool   `xml:"IsBound,attr"`
			Params  []struct {
				Name string `xml:"Name,attr"`
				Type string `xml:"Type,attr"`
			} `xml:"Parameter"`
		}
		var doc struct {
			Schemas []struct {
				Namespace string      `xml:"Namespace,attr"`
				Functions []operation `xml:"Function"`
				Actions   []operation `xml:"Action"`
			} `xml:"DataServices>Schema"`
		}
		if err = xml.Unmarshal(resp.Body, &doc); err != nil {
			return err
		}
		expected := map[string]bool{}
		for _, schema := range doc.Schemas {
			if schema.Namespace != "ComplianceService" {
				continue
			}
			for _, op := range append(schema.Functions, schema.Actions...) {
				if op.IsBound && len(op.Params) > 0 && op.Params[0].Type == "ComplianceService.Product" {
					expected["#"+schema.Namespace+"."+op.Name] = true
				}
			}
		}
		if !expected["#ComplianceService.GetTotalPrice"] || !expected["#ComplianceService.ApplyDiscount"] {
			return fmt.Errorf("known bound operations absent in metadata")
		}
		obj, err := selectEntity(ctx, path, "Name,ComplianceService.*", "full", false)
		if err != nil {
			return err
		}
		seen := map[string]bool{}
		for key := range obj {
			if !strings.HasPrefix(key, "#ComplianceService.") {
				continue
			}
			name, _, _ := strings.Cut(key, "(")
			if !expected[name] {
				return fmt.Errorf("advertised unbindable operation %s", key)
			}
			if ad, ok := obj[key].(map[string]interface{}); ok {
				if _, err = target(ctx, ad, "", "full"); err != nil {
					return err
				}
				seen[name] = true
			}
		}
		// Multiple overloads can advertise the same operation name.
		// Collect names without incorrectly treating the second overload as unrelated.
		for name := range expected {
			if !seen[name] {
				return fmt.Errorf("missing available operation %s", name)
			}
		}
		return nil
	})
	for _, tc := range []struct{ id, name string }{{"unbound_ignored", "GetProductStats"}, {"unbound_action_ignored", "ResetAllPrices"}, {"unknown_ignored", "NotRegisteredOperation"}} {
		suite.AddTest(tc.id, "Unbindable individual operation selection is ignored", func(ctx *TestContext) error {
			path, _, err := fixture(ctx)
			if err != nil {
				return err
			}
			obj, err := selectEntity(ctx, path, "Name,ComplianceService."+tc.name, "full", false)
			if err != nil {
				return err
			}
			if obj["Name"] != "Laptop" {
				return fmt.Errorf("requested entity value lost")
			}
			for k, v := range obj {
				if strings.HasPrefix(k, "#ComplianceService."+tc.name) && v != nil {
					return fmt.Errorf("advertised unbindable operation")
				}
			}
			return nil
		})
	}
	if version != "4.0" {
		suite.AddTest("operation_and_property_options", "Operation selection coexists with property-local options", func(ctx *TestContext) error {
			path, price, err := fixture(ctx)
			if err != nil {
				return err
			}
			for _, collection := range []bool{false, true} {
				obj, err := selectEntity(ctx, path, "Name,Labels($orderby=$it;$top=1;$count=true),ComplianceService.GetTotalPrice", "full", collection)
				if err != nil {
					return err
				}
				vals, ok := obj["Labels"].([]interface{})
				if !ok || len(vals) != 1 || vals[0] != "featured" {
					return fmt.Errorf("property-local options lost")
				}
				count, ok := obj["Labels@odata.count"]
				if !ok {
					count, ok = obj["Labels@count"]
				}
				if !ok || count != float64(2) {
					return fmt.Errorf("property-local count lost")
				}
				ad, err := advertisement(obj, "GetTotalPrice", []string{"taxRate"})
				if err != nil {
					return err
				}
				if err = invoke(ctx, ad, path+"/ComplianceService.GetTotalPrice(taxRate=@taxRate)", "full", url.Values{"@taxRate": {"0.2"}}, price*1.2); err != nil {
					return err
				}
			}
			return nil
		})
	}
	suite.AddTest("alias_numeric", "Function invocation resolves numeric path argument aliases", func(ctx *TestContext) error {
		path, price, err := fixture(ctx)
		if err != nil {
			return err
		}
		obj, err := get(ctx, path+"/ComplianceService.GetTotalPrice(taxRate=@p)", url.Values{"@p": {"0.2"}}, "minimal")
		if err != nil {
			return err
		}
		val, ok := obj["value"].(float64)
		if !ok || math.Abs(val-price*1.2) > 0.001 {
			return fmt.Errorf("wrong numeric alias result %v", obj)
		}
		return nil
	})
	suite.AddTest("alias_reused_overload", "Reuse one alias across overloaded function arguments", func(ctx *TestContext) error {
		obj, err := get(ctx, "/Calculate(a=@p,b=@p)", url.Values{"@p": {"21"}}, "minimal")
		if err != nil {
			return err
		}
		if obj["value"] != float64(42) {
			return fmt.Errorf("wrong reused alias result %v", obj)
		}
		return nil
	})
	suite.AddTest("alias_quoted_string", "Quoted string alias retains quote, comma and literal @ characters", func(ctx *TestContext) error {
		obj, err := get(ctx, "/Convert(input=@p)", url.Values{"@p": {"'@a, O''Reilly & x=y'"}}, "minimal")
		if err != nil {
			return err
		}
		if obj["value"] != "String: @a, O'Reilly & x=y" {
			return fmt.Errorf("wrong alias string %v", obj)
		}
		return nil
	})
	suite.AddTest("string_not_alias", "A quoted string starting with @ is not an alias", func(ctx *TestContext) error {
		obj, err := get(ctx, "/Convert(input='%40literal')", nil, "minimal")
		if err != nil {
			return err
		}
		if obj["value"] != "String: @literal" {
			return fmt.Errorf("literal mistaken for alias")
		}
		return nil
	})
	for _, tc := range []struct {
		id     string
		params url.Values
		want   string
	}{{"alias_missing_nullable", nil, "null"}, {"alias_explicit_null", url.Values{"@label": {"null"}}, "null"}, {"alias_nullable_value", url.Values{"@label": {"'label'"}}, "label: label"}} {
		suite.AddTest(tc.id, "Nullable parameter alias has its actual value, including null", func(ctx *TestContext) error {
			path, _, err := fixture(ctx)
			if err != nil {
				return err
			}
			obj, err := get(ctx, path+"/DescribeNullable(label=@label)", tc.params, "minimal")
			if err != nil {
				return err
			}
			if obj["value"] != tc.want {
				return fmt.Errorf("nullable alias result %v, want %s", obj, tc.want)
			}
			return nil
		})
	}
	for _, tc := range []struct {
		id     string
		params url.Values
	}{{"alias_duplicate", url.Values{"@p": {"1", "2"}}}, {"alias_missing_required", nil}, {"alias_explicit_null_required", url.Values{"@p": {"null"}}}, {"alias_wrong_type", url.Values{"@p": {"'wrong'"}}}} {
		suite.AddTest(tc.id, "Invalid non-nullable numeric function argument is rejected", func(ctx *TestContext) error {
			path, _, err := fixture(ctx)
			if err != nil {
				return err
			}
			path += "/GetTotalPrice(taxRate=@p)"
			if len(tc.params) > 0 {
				path += "?" + tc.params.Encode()
			}
			resp, err := ctx.GET(path, headers("minimal")...)
			if err != nil {
				return err
			}
			return ctx.AssertStatusCode(resp, 400)
		})
	}
	return suite
}
