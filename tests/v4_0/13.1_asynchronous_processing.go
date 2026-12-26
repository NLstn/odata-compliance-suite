package v4_0

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/nlstn/odata-compliance-suite/framework"
)

// AsynchronousProcessing creates the 13.1 Asynchronous Request Processing test suite
func AsynchronousProcessing() *framework.TestSuite {
	suite := framework.NewTestSuite(
		"13.1 Asynchronous Processing",
		"Tests asynchronous request processing features including the Prefer: respond-async header, status monitor URLs, and proper async response patterns.",
		"https://docs.oasis-open.org/odata/odata/v4.0/errata03/os/complete/part1-protocol/odata-v4.0-errata03-os-part1-protocol-complete.html#_Asynchronous_Requests",
	)

	// Test 6: Service handles multiple concurrent async requests
	suite.AddTest(
		"test_multiple_async_requests",
		"Service handles multiple async requests",
		func(ctx *framework.TestContext) error {
			resp1, err := ctx.GET("/Products", framework.Header{Key: "Prefer", Value: "respond-async"})
			if err != nil {
				return err
			}

			resp2, err := ctx.GET("/Categories", framework.Header{Key: "Prefer", Value: "respond-async"})
			if err != nil {
				return err
			}

			// Both should succeed (200 or 202)
			if (resp1.StatusCode == 200 || resp1.StatusCode == 202) &&
				(resp2.StatusCode == 200 || resp2.StatusCode == 202) {
				return nil
			}

			return framework.NewError("Service should handle multiple async requests")
		},
	)

	// Test 7: Status-monitor lifecycle — poll Location URL after 202 (OData §13.1)
	// If the server returns 202, the Location URL is a status monitor that must:
	//   • return 200 with the completed response body (done), OR
	//   • return 202 with a new Location header (still processing), OR
	//   • return 301/302 redirecting to the result resource.
	suite.AddTest(
		"test_async_status_monitor_lifecycle",
		"Status monitor URL after 202 returns 200 (done), 202 (pending), or 301/302 (redirect) (§13.1)",
		func(ctx *framework.TestContext) error {
			resp, err := ctx.GET("/Products", framework.Header{Key: "Prefer", Value: "respond-async"})
			if err != nil {
				return err
			}
			if resp.StatusCode != 202 {
				return ctx.Skip("server does not support asynchronous processing (responded synchronously)")
			}

			location := resp.Headers.Get("Location")
			if location == "" {
				return framework.NewError("202 response missing required Location header (§13.1)")
			}

			// Extract relative path from the Location header.
			path := location
			if strings.HasPrefix(location, "http://") || strings.HasPrefix(location, "https://") {
				parts := strings.SplitN(location, "/", 4)
				if len(parts) >= 4 {
					path = "/" + parts[3]
				}
			}

			// Poll the status monitor URL once (no retry loop — we don't want to spin).
			monitorResp, err := ctx.GET(path)
			if err != nil {
				return fmt.Errorf("failed to GET status monitor URL %q: %w", path, err)
			}

			switch monitorResp.StatusCode {
			case 200:
				// Completed: response body MUST be a valid JSON collection or entity.
				var result map[string]interface{}
				if err := json.Unmarshal(monitorResp.Body, &result); err != nil {
					return fmt.Errorf("status monitor 200 response is not valid JSON: %w", err)
				}
				return nil
			case 202:
				// Still processing: per §13.1, response MUST include a new Location (or same).
				newLoc := monitorResp.Headers.Get("Location")
				if newLoc == "" {
					return framework.NewError("status monitor 202 (still processing) missing Location header (§13.1)")
				}
				return nil
			case 301, 302:
				// Redirect to completed result: Location must be present.
				redirectLoc := monitorResp.Headers.Get("Location")
				if redirectLoc == "" {
					return fmt.Errorf("status monitor %d redirect missing Location header", monitorResp.StatusCode)
				}
				return nil
			default:
				return fmt.Errorf("status monitor URL returned unexpected status %d (expected 200/202/301/302)", monitorResp.StatusCode)
			}
		},
	)

	// Test 8: DELETE on status monitor URL cancels the async request (OData §13.1.2)
	suite.AddTest(
		"test_async_cancel_via_delete",
		"DELETE on status monitor URL cancels the async request (§13.1.2)",
		func(ctx *framework.TestContext) error {
			resp, err := ctx.GET("/Products", framework.Header{Key: "Prefer", Value: "respond-async"})
			if err != nil {
				return err
			}
			if resp.StatusCode != 202 {
				return ctx.Skip("server does not support asynchronous processing (responded synchronously)")
			}

			location := resp.Headers.Get("Location")
			if location == "" {
				return framework.NewError("202 response missing required Location header (§13.1)")
			}

			path := location
			if strings.HasPrefix(location, "http://") || strings.HasPrefix(location, "https://") {
				parts := strings.SplitN(location, "/", 4)
				if len(parts) >= 4 {
					path = "/" + parts[3]
				}
			}

			// Per §13.1.2: DELETE on the status monitor URL cancels the request.
			// The server MUST return 204 No Content (or 501 if not supported).
			cancelResp, err := ctx.DELETE(path)
			if err != nil {
				return fmt.Errorf("failed to DELETE status monitor URL: %w", err)
			}
			if cancelResp.StatusCode == 501 {
				return ctx.Skip("async cancellation via DELETE not supported (501)")
			}
			if cancelResp.StatusCode != 204 {
				return fmt.Errorf("DELETE on status monitor expected 204, got %d", cancelResp.StatusCode)
			}
			return nil
		},
	)

	return suite
}
