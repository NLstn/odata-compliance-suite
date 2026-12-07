package v4_01

import "github.com/nlstn/odata-compliance-suite/framework"

// HeaderIsolation validates both the 4.01 Isolation spelling and the legacy
// OData-Isolation spelling that remains necessary for 4.0 clients.
func HeaderIsolation() *framework.TestSuite {
	suite := framework.NewTestSuite(
		"8.2.6 Header Isolation",
		"Tests snapshot-isolation header compatibility for OData 4.01 and 4.0 clients.",
		"https://docs.oasis-open.org/odata/odata/v4.01/os/part1-protocol/odata-v4.01-os-part1-protocol.html#sec_HeaderIsolationODataIsolation",
	)

	suite.AddTest("test_isolation_snapshot_401",
		"Reject unsupported snapshot isolation or preserve a consistent continuation",
		func(ctx *framework.TestContext) error {
			return framework.CheckSnapshotIsolation(ctx, "Isolation", "4.01")
		})
	suite.AddTest("test_odata_isolation_snapshot_40_compatibility",
		"The OData 4.0 spelling rejects unsupported isolation or preserves the snapshot",
		func(ctx *framework.TestContext) error {
			return framework.CheckSnapshotIsolation(ctx, "OData-Isolation", "4.0")
		})

	return suite
}
