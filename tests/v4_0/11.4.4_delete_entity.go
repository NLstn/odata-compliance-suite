package v4_0

import (
	"fmt"

	"github.com/nlstn/odata-compliance-suite/framework"
)

// DeleteEntity creates the 11.4.4 Delete an Entity test suite
func DeleteEntity() *framework.TestSuite {
	suite := framework.NewTestSuite(
		"11.4.4 Delete an Entity",
		"Tests DELETE operations for removing entities according to OData v4 specification.",
		"https://docs.oasis-open.org/odata/odata/v4.0/errata03/os/complete/part1-protocol/odata-v4.0-errata03-os-part1-protocol-complete.html#_Toc453752302",
	)

	suite.AddTest("test_delete_success", "DELETE returns 204 with empty body and actually removes the entity", func(ctx *framework.TestContext) error {
		id, err := createTestProduct(ctx, "Delete Status Product", 22.5)
		if err != nil {
			return err
		}
		path := fmt.Sprintf("/Products(%s)", id)
		resp, err := ctx.DELETE(path)
		if err != nil {
			return err
		}
		if err := ctx.AssertStatusCode(resp, 204); err != nil {
			return err
		}
		if len(resp.Body) != 0 || resp.Headers.Get("ETag") != "" {
			return fmt.Errorf("204 delete must have an empty body and no ETag")
		}
		read, err := ctx.GET(path)
		if err != nil {
			return err
		}
		if err := ctx.AssertStatusCode(read, 404); err != nil {
			return err
		}
		second, err := ctx.DELETE(path)
		if err != nil {
			return err
		}
		return ctx.AssertStatusCode(second, 404)
	})

	// Test 2: DELETE to non-existent entity returns 404
	suite.AddTest(
		"test_delete_nonexistent",
		"DELETE to non-existent entity returns 404",
		func(ctx *framework.TestContext) error {
			resp, err := ctx.DELETE("/Products(00000000-0000-0000-0000-000000000000)")
			if err != nil {
				return err
			}

			if resp.StatusCode != 404 {
				return fmt.Errorf("expected status 404, got %d", resp.StatusCode)
			}

			return nil
		},
	)

	return suite
}
