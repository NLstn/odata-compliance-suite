package framework

import (
	"fmt"
	"net/url"
	"reflect"
)

// RequestingDataTests exercises representative reference-fixture reads and
// query evaluation ordering under the selected Protocol edition.
func RequestingDataTests(version, spec, group string) *TestSuite {
	suite := NewTestSuite("11.2 Requesting Data "+group+" ("+version+")", "Check individual entity values and the order of collection operations.", spec)
	headers := []Header{{Key: "OData-MaxVersion", Value: version}, {Key: "Accept", Value: "application/json;odata.metadata=minimal"}}
	read := func(ctx *TestContext, path string) (map[string]interface{}, error) {
		resp, err := ctx.GET(path, headers...)
		if err != nil {
			return nil, err
		}
		if err := ctx.AssertStatusCode(resp, 200); err != nil {
			return nil, err
		}
		if err := ctx.AssertHeader(resp, "OData-Version", version); err != nil {
			return nil, err
		}
		var body map[string]interface{}
		if err := ctx.GetJSON(resp, &body); err != nil {
			return nil, err
		}
		return body, nil
	}
	laptop := func(ctx *TestContext) (map[string]interface{}, error) {
		body, err := read(ctx, "/Products?$filter=Name%20eq%20'Laptop'")
		if err != nil {
			return nil, err
		}
		rows, ok := body["value"].([]interface{})
		if !ok || len(rows) != 1 {
			return nil, fmt.Errorf("expected exactly one Laptop fixture")
		}
		item, ok := rows[0].(map[string]interface{})
		if !ok || item["Name"] != "Laptop" || item["ID"] == nil || item["Price"] != 999.99 {
			return nil, fmt.Errorf("unexpected Laptop fixture: %v", item)
		}
		return item, nil
	}
	add := func(testGroup, name, desc string, caps []RequiredCapability, fn func(*TestContext) error) {
		if group == testGroup {
			suite.AddTestWithCapabilities(name, desc, caps, fn)
		}
	}
	readCaps := []RequiredCapability{Require(CapRead, "Products"), Require(CapIndexByKey, "Products")}
	add("entity", "individual_entity", "Read an existing individual entity by its known fixture key", readCaps, func(ctx *TestContext) error {
		collection, err := read(ctx, "/Products")
		if err != nil {
			return err
		}
		rows, ok := collection["value"].([]interface{})
		if !ok || len(rows) == 0 {
			return fmt.Errorf("expected seeded products")
		}
		p, ok := rows[0].(map[string]interface{})
		if !ok || p["ID"] == nil || p["Name"] == nil || p["Price"] == nil {
			return fmt.Errorf("fixture lacks key or structural values: %v", p)
		}
		b, err := read(ctx, fmt.Sprintf("/Products(%v)", p["ID"]))
		if err != nil {
			return err
		}
		for _, k := range []string{"ID", "Name", "Price"} {
			if v, ok := b[k]; !ok || !reflect.DeepEqual(v, p[k]) {
				return fmt.Errorf("entity %s mismatch: got %v, want %v", k, v, p[k])
			}
		}
		return nil
	})
	add("entity", "missing_entity", "A well-formed key that identifies no entity returns 404", []RequiredCapability{Require(CapRead, "Products"), Require(CapIndexByKey, "Products")}, func(ctx *TestContext) error {
		resp, err := ctx.GET("/Products(00000000-0000-0000-0000-000000000000)", headers...)
		if err != nil {
			return err
		}
		if err := ctx.AssertHeader(resp, "OData-Version", version); err != nil {
			return err
		}
		return ctx.AssertODataError(resp, 404, "")
	})
	add("query", "entity_select_expand", "Selected entity properties and expanded navigation data match the target entity", append(append([]RequiredCapability{}, readCaps...), Require(CapSelect, "Products"), Require(CapExpand, "Products"), Require(CapFilter, "Products")), func(ctx *TestContext) error {
		p, err := laptop(ctx)
		if err != nil {
			return err
		}
		b, err := read(ctx, fmt.Sprintf("/Products(%v)?$select=Name,Price&$expand=Category($select=Name)", p["ID"]))
		if err != nil {
			return err
		}
		if b["Name"] != p["Name"] || b["Price"] != p["Price"] {
			return fmt.Errorf("selected property values changed: %v", b)
		}
		category, ok := b["Category"].(map[string]interface{})
		if !ok || category["Name"] != "Electronics" {
			return fmt.Errorf("expected Laptop's expanded Electronics category, got %v", b["Category"])
		}
		return nil
	})
	add("query", "query_evaluation_order", "Search and filter precede count, sorting, skip, top, expand, and select", []RequiredCapability{Require(CapRead, "Products"), Require(CapSearch, "Products"), Require(CapFilter, "Products"), Require(CapCount, "Products"), Require(CapSort, "Products"), Require(CapSkip, "Products"), Require(CapTop, "Products"), Require(CapExpand, "Products"), Require(CapSelect, "Products")}, func(ctx *TestContext) error {
		q := url.Values{
			"$search":  {"Laptop OR Mouse"},
			"$filter":  {"Price ge 100"},
			"$count":   {"true"},
			"$orderby": {"Price desc"},
			"$skip":    {"1"},
			"$top":     {"1"},
			"$expand":  {"Category($select=Name)"},
			"$select":  {"Name,Price"},
		}
		queries := []url.Values{q}
		if version != "4.0" {
			queries = append(queries, url.Values{
				"SeArCh": q["$search"], "$FiLtEr": q["$filter"], "CoUnT": q["$count"],
				"$OrDeRbY": q["$orderby"], "SkIp": q["$skip"], "$ToP": q["$top"],
				"ExPaNd": q["$expand"], "$SeLeCt": q["$select"],
			})
		}
		for _, query := range queries {
			p, err := read(ctx, "/Products?"+query.Encode())
			if err != nil {
				return err
			}
			count := p["@odata.count"]
			if count == nil && version != "4.0" {
				count = p["@count"]
			}
			// Three specific seeded items survive the search and filter:
			// Premium Laptop Pro (1999.99), Laptop (999.99), Gaming Mouse Ultra (149.99).
			// Skipping the first then taking one yields Laptop, but count stays three.
			if count != float64(3) {
				return fmt.Errorf("count before pagination: got %v, want 3", count)
			}
			rows, ok := p["value"].([]interface{})
			if !ok || len(rows) != 1 {
				return fmt.Errorf("expected exactly one item after skip/top, got %v", p["value"])
			}
			item, ok := rows[0].(map[string]interface{})
			if !ok || item["Name"] != "Laptop" || item["Price"] != 999.99 {
				return fmt.Errorf("query evaluation order produced wrong item: %v", item)
			}
			cat, ok := item["Category"].(map[string]interface{})
			if !ok || cat["Name"] != "Electronics" {
				return fmt.Errorf("missing correct expanded category: %v", item["Category"])
			}
		}
		return nil
	})
	if version != "4.0" {
		add("query", "apply_compute_order", "$apply produces the aggregate before $compute and subsequent filtering", []RequiredCapability{Require(CapRead, "Products"), Require(CapCompute, "Products"), Require(CapFilter, "Products"), Require(CapCount, "Products"), Require(CapSelect, "Products")}, func(ctx *TestContext) error {
			for _, tc := range []struct {
				filter    string
				wantCount float64
			}{
				{"Twice gt 1500", 1},
				{"Twice gt 2500", 0},
			} {
				q := url.Values{
					"$apply":   {"filter(Name eq 'Laptop')/aggregate(Price with sum as Total)"},
					"$compute": {"Total mul 2 as Twice"},
					"$filter":  {tc.filter},
					"$count":   {"true"},
					"$select":  {"Twice"},
				}
				body, err := read(ctx, "/Products?"+q.Encode())
				if err != nil {
					return fmt.Errorf("%s: %w", tc.filter, err)
				}
				count := body["@odata.count"]
				if count == nil {
					count = body["@count"]
				}
				if count != tc.wantCount {
					return fmt.Errorf("%s: expected count %v, got %v", tc.filter, tc.wantCount, count)
				}
				rows, ok := body["value"].([]interface{})
				if !ok || len(rows) != int(tc.wantCount) {
					return fmt.Errorf("%s: expected %v aggregate rows, got %v", tc.filter, tc.wantCount, body["value"])
				}
				if tc.wantCount == 1 {
					row, ok := rows[0].(map[string]interface{})
					if !ok || row["Twice"] != 1999.98 {
						return fmt.Errorf("expected computed aggregate Twice=1999.98, got %v", row)
					}
				}
			}
			return nil
		})
	}
	return suite
}
