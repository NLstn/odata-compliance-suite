package v4_0

import (
	"github.com/nlstn/odata-compliance-suite/framework"
)

// ResponseStatusCodes creates the 8.1.5 Response Status Codes test suite
func ResponseStatusCodes() *framework.TestSuite {
	suite := framework.NewTestSuite(
		"8.1.5 Response Status Codes",
		"Validates media type rejection, write atomicity and media creation.",
		"https://docs.oasis-open.org/odata/odata/v4.0/errata03/os/complete/part1-protocol/odata-v4.0-errata03-os-part1-protocol-complete.html#_Toc453752241",
	)

	suite.AddTest(
		"test_status_406_not_acceptable",
		"406 Not Acceptable for unsupported entity response media type",
		func(ctx *framework.TestContext) error {
			productPath, err := firstEntityPath(ctx, "Products")
			if err != nil {
				return err
			}
			resp, err := ctx.GET(productPath, framework.Header{Key: "Accept", Value: "application/xml"})
			if err != nil {
				return err
			}
			return ctx.AssertODataError(resp, 406, "requested format")
		},
	)

	suite.AddTest(
		"test_status_415_unsupported_media_type",
		"415 Unsupported Media Type for unsupported request body content type",
		func(ctx *framework.TestContext) error {
			resp, err := ctx.POST("/Products", []byte("not-json"), framework.Header{Key: "Content-Type", Value: "text/plain"})
			if err != nil {
				return err
			}
			return ctx.AssertODataError(resp, 415, "Content-Type")
		},
	)

	framework.RegisterResponseFormatRejection(suite, "4.0")
	framework.RegisterMediaCreateResponse(suite, "4.0")
	framework.RegisterNullPropertyResponse(suite, "4.0")
	return suite
}
