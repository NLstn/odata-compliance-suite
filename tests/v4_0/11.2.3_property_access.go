package v4_0

import (
	"fmt"

	"github.com/nlstn/odata-compliance-suite/framework"
)

// PropertyAccess creates the 11.2.3 Addressing Individual Properties test suite
func PropertyAccess() *framework.TestSuite {
	suite := framework.NewTestSuite(
		"11.2.3 Addressing Individual Properties",
		"Tests addressing and accessing individual properties according to OData v4 specification.",
		"https://docs.oasis-open.org/odata/odata/v4.0/errata03/os/complete/part2-url-conventions/odata-v4.0-errata03-os-part2-url-conventions-complete.html#_Toc453752349",
	)

	// Access a property of a missing entity: Access property of non-existent entity should return 404
	suite.AddTest(
		"test_property_of_nonexistent_entity",
		"Access property of non-existent entity returns 404",
		func(ctx *framework.TestContext) error {
			resp, err := ctx.GET("/Products(00000000-0000-0000-0000-000000000000)/Name")
			if err != nil {
				return err
			}
			if resp.StatusCode != 404 {
				return fmt.Errorf("expected status 404 for property of non-existent entity, got %d", resp.StatusCode)
			}

			return nil
		},
	)

	return suite
}
