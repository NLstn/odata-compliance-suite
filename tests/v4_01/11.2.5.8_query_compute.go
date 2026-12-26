package v4_01

import (
	"fmt"
	"math"
	"net/http"
	"strings"

	"github.com/nlstn/odata-compliance-suite/framework"
)

// QueryCompute creates the 11.2.5.8 System Query Option $compute test suite
func QueryCompute() *framework.TestSuite {
	suite := framework.NewTestSuite(
		"11.2.5.8 System Query Option $compute",
		"Validates $compute query option for adding computed properties to query results according to OData v4.01 specification.",
		"https://docs.oasis-open.org/odata/odata/v4.01/os/part1-protocol/odata-v4.01-os-part1-protocol.html#sec_SystemQueryOptioncompute",
	)

	suite.AddTest("test_compute_alias_filter_order_select", "Computed aliases in filter/orderby/select", func(ctx *framework.TestContext) error {
		r, e := ctx.GET("/Products?$compute=Price mul 2 as Twice&$filter=Twice ge 31 and Twice lt 100&$orderby=Twice desc&$select=Name,Twice", framework.Header{Key: "OData-MaxVersion", Value: "4.01"})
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
		if len(rows) != 2 {
			return fmt.Errorf("got %d rows, want 2", len(rows))
		}
		for i, want := range []struct {
			name  string
			price float64
		}{{"Wireless Mouse", 59.98}, {"Coffee Mug", 31}} {
			if rows[i]["Name"] != want.name || rows[i]["Twice"] != want.price {
				return fmt.Errorf("unexpected row %v", rows[i])
			}
			if _, ok := rows[i]["Price"]; ok {
				return fmt.Errorf("unselected Price returned")
			}
		}
		return nil
	})
	// Test 1: Simple $compute with arithmetic — verify PriceWithTax == Price * 1.1.
	suite.AddTest(
		"test_compute_arithmetic",
		"Simple $compute with arithmetic returns correct computed values (OData v4.01)",
		func(ctx *framework.TestContext) error {
			resp, err := ctx.GET("/Products?$compute=Price mul 1.1 as PriceWithTax")
			if err != nil {
				return err
			}
			if err := requireStatusOK(resp); err != nil {
				return err
			}
			entities, err := decodeCollection(resp)
			if err != nil {
				return err
			}
			if err := ensureComputedProperties(entities, "PriceWithTax"); err != nil {
				return err
			}
			for i, e := range entities {
				price, err := entityFloat(e, "Price")
				if err != nil {
					return fmt.Errorf("entity %d Price: %w", i, err)
				}
				taxed, err := entityFloat(e, "PriceWithTax")
				if err != nil {
					return fmt.Errorf("entity %d PriceWithTax: %w", i, err)
				}
				expected := price * 1.1
				if math.Abs(taxed-expected) > 0.01 {
					return framework.NewError(fmt.Sprintf(
						"entity %d: PriceWithTax=%.4f but expected Price*1.1=%.4f (Price=%.4f)",
						i, taxed, expected, price))
				}
			}
			return nil
		},
	)

	// Test 2: $compute with string function — verify UpperName == toupper(Name).
	suite.AddTest(
		"test_compute_string_function",
		"$compute with string function returns correct computed string values",
		func(ctx *framework.TestContext) error {
			resp, err := ctx.GET("/Products?$compute=toupper(Name) as UpperName")
			if err != nil {
				return err
			}
			if err := requireStatusOK(resp); err != nil {
				return err
			}
			entities, err := decodeCollection(resp)
			if err != nil {
				return err
			}
			if err := ensureComputedProperties(entities, "UpperName"); err != nil {
				return err
			}
			for i, e := range entities {
				name, _ := e["Name"].(string)
				upperName, _ := e["UpperName"].(string)
				if name == "" {
					continue
				}
				// Go's strings.ToUpper matches OData toupper semantics for ASCII names.
				expectedUpper := strings.ToUpper(name)
				if upperName != expectedUpper {
					return framework.NewError(fmt.Sprintf(
						"entity %d: UpperName=%q but expected toupper(Name)=%q (Name=%q)",
						i, upperName, expectedUpper, name))
				}
			}
			return nil
		},
	)

	// Test 3: $compute with $select
	suite.AddTest(
		"test_compute_with_select",
		"$compute combined with $select",
		func(ctx *framework.TestContext) error {
			// Include Price in $select so we can cross-check DoublePrice == Price * 2.
			resp, err := ctx.GET("/Products?$compute=Price mul 2 as DoublePrice&$select=Name,Price,DoublePrice")
			if err != nil {
				return err
			}

			if err := requireStatusOK(resp); err != nil {
				return err
			}

			entities, err := decodeCollection(resp)
			if err != nil {
				return err
			}

			if err := ensureComputedProperties(entities, "DoublePrice"); err != nil {
				return err
			}

			// Verify the computed value is correct: DoublePrice must equal Price * 2.
			// Seed data: Laptop (999.99) → DoublePrice = 1999.98.
			for i, entity := range entities {
				priceRaw, ok := entity["Price"]
				if !ok {
					return framework.NewError(fmt.Sprintf("entity %d missing Price field", i))
				}
				price, ok := priceRaw.(float64)
				if !ok {
					return framework.NewError(fmt.Sprintf("entity %d has non-numeric Price %T", i, priceRaw))
				}

				doublePriceRaw, ok := entity["DoublePrice"]
				if !ok {
					return framework.NewError(fmt.Sprintf("entity %d missing DoublePrice computed field", i))
				}
				doublePrice, ok := doublePriceRaw.(float64)
				if !ok {
					return framework.NewError(fmt.Sprintf("entity %d has non-numeric DoublePrice %T", i, doublePriceRaw))
				}

				expected := price * 2
				if math.Abs(doublePrice-expected) > 0.01 {
					return framework.NewError(fmt.Sprintf("entity %d: DoublePrice=%.4f but expected Price*2=%.4f (Price=%.4f)", i, doublePrice, expected, price))
				}
			}

			return nil
		},
	)

	// Test 4: $compute with $filter — every entity must have PriceWithTax > 100.
	suite.AddTest(
		"test_compute_with_filter",
		"$compute combined with $filter returns only entities satisfying the filter on the computed property",
		func(ctx *framework.TestContext) error {
			resp, err := ctx.GET("/Products?$compute=Price mul 1.1 as PriceWithTax&$filter=PriceWithTax gt 100")
			if err != nil {
				return err
			}
			if err := requireStatusOK(resp); err != nil {
				return err
			}
			entities, err := decodeCollection(resp)
			if err != nil {
				return err
			}
			if err := ensureComputedProperties(entities, "PriceWithTax"); err != nil {
				return err
			}
			for i, e := range entities {
				taxed, err := entityFloat(e, "PriceWithTax")
				if err != nil {
					return fmt.Errorf("entity %d PriceWithTax: %w", i, err)
				}
				if taxed <= 100 {
					return framework.NewError(fmt.Sprintf(
						"entity %d: PriceWithTax=%.4f but filter was PriceWithTax gt 100", i, taxed))
				}
			}
			return nil
		},
	)

	// Test 5: $compute with $orderby — entities must be sorted ascending by HalfPrice.
	suite.AddTest(
		"test_compute_with_orderby",
		"$compute combined with $orderby returns entities sorted by the computed property",
		func(ctx *framework.TestContext) error {
			resp, err := ctx.GET("/Products?$compute=Price div 2 as HalfPrice&$orderby=HalfPrice")
			if err != nil {
				return err
			}
			if err := requireStatusOK(resp); err != nil {
				return err
			}
			entities, err := decodeCollection(resp)
			if err != nil {
				return err
			}
			if err := ensureComputedProperties(entities, "HalfPrice"); err != nil {
				return err
			}
			return assertComputedSortOrder(entities, "HalfPrice", true)
		},
	)

	// Test 6: Multiple computed properties
	suite.AddTest(
		"test_multiple_computed",
		"Multiple computed properties",
		func(ctx *framework.TestContext) error {
			resp, err := ctx.GET("/Products?$compute=Price mul 1.1 as WithTax,Price mul 0.9 as Discounted")
			if err != nil {
				return err
			}

			if err := requireStatusOK(resp); err != nil {
				return err
			}

			entities, err := decodeCollection(resp)
			if err != nil {
				return err
			}

			return ensureComputedProperties(entities, "WithTax", "Discounted")
		},
	)

	// Test 7: $compute with date functions
	suite.AddTest(
		"test_compute_date_functions",
		"$compute with date functions",
		func(ctx *framework.TestContext) error {
			resp, err := ctx.GET("/Products?$compute=year(CreatedAt) as CreatedYear")
			if err != nil {
				return err
			}

			if err := requireStatusOK(resp); err != nil {
				return err
			}

			entities, err := decodeCollection(resp)
			if err != nil {
				return err
			}

			return ensureComputedProperties(entities, "CreatedYear")
		},
	)

	// Test 8: Invalid $compute syntax
	suite.AddTest(
		"test_invalid_compute_syntax",
		"Invalid $compute syntax returns error",
		func(ctx *framework.TestContext) error {
			resp, err := ctx.GET("/Products?$compute=InvalidSyntax")
			if err != nil {
				return err
			}

			if resp.StatusCode == 200 {
				return framework.NewError("Invalid syntax accepted")
			}

			return ctx.AssertODataError(resp, http.StatusBadRequest, "invalid compute expression format")
		},
	)

	// Test 9: $compute with nested properties
	suite.AddTest(
		"test_compute_nested_properties",
		"$compute with nested properties",
		func(ctx *framework.TestContext) error {
			baseline, err := ctx.GET("/Products?$select=ID,ShippingAddress")
			if err != nil {
				return err
			}
			if err = requireStatusOK(baseline); err != nil {
				return err
			}
			original, err := decodeCollection(baseline)
			if err != nil {
				return err
			}
			expected := make(map[string]interface{}, len(original))
			for _, row := range original {
				id, ok := row["ID"].(string)
				if !ok {
					return fmt.Errorf("missing product ID")
				}
				expected[id] = nil
				if address, ok := row["ShippingAddress"].(map[string]interface{}); ok {
					expected[id] = address["City"]
				}
			}

			resp, err := ctx.GET("/Products?$compute=ShippingAddress/City as ShippingCity")
			if err != nil {
				return err
			}

			if err := requireStatusOK(resp); err != nil {
				return err
			}

			entities, err := decodeCollection(resp)
			if err != nil {
				return err
			}

			for _, entity := range entities {
				id, ok := entity["ID"].(string)
				if !ok {
					return fmt.Errorf("missing computed row ID")
				}
				want, ok := expected[id]
				if !ok {
					return fmt.Errorf("unexpected product ID %s", id)
				}
				got, ok := entity["ShippingCity"]
				if !ok || got != want {
					return fmt.Errorf("ShippingCity %v (present %v), expected %v", got, ok, want)
				}
			}

			return ensureComputedProperties(entities, "ShippingCity")
		},
	)

	// Test 10: $compute in $expand
	suite.AddTest(
		"test_compute_in_expand",
		"$compute within $expand (advanced)",
		func(ctx *framework.TestContext) error {
			resp, err := ctx.GET("/Products?$expand=Category($compute=ID mul 2 as DoubleID)")
			if err != nil {
				return err
			}

			if err := requireStatusOK(resp); err != nil {
				return err
			}

			entities, err := decodeCollection(resp)
			if err != nil {
				return err
			}

			for i, entity := range entities {
				categoryRaw, ok := entity["Category"]
				if !ok {
					return framework.NewError(fmt.Sprintf("entity %d missing expanded Category", i))
				}

				category, ok := categoryRaw.(map[string]interface{})
				if !ok {
					return framework.NewError(fmt.Sprintf("entity %d has invalid Category payload", i))
				}

				if _, ok := category["DoubleID"]; !ok {
					return framework.NewError(fmt.Sprintf("entity %d expanded Category missing computed property \"DoubleID\"", i))
				}
			}

			return nil
		},
	)

	suite.AddTest(
		"test_compute_version_negotiation_4_01_vs_4_0",
		"$compute is accepted with OData-MaxVersion 4.01 and 4.0",
		func(ctx *framework.TestContext) error {
			query := "/Products?$compute=Price mul 1.1 as PriceWithTax&$select=ID,PriceWithTax&$top=1"

			v401Headers := []framework.Header{{Key: "OData-MaxVersion", Value: "4.01"}}
			v401Resp, err := ctx.GET(query, v401Headers...)
			if err != nil {
				return err
			}
			if err := ctx.AssertStatusCode(v401Resp, http.StatusOK); err != nil {
				return framework.NewError(fmt.Sprintf("4.01 negotiated $compute request should succeed: %v", err))
			}

			v40Headers := []framework.Header{{Key: "OData-MaxVersion", Value: "4.0"}}
			v40Resp, err := ctx.GET(query, v40Headers...)
			if err != nil {
				return err
			}
			if err := ctx.AssertStatusCode(v40Resp, http.StatusOK); err != nil {
				return framework.NewError(fmt.Sprintf("supported 4.01 URL syntax must work regardless of OData-MaxVersion: %v", err))
			}

			return nil
		},
	)

	return suite
}
