package v4_02

import "github.com/nlstn/odata-compliance-suite/framework"

func HeaderAccept() *framework.TestSuite {
	suite := framework.NewTestSuite("8.2.1 Header Accept", "Accept-Charset precedence and response charset rules.", "https://docs.oasis-open.org/odata/odata/v4.02/cs01/part1-protocol/odata-v4.02-cs01-part1-protocol.html#HeaderAccept")
	framework.RegisterAcceptCharsetTests(suite, "4.02")
	return suite
}
