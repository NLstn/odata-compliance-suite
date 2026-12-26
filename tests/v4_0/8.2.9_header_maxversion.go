package v4_0

import (
	"fmt"
	"strings"

	"github.com/nlstn/odata-compliance-suite/framework"
)

// HeaderMaxVersion creates the 8.2.9 OData-MaxVersion Header test suite
func HeaderMaxVersion() *framework.TestSuite {
	suite := framework.NewTestSuite(
		"8.2.9 Header OData-MaxVersion",
		"Tests OData-MaxVersion header handling for version negotiation",
		"https://docs.oasis-open.org/odata/odata/v4.0/errata03/os/complete/part1-protocol/odata-v4.0-errata03-os-part1-protocol-complete.html#_Toc453752233",
	)

	registerHeaderMaxVersionTests(suite)
	return suite
}

func registerHeaderMaxVersionTests(suite *framework.TestSuite) {
	suite.AddTest(
		"OData-MaxVersion 4.0 returns OData-Version 4.0",
		"Request with OData-MaxVersion: 4.0 should return OData-Version: 4.0",
		func(ctx *framework.TestContext) error {
			productPath, err := firstEntityPath(ctx, "Products")
			if err != nil {
				return err
			}
			resp, err := ctx.GET(productPath, framework.Header{
				Key:   "OData-MaxVersion",
				Value: "4.0",
			})
			if err != nil {
				return err
			}

			if resp.StatusCode != 200 {
				return fmt.Errorf("expected status 200, got %d", resp.StatusCode)
			}

			odataVersion := resp.Headers.Get("OData-Version")
			if odataVersion == "" {
				return fmt.Errorf("no OData-Version header in response")
			}

			// Per OData v4 spec section 8.2.6: Services respond with the maximum supported version
			// that is less than or equal to the requested OData-MaxVersion
			if strings.TrimSpace(odataVersion) != "4.0" {
				return fmt.Errorf("expected OData-Version: 4.0, got %q (spec requires response version <= OData-MaxVersion)", odataVersion)
			}

			return nil
		},
	)

	// Protocol §5.1 requires decimal comparison. The pinned 4.0 ABNF
	// allows one or more digits on both sides of the decimal separator for
	// OData-MaxVersion (unlike the OData-Version data-service value).
	suite.AddTest(
		"Decimal OData-MaxVersion comparison",
		"4.00, 4.005 and 4.009 cap the response at 4.0",
		func(ctx *framework.TestContext) error {
			for _, max := range []string{"4.00", "4.005", "4.009"} {
				resp, err := ctx.GET("/", framework.Header{Key: "OData-MaxVersion", Value: max})
				if err != nil {
					return err
				}
				if err := ctx.AssertStatusCode(resp, 200); err != nil {
					return fmt.Errorf("OData-MaxVersion %s: %w", max, err)
				}
				if err := ctx.AssertHeader(resp, "OData-Version", "4.0"); err != nil {
					return fmt.Errorf("OData-MaxVersion %s: %w", max, err)
				}
			}
			return nil
		},
	)

	suite.AddTest(
		"Unsupported OData-MaxVersion is rejected",
		"Request with OData-MaxVersion below 4.0 should be rejected (406 or 400)",
		func(ctx *framework.TestContext) error {
			productPath, err := firstEntityPath(ctx, "Products")
			if err != nil {
				return err
			}
			resp, err := ctx.GET(productPath, framework.Header{
				Key:   "OData-MaxVersion",
				Value: "3.0",
			})
			if err != nil {
				return err
			}

			// The service must reject a version constraint it cannot satisfy, but
			// the spec (§8.2.6) does not mandate a specific status. Accept 406 or 400.
			if resp.StatusCode != 406 && resp.StatusCode != 400 {
				return fmt.Errorf("expected HTTP 406 or 400 for unsatisfiable OData-MaxVersion: 3.0, got %d", resp.StatusCode)
			}

			return nil
		},
	)

	suite.AddTest(
		"Invalid OData-MaxVersion format returns 406 or ignored",
		"Invalid OData-MaxVersion format should return error or be ignored",
		func(ctx *framework.TestContext) error {
			productPath, err := firstEntityPath(ctx, "Products")
			if err != nil {
				return err
			}
			resp, err := ctx.GET(productPath, framework.Header{
				Key:   "OData-MaxVersion",
				Value: "invalid",
			})
			if err != nil {
				return err
			}

			// Implementation may either reject invalid format (406) or ignore it (200)
			if resp.StatusCode == 406 || resp.StatusCode == 200 {
				return nil
			}

			return fmt.Errorf("expected HTTP 406 or 200, got %d", resp.StatusCode)
		},
	)

	suite.AddTest(
		"Service document respects OData-MaxVersion 4.0",
		"Service document request with OData-MaxVersion: 4.0 should return OData-Version: 4.0",
		func(ctx *framework.TestContext) error {
			resp, err := ctx.GET("/", framework.Header{
				Key:   "OData-MaxVersion",
				Value: "4.0",
			})
			if err != nil {
				return err
			}

			if resp.StatusCode != 200 {
				return fmt.Errorf("expected status 200, got %d", resp.StatusCode)
			}

			odataVersion := resp.Headers.Get("OData-Version")
			if strings.TrimSpace(odataVersion) != "4.0" {
				return fmt.Errorf("expected OData-Version: 4.0, got %q", odataVersion)
			}

			return nil
		},
	)

	suite.AddTest(
		"Metadata document respects OData-MaxVersion 4.0",
		"Metadata document request with OData-MaxVersion: 4.0 should return OData-Version: 4.0",
		func(ctx *framework.TestContext) error {
			resp, err := ctx.GET("/$metadata", framework.Header{
				Key:   "OData-MaxVersion",
				Value: "4.0",
			})
			if err != nil {
				return err
			}

			if resp.StatusCode != 200 {
				return fmt.Errorf("expected status 200, got %d", resp.StatusCode)
			}

			odataVersion := resp.Headers.Get("OData-Version")
			if strings.TrimSpace(odataVersion) != "4.0" {
				return fmt.Errorf("expected OData-Version: 4.0, got %q", odataVersion)
			}

			return nil
		},
	)
}
