package v4_0

import (
	"fmt"
	"strings"

	"github.com/nlstn/odata-compliance-suite/framework"
)

// PropertyValue creates the 11.2.11 Property $value test suite
func PropertyValue() *framework.TestSuite {
	suite := framework.NewTestSuite(
		"11.2.11 Property $value",
		"Tests accessing raw property values using the $value path segment.",
		"https://docs.oasis-open.org/odata/odata/v4.0/errata03/os/complete/part2-url-conventions/odata-v4.0-errata03-os-part2-url-conventions-complete.html#_Toc453752350",
	)

	// Test 4: $value on non-existent property returns 404
	suite.AddTest(
		"test_value_nonexistent_property",
		"$value on non-existent property returns 404",
		func(ctx *framework.TestContext) error {
			productPath, err := firstEntityPath(ctx, "Products")
			if err != nil {
				return err
			}
			resp, err := ctx.GET(productPath + "/NonExistent/$value")
			if err != nil {
				return err
			}

			if resp.StatusCode != 404 {
				return fmt.Errorf("expected status 404, got %d", resp.StatusCode)
			}

			return nil
		},
	)

	// Test 6: $value on collection property returns error
	suite.AddTest(
		"test_value_collection_error",
		"$value on collection returns error",
		func(ctx *framework.TestContext) error {
			resp, err := ctx.GET("/Products/$value")
			if err != nil {
				return err
			}

			// Should return 400 or 404
			if resp.StatusCode != 400 && resp.StatusCode != 404 {
				return fmt.Errorf("expected status 400 or 404, got %d", resp.StatusCode)
			}

			return nil
		},
	)

	// Test 7: $value returns raw value without quotes
	suite.AddTest(
		"test_value_raw_format",
		"$value returns raw value without JSON wrapper",
		func(ctx *framework.TestContext) error {
			productPath, err := firstEntityPath(ctx, "Products")
			if err != nil {
				return err
			}
			resp, err := ctx.GET(productPath + "/Status/$value")
			if err != nil {
				return err
			}

			if resp.StatusCode != 200 {
				return fmt.Errorf("expected status 200, got %d", resp.StatusCode)
			}

			// Should return raw value like "1" not JSON like {"value": 1}
			bodyStr := string(resp.Body)
			if strings.Contains(bodyStr, `"value"`) {
				return fmt.Errorf("response appears to be JSON-wrapped")
			}

			return nil
		},
	)

	// Test 9: $value on complex type property
	suite.AddTest(
		"test_value_complex_type",
		"$value on complex type must return 400",
		func(ctx *framework.TestContext) error {
			productPath, err := firstEntityPath(ctx, "Products")
			if err != nil {
				return err
			}
			// OData Protocol §11.2.11: $value is only defined for primitive properties.
			// Appending /$value to a complex-type structured property is a client error
			// and the server MUST return 400 Bad Request.
			resp, err := ctx.GET(productPath + "/Dimensions/$value")
			if err != nil {
				return err
			}

			if resp.StatusCode != 400 {
				return fmt.Errorf("expected status 400 for $value on complex type, got %d", resp.StatusCode)
			}

			return nil
		},
	)

	return suite
}
