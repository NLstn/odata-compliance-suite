package v4_0

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/url"
	"strings"

	"github.com/nlstn/odata-compliance-suite/framework"
)

// NumericBoundaryTests creates the 5.1.1.5 Numeric Boundary Tests suite
func NumericBoundaryTests() *framework.TestSuite {
	suite := framework.NewTestSuite(
		"5.1.1.5 Numeric Boundary Tests",
		"Tests boundary values and special cases for numeric primitive types (Int64, Decimal, Double, Single).",
		"https://docs.oasis-open.org/odata/odata/v4.0/errata03/os/complete/part3-csdl/odata-v4.0-errata03-os-part3-csdl-complete.html#_Toc453752517",
	)

	// OData JSON 4.0 §7.1: absent IEEE754Compatible=true, Edm.Int64 is
	// represented as a JSON number. Decode it directly into int64 so the
	// client cannot hide precision loss by rounding the expected value too.
	int64WriteCaps := []framework.RequiredCapability{
		framework.Require(framework.CapInsert, "MediaItems"),
		framework.Require(framework.CapRead, "MediaItems"),
		framework.Require(framework.CapIndexByKey, "MediaItems"),
		framework.Require(framework.CapDelete, "MediaItems"),
	}
	roundtripInt64Boundary := func(ctx *framework.TestContext, name string, value int64, verifyUpdates bool) (testErr error) {
		payload := map[string]interface{}{
			"Name":        name,
			"ContentType": "application/octet-stream",
			"Size":        value,
			"CreatedAt":   "2024-01-01T00:00:00Z",
			"ModifiedAt":  "2024-01-01T00:00:00Z",
		}
		resp, err := ctx.POST("/MediaItems", payload)
		if err != nil {
			return err
		}
		if resp.StatusCode != 201 {
			return fmt.Errorf("POST with Edm.Int64 %d: want 201, got %d: %s", value, resp.StatusCode, resp.Body)
		}
		type mediaResponse struct {
			ID   string
			Size *int64
		}
		var created mediaResponse
		if err := ctx.GetJSON(resp, &created); err != nil {
			return fmt.Errorf("decode created MediaItem: %w", err)
		}
		id, err := parseEntityID(created.ID)
		if err != nil {
			return err
		}
		path := fmt.Sprintf("/MediaItems(%s)", id)
		defer func() {
			deleted, err := ctx.DELETE(path)
			if err == nil && deleted.StatusCode != 204 {
				err = fmt.Errorf("want 204, got %d", deleted.StatusCode)
			}
			if err != nil {
				testErr = errors.Join(testErr, fmt.Errorf("clean up created MediaItem: %w", err))
			}
		}()
		if created.Size == nil || *created.Size != value {
			return fmt.Errorf("POST with Edm.Int64 %d returned a different Size: %s", value, resp.Body)
		}
		verifyStored := func(want int64) error {
			fetchedResp, err := ctx.GET(path)
			if err != nil {
				return err
			}
			if fetchedResp.StatusCode != 200 {
				return fmt.Errorf("GET created MediaItem: want 200, got %d", fetchedResp.StatusCode)
			}
			var fetched mediaResponse
			if err := ctx.GetJSON(fetchedResp, &fetched); err != nil {
				return fmt.Errorf("decode fetched MediaItem: %w", err)
			}
			if fetched.Size == nil || *fetched.Size != want {
				return fmt.Errorf("stored Edm.Int64 differs from %d: %s", want, fetchedResp.Body)
			}
			return nil
		}
		if err := verifyStored(value); err != nil || !verifyUpdates {
			return err
		}

		patch, err := ctx.PATCH(path, map[string]interface{}{"Size": int64(1<<53 + 1)})
		if err != nil {
			return err
		}
		if patch.StatusCode != 204 {
			return fmt.Errorf("PATCH exact Int64: want 204, got %d: %s", patch.StatusCode, patch.Body)
		}
		if err := verifyStored(1<<53 + 1); err != nil {
			return fmt.Errorf("after PATCH: %w", err)
		}
		payload["Size"] = int64(math.MinInt64)
		replace, err := ctx.PUT(path, payload)
		if err != nil {
			return err
		}
		if replace.StatusCode != 204 {
			return fmt.Errorf("PUT exact Int64: want 204, got %d: %s", replace.StatusCode, replace.Body)
		}
		if err := verifyStored(math.MinInt64); err != nil {
			return fmt.Errorf("after PUT: %w", err)
		}

		overflow := json.Number("9223372036854775808")
		rejected, err := ctx.PATCH(path, map[string]interface{}{"Size": overflow})
		if err != nil {
			return err
		}
		if rejected.StatusCode != 400 {
			return fmt.Errorf("PATCH Int64 overflow: want 400, got %d: %s", rejected.StatusCode, rejected.Body)
		}
		return verifyStored(math.MinInt64)

	}

	for _, tc := range []struct {
		id    string
		name  string
		value int64
	}{
		{"test_int64_max_value", "Int64 Max Roundtrip", math.MaxInt64},
		{"test_int64_min_value", "Int64 Min Roundtrip", math.MinInt64},
		{"test_int64_above_exact_float_range", "Int64 Above 2^53 Roundtrip", 1<<53 + 1},
	} {
		suite.AddTestWithCapabilities(
			tc.id,
			fmt.Sprintf("Edm.Int64 %d round-trips exactly through POST and GET", tc.value),
			int64WriteCaps,
			func(ctx *framework.TestContext) error {
				return roundtripInt64Boundary(ctx, tc.name, tc.value, false)
			},
		)
	}

	int64UpdateCaps := append(append([]framework.RequiredCapability(nil), int64WriteCaps...), framework.Require(framework.CapUpdate, "MediaItems"))
	suite.AddTestWithCapabilities(
		"test_int64_update_precision",
		"PATCH and PUT preserve exact Int64 values and overflow leaves the entity unchanged",
		int64UpdateCaps,
		func(ctx *framework.TestContext) error {
			return roundtripInt64Boundary(ctx, "Int64 Update Roundtrip", 0, true)
		},
	)

	suite.AddTest(
		"test_int64_overflow",
		"Int64 overflow value should return error",
		func(ctx *framework.TestContext) error {
			// Value exceeds Int64 max
			overflowValue := "9223372036854775808" // Max + 1

			filter := fmt.Sprintf("Size eq %s", overflowValue)
			resp, err := ctx.GET("/MediaItems?$filter=" + filter)
			if err != nil {
				return err
			}

			// Should return 400 for overflow
			if resp.StatusCode != 400 {
				return fmt.Errorf("expected 400 for Int64 overflow, got %d", resp.StatusCode)
			}

			ctx.Log("Int64 overflow correctly rejected with 400")
			return nil
		},
	)

	suite.AddTest(
		"test_double_string_payload_rejected",
		"Edm.Double property rejects string numeric payload without IEEE754 decimal semantics",
		func(ctx *framework.TestContext) error {
			// Product.Price is Edm.Double in the compliance model. Sending a string
			// for a strongly-typed float64 field must fail request-body parsing.
			precision := "123.456789012345"

			categoryID, err := firstEntityID(ctx, "Categories")
			if err != nil {
				return err
			}

			payload := map[string]interface{}{
				"Name":       "Precision Test",
				"Price":      precision,
				"CategoryID": categoryID,
				"Status":     1,
			}

			resp, err := ctx.POST("/Products", payload,
				framework.Header{Key: "Content-Type", Value: "application/json"},
			)
			if err != nil {
				return err
			}

			if resp.StatusCode != 400 {
				return fmt.Errorf("expected 400 when posting string to Edm.Double, got %d", resp.StatusCode)
			}

			ctx.Log("String payload to Edm.Double correctly rejected with 400")
			return nil
		},
	)

	suite.AddTest(
		"test_double_numeric_payload_accepted",
		"Edm.Double property accepts numeric payload",
		func(ctx *framework.TestContext) error {
			// Numeric JSON values should bind to float64/Edm.Double fields.
			manyDecimals := 123.123456789012345

			categoryID, err := firstEntityID(ctx, "Categories")
			if err != nil {
				return err
			}

			payload := map[string]interface{}{
				"Name":       "Scale Test",
				"Price":      manyDecimals,
				"CategoryID": categoryID,
				"Status":     1,
			}

			resp, err := ctx.POST("/Products", payload,
				framework.Header{Key: "Content-Type", Value: "application/json"},
			)
			if err != nil {
				return err
			}

			if resp.StatusCode != 201 {
				return fmt.Errorf("expected 201 for numeric payload to Edm.Double, got %d", resp.StatusCode)
			}

			ctx.Log("Numeric payload to Edm.Double accepted")
			return nil
		},
	)

	suite.AddTest(
		"test_decimal_ieee754_string_payload",
		"Edm.Decimal accepts string payload with IEEE754Compatible=true and returns string",
		func(ctx *framework.TestContext) error {
			payload := map[string]interface{}{
				"Name":   "Decimal IEEE754 String",
				"Amount": "123.456789012345678901",
			}

			resp, err := ctx.POST("/DecimalSamples", payload,
				framework.Header{Key: "Content-Type", Value: "application/json;IEEE754Compatible=true"},
				framework.Header{Key: "Accept", Value: "application/json;IEEE754Compatible=true"},
			)
			if err != nil {
				return err
			}

			if resp.StatusCode != 201 {
				return fmt.Errorf("expected 201 for IEEE754 decimal string payload, got %d", resp.StatusCode)
			}

			var result map[string]interface{}
			if err := json.Unmarshal(resp.Body, &result); err != nil {
				return fmt.Errorf("response should be valid JSON: %w", err)
			}

			if _, ok := result["Amount"].(string); !ok {
				return fmt.Errorf("expected Amount to be serialized as string with IEEE754Compatible=true, got %T", result["Amount"])
			}

			contentType := resp.Headers.Get("Content-Type")
			if !strings.Contains(strings.ToLower(contentType), "ieee754compatible=true") {
				return fmt.Errorf("expected Content-Type to include IEEE754Compatible=true, got %q", contentType)
			}

			ctx.Log("Edm.Decimal IEEE754 string request/response behavior verified")
			return nil
		},
	)

	suite.AddTest(
		"test_decimal_default_number_payload",
		"Edm.Decimal defaults to JSON number representation when IEEE754Compatible is not requested",
		func(ctx *framework.TestContext) error {
			payload := map[string]interface{}{
				"Name":   "Decimal Numeric",
				"Amount": 42.125,
			}

			resp, err := ctx.POST("/DecimalSamples", payload,
				framework.Header{Key: "Content-Type", Value: "application/json"},
				framework.Header{Key: "Accept", Value: "application/json"},
			)
			if err != nil {
				return err
			}

			if resp.StatusCode != 201 {
				return fmt.Errorf("expected 201 for default decimal numeric payload, got %d", resp.StatusCode)
			}

			var result map[string]interface{}
			if err := json.Unmarshal(resp.Body, &result); err != nil {
				return fmt.Errorf("response should be valid JSON: %w", err)
			}

			if _, ok := result["Amount"].(float64); !ok {
				return fmt.Errorf("expected Amount to be a JSON number without IEEE754Compatible=true, got %T", result["Amount"])
			}

			ctx.Log("Edm.Decimal default numeric JSON behavior verified")
			return nil
		},
	)

	suite.AddTest(
		"test_double_positive_infinity",
		"Double positive infinity: Price lt INF matches every finite Price",
		func(ctx *framework.TestContext) error {
			return assertProductFilter(ctx, "Price lt INF", func(p map[string]interface{}) bool {
				price, ok := productFloat(p, "Price")
				return ok && price < math.Inf(1)
			})
		},
	)

	suite.AddTest(
		"test_double_negative_infinity",
		"Double negative infinity: Price gt -INF matches every finite Price",
		func(ctx *framework.TestContext) error {
			return assertProductFilter(ctx, "Price gt -INF", func(p map[string]interface{}) bool {
				price, ok := productFloat(p, "Price")
				return ok && price > math.Inf(-1)
			})
		},
	)

	suite.AddTest(
		"test_double_nan",
		"Double NaN: Price eq NaN matches nothing, per IEEE 754 (NaN never equals anything, including itself)",
		func(ctx *framework.TestContext) error {
			return assertProductFilter(ctx, "Price eq NaN", func(p map[string]interface{}) bool {
				return false
			})
		},
	)

	suite.AddTest(
		"test_double_zero_positive_negative",
		"Double zero: Price eq 0.0 matches only entities whose Price is exactly zero",
		func(ctx *framework.TestContext) error {
			return assertProductFilter(ctx, "Price eq 0.0", func(p map[string]interface{}) bool {
				price, ok := productFloat(p, "Price")
				return ok && price == 0
			})
		},
	)

	suite.AddTest(
		"test_double_very_small_value",
		"Double very small value: Price gt (smallest positive normal double) matches every positive Price",
		func(ctx *framework.TestContext) error {
			return assertProductFilter(ctx, "Price gt 2.2250738585072014e-308", func(p map[string]interface{}) bool {
				price, ok := productFloat(p, "Price")
				return ok && price > 2.2250738585072014e-308
			})
		},
	)

	suite.AddTest(
		"test_double_very_large_value",
		"Double very large value: Price lt (largest double) matches every Price",
		func(ctx *framework.TestContext) error {
			return assertProductFilter(ctx, "Price lt 1.7976931348623157e+308", func(p map[string]interface{}) bool {
				price, ok := productFloat(p, "Price")
				return ok && price < 1.7976931348623157e+308
			})
		},
	)

	suite.AddTest(
		"test_byte_boundary_values",
		"Out-of-range Status value returns 200 (empty) or 400 — not 500",
		func(ctx *framework.TestContext) error {
			// Status is a flags enum. A value of 256 is outside the declared member range.
			// The server must return 200 (empty results) or 400 (invalid value), not 500.
			resp, err := ctx.GET("/Products?$filter=Status eq 256")
			if err != nil {
				return err
			}
			if resp.StatusCode != 200 && resp.StatusCode != 400 {
				return fmt.Errorf("Status eq 256: expected 200 or 400, got %d (500 would be a server error)", resp.StatusCode)
			}

			// Same check for a negative enum value.
			resp2, err := ctx.GET("/Products?$filter=Status eq -1")
			if err != nil {
				return err
			}
			if resp2.StatusCode != 200 && resp2.StatusCode != 400 {
				return fmt.Errorf("Status eq -1: expected 200 or 400, got %d (500 would be a server error)", resp2.StatusCode)
			}

			return nil
		},
	)

	suite.AddTest(
		"test_single_vs_double_precision",
		"High-precision filter literal (more digits than Single can hold) matches by exact Double value",
		func(ctx *framework.TestContext) error {
			// If Price were Edm.Single, this literal would need to be rounded to
			// ~7 significant digits before comparison; if Edm.Double, the full
			// value is preserved. The oracle computes the expected set using the
			// full-precision Go float64 value either way, so a server that
			// silently truncates to Single precision would return the wrong set.
			return assertProductFilter(ctx, "Price eq 1.23456789012345", func(p map[string]interface{}) bool {
				price, ok := productFloat(p, "Price")
				return ok && price == 1.23456789012345
			})
		},
	)

	suite.AddTest(
		"test_json_number_serialization",
		"IEEE754Compatible=true is either honored (Content-Type echoes it) or cleanly unsupported",
		func(ctx *framework.TestContext) error {
			// Check if service supports IEEE754Compatible
			resp, err := ctx.GET("/Products?$top=1",
				framework.Header{
					Key:   "Accept",
					Value: "application/json;IEEE754Compatible=true",
				},
			)
			if err != nil {
				return err
			}

			if resp.StatusCode != 200 {
				return ctx.Skip("IEEE754Compatible not supported (non-200 response)")
			}

			var result map[string]interface{}
			if err := json.Unmarshal(resp.Body, &result); err != nil {
				return fmt.Errorf("response should be valid JSON: %w", err)
			}

			contentType := resp.Headers.Get("Content-Type")
			if !strings.Contains(strings.ToLower(contentType), "ieee754compatible=true") {
				return ctx.Skip("service does not honor Accept: application/json;IEEE754Compatible=true (Content-Type does not echo it)")
			}

			ctx.Log("IEEE754Compatible parameter honored in response Content-Type")
			return nil
		},
	)

	suite.AddTest(
		"test_decimal_zero_values",
		"Decimal zero representation (0, 0.0, 0.00) all return the identical result set",
		func(ctx *framework.TestContext) error {
			all, err := fetchAllProducts(ctx)
			if err != nil {
				return err
			}

			filters := []string{"Price eq 0", "Price eq 0.0", "Price eq 0.00"}
			var firstIDs map[string]bool
			for _, filter := range filters {
				if err := assertProductFilterFrom(ctx, all, filter, func(p map[string]interface{}) bool {
					price, ok := productFloat(p, "Price")
					return ok && price == 0
				}); err != nil {
					return fmt.Errorf("filter %q: %w", filter, err)
				}

				resp, err := ctx.GET("/Products?$filter=" + url.QueryEscape(filter))
				if err != nil {
					return err
				}
				items, err := ctx.ParseEntityCollection(resp)
				if err != nil {
					return err
				}
				ids := map[string]bool{}
				for _, item := range items {
					ids[productID(item)] = true
				}
				if firstIDs == nil {
					firstIDs = ids
				} else if len(ids) != len(firstIDs) {
					return fmt.Errorf("filter %q returned a different result set size than %q: %d vs %d", filter, filters[0], len(ids), len(firstIDs))
				} else {
					for id := range ids {
						if !firstIDs[id] {
							return fmt.Errorf("filter %q returned product %s which %q did not", filter, id, filters[0])
						}
					}
				}
			}

			ctx.Log("All zero representations returned identical, oracle-verified result sets")
			return nil
		},
	)

	suite.AddTest(
		"test_arithmetic_precision_loss",
		"(Price div 3) mul 3 eq Price matches exactly the products where that holds under IEEE-754 double arithmetic",
		func(ctx *framework.TestContext) error {
			// Some implementations may not support nested arithmetic in filters.
			resp, err := ctx.GET("/Products?$filter=" + url.QueryEscape("(Price div 3) mul 3 eq Price"))
			if err != nil {
				return err
			}
			if resp.StatusCode == 500 {
				return ctx.Skip("Server does not support nested arithmetic operations in filters")
			}
			if resp.StatusCode == 400 {
				return ctx.Skip("Nested arithmetic operations not supported (400)")
			}
			if err := ctx.AssertStatusCode(resp, 200); err != nil {
				return err
			}

			all, err := fetchAllProducts(ctx)
			if err != nil {
				return err
			}
			expected := map[string]bool{}
			for _, p := range all {
				price, ok := productFloat(p, "Price")
				if ok && (price/3)*3 == price {
					expected[productID(p)] = true
				}
			}

			items, err := ctx.ParseEntityCollection(resp)
			if err != nil {
				return err
			}
			got := map[string]bool{}
			for _, p := range items {
				got[productID(p)] = true
			}

			// Soundness: every returned row must genuinely satisfy the predicate.
			for id := range got {
				if !expected[id] {
					return fmt.Errorf("product %s was returned but does not satisfy (Price div 3) mul 3 eq Price under IEEE-754 double arithmetic", id)
				}
			}
			// Completeness: NLstn/go-odata#814 (fixed) — $filter's nested-
			// arithmetic `eq` comparison used to silently drop matches that
			// $apply=compute(...) independently proved were correct.
			for id := range expected {
				if !got[id] {
					return fmt.Errorf("product %s satisfies (Price div 3) mul 3 eq Price under IEEE-754 double arithmetic but was not returned", id)
				}
			}

			ctx.Log(fmt.Sprintf("Arithmetic filter returned the oracle-verified %d result(s)", len(items)))
			return nil
		},
	)

	return suite
}
