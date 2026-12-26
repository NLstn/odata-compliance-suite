package v4_0

import (
	"encoding/json"
	"fmt"

	"github.com/nlstn/odata-compliance-suite/framework"
)

// HeaderPrefer creates the 8.2.8 Prefer Header test suite
func HeaderPrefer() *framework.TestSuite {
	suite := framework.NewTestSuite(
		"8.2.8 Prefer Header",
		"Tests Prefer header handling for client preferences like return=minimal and return=representation.",
		"https://docs.oasis-open.org/odata/odata/v4.0/errata03/os/complete/part1-protocol/odata-v4.0-errata03-os-part1-protocol-complete.html#_Header_Prefer",
	)

	suite.AddTestWithCapabilities("test_prefer_return_minimal",
		"POST returns 204 with no body if minimal is honored, or 201 with the actual resource",
		[]framework.RequiredCapability{framework.Require(framework.CapInsert, "Products")}, func(ctx *framework.TestContext) error {
			return framework.CheckMinimalCreateResponse(ctx, "4.0")
		})

	suite.AddTest(
		"test_prefer_return_representation",
		"Prefer: return=representation — response body must contain entity; Preference-Applied must include return=representation when honored",
		func(ctx *framework.TestContext) error {
			resp, err := ctx.POST("/Products", map[string]interface{}{
				"Name":   "Prefer Test 2",
				"Price":  99.99,
				"Status": 1, // ProductStatusInStock
			}, framework.Header{
				Key:   "Prefer",
				Value: "return=representation",
			})
			if err != nil {
				return err
			}
			if resp.StatusCode != 201 {
				return fmt.Errorf("expected 201 Created, got %d", resp.StatusCode)
			}

			if len(resp.Body) == 0 {
				return framework.NewError("expected entity representation in response body")
			}
			if err := ctx.AssertJSONField(resp, "Name"); err != nil {
				return fmt.Errorf("response body should contain created entity: %v", err)
			}

			// If Preference-Applied is present it must acknowledge the honored preference.
			prefApplied := resp.Headers.Get("Preference-Applied")
			if prefApplied != "" && prefApplied != "return=representation" {
				return fmt.Errorf("Preference-Applied=%q; expected 'return=representation' when preference was honored", prefApplied)
			}
			return nil
		},
	)

	// Test 3: Prefer: odata.maxpagesize=N — server SHOULD limit page size per §8.2.8.3.
	// If honored: response has ≤N items AND @odata.nextLink (since seed has 7 products > 2).
	// If not honored: server returns all items in one page — skip gracefully.
	suite.AddTest(
		"test_prefer_maxpagesize",
		"A partial page must have a next link and honor the acknowledged page size",
		func(ctx *framework.TestContext) error {
			all, err := fetchAllProducts(ctx)
			if err != nil {
				return err
			}
			if len(all) <= 2 {
				return fmt.Errorf("reference fixture must contain more than two products")
			}
			resp, err := ctx.GET("/Products", framework.Header{
				Key:   "Prefer",
				Value: "odata.maxpagesize=2",
			})
			if err != nil {
				return err
			}
			if err := ctx.AssertStatusCode(resp, 200); err != nil {
				return err
			}
			var body map[string]interface{}
			if err := json.Unmarshal(resp.Body, &body); err != nil {
				return fmt.Errorf("maxpagesize response is not valid JSON: %w", err)
			}
			items, ok := body["value"].([]interface{})
			if !ok {
				return fmt.Errorf("maxpagesize response missing 'value' array")
			}
			_, hasNextLink := body["@odata.nextLink"]

			applied := resp.Headers.Get("Preference-Applied")
			if len(items) < len(all) && !hasNextLink {
				return fmt.Errorf("partial collection has no continuation link")
			}
			if applied == "odata.maxpagesize=2" && len(items) > 2 {
				return fmt.Errorf("server acknowledged a page size of two but returned %d items", len(items))
			}
			// The server may apply a different maximum, or ignore this preference.
			// A continuation is required when the collection is truncated.

			return nil
		},
	)

	return suite
}
