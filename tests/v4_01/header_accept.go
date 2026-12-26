package v4_01

import "github.com/nlstn/odata-compliance-suite/framework"

func HeaderAccept() *framework.TestSuite {
	suite := framework.NewTestSuite("8.2.1 Header Accept", "Accept-Charset precedence and response charset rules.", "https://docs.oasis-open.org/odata/odata/v4.01/os/part1-protocol/odata-v4.01-os-part1-protocol.html#sec_HeaderAccept")
	framework.RegisterAcceptCharsetTests(suite, "4.01")
	return suite
}
