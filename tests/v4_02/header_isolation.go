package v4_02

import (
	"net/http"

	"github.com/nlstn/odata-compliance-suite/framework"
)

// HeaderIsolation checks snapshot handling against the negotiated 4.02 service.
func HeaderIsolation() *framework.TestSuite {
	suite := framework.NewTestSuite(
		"8.2.6 Header Isolation (OData 4.02)",
		"Tests unsupported snapshot rejection or a consistent continuation for OData 4.02.",
		protocolSpec+"#sec_HeaderIsolationODataIsolation",
	)
	suite.AddTest("test_isolation_snapshot_402",
		"Reject unsupported snapshot isolation before writes or preserve the snapshot",
		func(ctx *framework.TestContext) error {
			resp, err := ctx.GET("/Products?$top=1", max402)
			if err != nil {
				return err
			}
			if err := assertResponse(ctx, resp, http.StatusOK, "4.02"); err != nil {
				return err
			}
			return framework.CheckSnapshotIsolation(ctx, "Isolation", "4.02")
		})
	return suite
}
