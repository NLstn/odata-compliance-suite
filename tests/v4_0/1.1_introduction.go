package v4_0

import (
	"github.com/nlstn/odata-compliance-suite/framework"
)

// Introduction creates the 1.1 Introduction test suite
func Introduction() *framework.TestSuite {
	suite := framework.NewTestSuite(
		"1.1 Introduction",
		"Smoke test for the default service document JSON response; detailed discovery assertions live in the service and metadata document suites.",
		"https://docs.oasis-open.org/odata/odata/v4.0/errata03/os/complete/part1-protocol/odata-v4.0-errata03-os-part1-protocol-complete.html#_Toc453752279",
	)

	// Test 2: Service document must be valid JSON
	suite.AddTest(
		"test_service_document_json",
		"Service document returns valid JSON",
		func(ctx *framework.TestContext) error {
			resp, err := ctx.GET("/")
			if err != nil {
				return err
			}
			if err := ctx.AssertStatusCode(resp, 200); err != nil {
				return err
			}
			if !ctx.IsValidJSON(resp) {
				return framework.NewError("Service document is not valid JSON")
			}
			return nil
		},
	)

	return suite
}
