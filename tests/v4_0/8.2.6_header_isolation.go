package v4_0

import "github.com/nlstn/odata-compliance-suite/framework"

// HeaderIsolation validates the OData 4.0 spelling and required fallback
// behavior of the snapshot-isolation request header.
func HeaderIsolation() *framework.TestSuite {
	suite := framework.NewTestSuite(
		"8.2.6 Header OData-Isolation",
		"Tests OData-Isolation:snapshot acceptance or the required 412 response when snapshot isolation is unsupported.",
		"https://docs.oasis-open.org/odata/odata/v4.0/errata03/os/complete/part1-protocol/odata-v4.0-errata03-os-part1-protocol-complete.html#sec_HeaderODataIsolation",
	)

	suite.AddTest("test_odata_isolation_snapshot",
		"Reject unsupported snapshot isolation or preserve a consistent continuation",
		func(ctx *framework.TestContext) error {
			return framework.CheckSnapshotIsolation(ctx, "OData-Isolation", "4.0")
		})

	return suite
}
