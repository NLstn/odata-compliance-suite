package v4_02

import "github.com/nlstn/odata-compliance-suite/framework"

func CreateResponse() *framework.TestSuite {
	suite := framework.NewTestSuite("9.1.2 Create response", "Tests 201 and 204 semantics.", "https://docs.oasis-open.org/odata/odata/v4.02/cs01/part1-protocol/odata-v4.02-cs01-part1-protocol.html#ResponseCode201Created")
	suite.AddTestWithCapabilities("test_prefer_return_minimal", "POST returns 204 when minimal is honored or 201 with the resource", []framework.RequiredCapability{framework.Require(framework.CapInsert, "Products")}, func(ctx *framework.TestContext) error {
		return framework.CheckMinimalCreateResponse(ctx, "4.02")
	})
	framework.RegisterResponseFormatRejection(suite, "4.02")
	framework.RegisterMediaCreateResponse(suite, "4.02")
	framework.RegisterNullPropertyResponse(suite, "4.02")
	return suite
}
