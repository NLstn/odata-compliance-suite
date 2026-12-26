package v4_0

import (
	"fmt"
	"mime"

	"github.com/nlstn/odata-compliance-suite/framework"
)

// ResponseHeaders creates the 8.1.3 Response Headers test suite
func ResponseHeaders() *framework.TestSuite {
	suite := framework.NewTestSuite(
		"8.1.3 Response Headers",
		"Tests that OData services return proper response headers including Content-Type, OData-Version, and other required headers.",
		"https://docs.oasis-open.org/odata/odata/v4.0/errata03/os/complete/part1-protocol/odata-v4.0-errata03-os-part1-protocol-complete.html#_Toc453752235",
	)

	suite.AddTest(
		"test_projected_collection_response_headers",
		"A 4.0 projected collection has the required headers and a valid representation",
		func(ctx *framework.TestContext) error {
			resp, err := ctx.GET("/Products?$top=1&$select=ID",
				framework.Header{Key: "OData-MaxVersion", Value: "4.0"})
			if err != nil {
				return err
			}
			if err := ctx.AssertStatusCode(resp, 200); err != nil {
				return err
			}
			if err := ctx.AssertHeader(resp, "OData-Version", "4.0"); err != nil {
				return err
			}
			media, _, err := mime.ParseMediaType(resp.Headers.Get("Content-Type"))
			if err != nil || media != "application/json" {
				return fmt.Errorf("invalid projected collection Content-Type: %q", resp.Headers.Get("Content-Type"))
			}
			items, err := ctx.ParseEntityCollection(resp)
			if err != nil || len(items) != 1 || items[0]["ID"] == nil {
				return fmt.Errorf("expected one projected fixture entity: %v", err)
			}
			return nil
		},
	)

	return suite
}
