package framework

import (
	"encoding/xml"
	"fmt"
	"math"
	"net/url"
	"sort"
	"strings"
)

func OperationInvocationContractTests(version, spec string) *TestSuite {
	suite := NewTestSuite("Operation invocation contract ("+version+")", "Qualified operations, exact results and invalid method/parameter requests.", spec)
	max := Header{Key: "OData-MaxVersion", Value: version}
	fixture := func(ctx *TestContext) (string, float64, error) {
		collection, err := ctx.GET("/Products?"+(url.Values{"$filter": {"Name eq 'Laptop'"}}).Encode(), max)
		if err != nil {
			return "", 0, err
		}
		items, err := ctx.ParseEntityCollection(collection)
		if err != nil || len(items) != 1 {
			return "", 0, fmt.Errorf("Laptop fixture not unique")
		}
		id, ok := items[0]["ID"].(string)
		if !ok || id == "" {
			return "", 0, fmt.Errorf("Laptop fixture missing ID")
		}
		path := "/Products(" + id + ")"
		r, err := ctx.GET(path, max)
		if err != nil {
			return "", 0, err
		}
		if err = ctx.AssertStatusCode(r, 200); err != nil {
			return "", 0, err
		}
		var body map[string]interface{}
		if err = ctx.GetJSON(r, &body); err != nil {
			return "", 0, err
		}
		price, ok := body["Price"].(float64)
		if !ok {
			return "", 0, fmt.Errorf("fixture price missing")
		}
		return path, price, nil
	}
	readPrice := func(ctx *TestContext, path string) (float64, error) {
		r, e := ctx.GET(path, max)
		if e != nil {
			return 0, e
		}
		if e = ctx.AssertStatusCode(r, 200); e != nil {
			return 0, e
		}
		var body map[string]interface{}
		if e = ctx.GetJSON(r, &body); e != nil {
			return 0, e
		}
		price, ok := body["Price"].(float64)
		if !ok {
			return 0, fmt.Errorf("missing persisted price")
		}
		return price, nil
	}
	suite.AddTest("qualified_bound_function", "Qualified entity-bound function returns exact price calculation without changing entity", func(ctx *TestContext) error {
		path, price, err := fixture(ctx)
		if err != nil {
			return err
		}
		r, err := ctx.GET(path+"/ComplianceService.GetTotalPrice(taxRate=0.25)", max)
		if err != nil {
			return err
		}
		if err = ctx.AssertStatusCode(r, 200); err != nil {
			return err
		}
		var body map[string]interface{}
		if err = ctx.GetJSON(r, &body); err != nil {
			return err
		}
		got, ok := body["value"].(float64)
		if !ok || math.Abs(got-price*1.25) > 0.001 {
			return fmt.Errorf("incorrect function result %v", body)
		}
		after, err := readPrice(ctx, path)
		if err != nil {
			return err
		}
		if after != price {
			return fmt.Errorf("function mutated its binding")
		}
		return nil
	})
	suite.AddTest("qualified_collection_function", "Collection-bound qualified function returns average of actual collection", func(ctx *TestContext) error {
		all, err := ctx.GET("/Products?$select=Price", max)
		if err != nil {
			return err
		}
		rows, err := ctx.ParseEntityCollection(all)
		if err != nil || len(rows) == 0 {
			return fmt.Errorf("empty fixture: %v", err)
		}
		var sum float64
		for _, row := range rows {
			price, ok := row["Price"].(float64)
			if !ok {
				return fmt.Errorf("missing price")
			}
			sum += price
		}
		r, err := ctx.GET("/Products/ComplianceService.GetAveragePrice()", max)
		if err != nil {
			return err
		}
		if err = ctx.AssertStatusCode(r, 200); err != nil {
			return err
		}
		var body map[string]interface{}
		if err = ctx.GetJSON(r, &body); err != nil {
			return err
		}
		got, ok := body["value"].(float64)
		if !ok || math.Abs(got-sum/float64(len(rows))) > 0.001 {
			return fmt.Errorf("incorrect average: %v", body)
		}
		return nil
	})
	suite.AddTest("inline_parameter_order", "Unbound function imports honor inline parameters independently of order", func(ctx *TestContext) error {
		path, _, err := fixture(ctx)
		if err != nil {
			return err
		}
		q := url.Values{"$filter": {"Name eq 'Laptop'"}, "$select": {"ID"}}
		exact, err := ctx.GET("/Products?"+q.Encode(), max)
		if err != nil {
			return err
		}
		expected, err := ctx.ParseEntityCollection(exact)
		if err != nil || len(expected) != 1 {
			return fmt.Errorf("ambiguous Laptop fixture %s", path)
		}
		for _, expr := range []string{"name='Laptop',maxPrice=1000", "maxPrice=1000,name='Laptop'"} {
			r, err := ctx.GET("/FindProducts("+expr+")", max)
			if err != nil {
				return err
			}
			if err = ctx.AssertStatusCode(r, 200); err != nil {
				return err
			}
			got, err := ctx.ParseEntityCollection(r)
			if err != nil || len(got) != 1 || got[0]["ID"] != expected[0]["ID"] {
				return fmt.Errorf("incorrect inline parameter result: %v", got)
			}
		}
		return nil
	})
	suite.AddTestWithCapabilities("qualified_bound_action", "Bound action uses qualified path and persists exact result", []RequiredCapability{Require(CapInsert, "Products"), Require(CapUpdate, "Products"), Require(CapDelete, "Products")}, func(ctx *TestContext) error {
		r, e := ctx.POST("/Products", map[string]interface{}{"Name": "Invocation Fixture", "Price": 100, "Status": 1}, max)
		if e != nil {
			return e
		}
		if e = ctx.AssertStatusCode(r, 201); e != nil {
			return e
		}
		var body map[string]interface{}
		if e = ctx.GetJSON(r, &body); e != nil {
			return e
		}
		id, ok := body["ID"].(string)
		if !ok || id == "" {
			return fmt.Errorf("missing fixture identifier")
		}
		path := "/Products(" + id + ")"
		defer func() { _, _ = ctx.DELETE(path, max, Header{Key: "If-Match", Value: "*"}) }()
		result, e := ctx.POST(path+"/ComplianceService.ApplyDiscount", map[string]interface{}{"percentage": 25}, max)
		if e != nil {
			return e
		}
		if e = ctx.AssertStatusCode(result, 200); e != nil {
			return e
		}
		var returned map[string]interface{}
		if e = ctx.GetJSON(result, &returned); e != nil {
			return e
		}
		if returned["ID"] != id || returned["Price"] != 75.0 {
			return fmt.Errorf("wrong action representation")
		}
		got, e := readPrice(ctx, path)
		if e != nil {
			return e
		}
		if got != 75 {
			return fmt.Errorf("action not persisted")
		}
		return nil
	})
	suite.AddTest("invalid_function_parameters", "Missing and wrong-typed required parameters reject read-only function", func(ctx *TestContext) error {
		path, _, err := fixture(ctx)
		if err != nil {
			return err
		}
		for _, params := range []string{"", "taxRate='bad'"} {
			r, e := ctx.GET(path+"/ComplianceService.GetTotalPrice("+params+")", max)
			if e != nil {
				return e
			}
			if e = ctx.AssertODataError(r, 400, ""); e != nil {
				return e
			}
		}
		return nil
	})
	suite.AddTest("invalid_action_requests", "Action rejects GET and invalid parameters without changing its target", func(ctx *TestContext) error {
		path, price, err := fixture(ctx)
		if err != nil {
			return err
		}
		target := path + "/ComplianceService.ApplyDiscount"
		r, err := ctx.GET(target, max)
		if err != nil {
			return err
		}
		if r.StatusCode < 400 || r.StatusCode >= 500 {
			return fmt.Errorf("GET action returned %d", r.StatusCode)
		}
		for _, payload := range []map[string]interface{}{{}, {"percentage": "invalid"}} {
			r, err = ctx.POST(target, payload, max)
			if err != nil {
				return err
			}
			if err = ctx.AssertODataError(r, 400, ""); err != nil {
				return err
			}
		}
		after, err := readPrice(ctx, path)
		if err != nil {
			return err
		}
		if after != price {
			return fmt.Errorf("invalid action changed target")
		}
		return nil
	})
	suite.AddTest("overload_metadata", "Metadata action overloads are unique by binding type and function overloads have compatible return types", func(ctx *TestContext) error {
		r, err := ctx.GET("/$metadata", max, Header{Key: "Accept", Value: "application/xml"})
		if err != nil {
			return err
		}
		if err = ctx.AssertStatusCode(r, 200); err != nil {
			return err
		}
		type param struct {
			Name string `xml:"Name,attr"`
			Type string `xml:"Type,attr"`
		}
		type operation struct {
			Name       string  `xml:"Name,attr"`
			IsBound    bool    `xml:"IsBound,attr"`
			Params     []param `xml:"Parameter"`
			ReturnType struct {
				Type string `xml:"Type,attr"`
			} `xml:"ReturnType"`
		}
		var doc struct {
			Schemas []struct {
				Namespace string      `xml:"Namespace,attr"`
				Functions []operation `xml:"Function"`
				Actions   []operation `xml:"Action"`
			} `xml:"DataServices>Schema"`
		}
		if err = xml.Unmarshal(r.Body, &doc); err != nil {
			return err
		}
		if len(doc.Schemas) == 0 {
			return fmt.Errorf("metadata contains no schema")
		}
		for _, schema := range doc.Schemas {
			actions := map[string]bool{}
			funcs := map[string]bool{}
			returns := map[string]string{}
			for _, kind := range []struct {
				action bool
				ops    []operation
			}{{true, schema.Actions}, {false, schema.Functions}} {
				for _, op := range kind.ops {
					binding := ""
					params := op.Params
					if op.IsBound {
						if len(params) == 0 || params[0].Type == "" {
							return fmt.Errorf("missing binding type: %s.%s", schema.Namespace, op.Name)
						}
						binding = params[0].Type
						params = params[1:]
					}
					key := fmt.Sprintf("%s|%t|%s", op.Name, op.IsBound, binding)
					if kind.action {
						if actions[key] {
							return fmt.Errorf("duplicate action binding type (or unbound name) %s.%s", schema.Namespace, op.Name)
						}
						actions[key] = true
						continue
					}
					if rt, ok := returns[key]; ok && rt != op.ReturnType.Type {
						return fmt.Errorf("function overload return types differ: %s.%s", schema.Namespace, op.Name)
					}
					returns[key] = op.ReturnType.Type
					names := []string{}
					for _, p := range params {
						names = append(names, p.Name)
					}
					sort.Strings(names)
					signature := key + "|" + strings.Join(names, ",")
					if funcs[signature] {
						return fmt.Errorf("duplicate function overload parameter names: %s.%s", schema.Namespace, op.Name)
					}
					funcs[signature] = true
				}
			}
		}
		return nil
	})
	return suite
}
