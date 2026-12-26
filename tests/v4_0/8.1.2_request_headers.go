package v4_0

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/nlstn/odata-compliance-suite/framework"
)

// RequestHeaders creates the 8.1.2 Request Headers test suite
func RequestHeaders() *framework.TestSuite {
	suite := framework.NewTestSuite(
		"8.1.2 Request Headers",
		"Tests proper handling of OData request headers including Accept, Content-Type, OData-MaxVersion, and other standard HTTP request headers.",
		"https://docs.oasis-open.org/odata/odata/v4.0/errata03/os/complete/part1-protocol/odata-v4.0-errata03-os-part1-protocol-complete.html#_Toc453752226",
	)

	suite.AddTest(
		"test_accept_json",
		"Service respects Accept: application/json",
		func(ctx *framework.TestContext) error {
			resp, err := ctx.GET("/Products", framework.Header{
				Key:   "Accept",
				Value: "application/json",
			})
			if err != nil {
				return err
			}

			if err := ctx.AssertStatusCode(resp, 200); err != nil {
				return err
			}

			// Response should be valid JSON
			var result map[string]interface{}
			if err := json.Unmarshal(resp.Body, &result); err != nil {
				return framework.NewError("Response is not valid JSON")
			}

			return nil
		},
	)

	suite.AddTest(
		"test_odata_version_request",
		"OData-Version: 4.0 in request — server must include OData-Version in response",
		func(ctx *framework.TestContext) error {
			resp, err := ctx.GET("/Products", framework.Header{
				Key:   "OData-Version",
				Value: "4.0",
			})
			if err != nil {
				return err
			}
			if err := ctx.AssertStatusCode(resp, 200); err != nil {
				return err
			}
			// The server responds with its own OData version (which may be higher than
			// the version the client sent). Only verify the header is present.
			version := strings.TrimSpace(resp.Headers.Get("OData-Version"))
			if version != "4.0" && version != "4.01" && version != "4.02" {
				return fmt.Errorf("missing or unrecognized OData-Version response header")
			}
			return nil
		},
	)

	return suite
}
