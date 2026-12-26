package v4_0

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/nlstn/odata-compliance-suite/framework"
)

// AsynchronousRequests creates the 11.4.10 Asynchronous Requests test suite
func AsynchronousRequests() *framework.TestSuite {
	suite := framework.NewTestSuite(
		"11.4.10 Asynchronous Requests",
		"Tests asynchronous request processing with Prefer: respond-async header.",
		"https://docs.oasis-open.org/odata/odata/v4.0/errata03/os/complete/part1-protocol/odata-v4.0-errata03-os-part1-protocol-complete.html#_Asynchronous_Requests",
	)

	check := func(ctx *framework.TestContext, resp *framework.HTTPResponse, synchronousStatus int) error {
		switch resp.StatusCode {
		case synchronousStatus:
			return nil // The client preference is optional.
		case http.StatusAccepted:
			if resp.Headers.Get("Location") == "" {
				return fmt.Errorf("202 async response requires a status-monitor Location")
			}
			found := false
			for _, applied := range strings.Split(resp.Headers.Get("Preference-Applied"), ",") {
				if strings.EqualFold(strings.TrimSpace(applied), "respond-async") {
					found = true
				}
			}
			if !found {
				return fmt.Errorf("202 async response requires Preference-Applied: respond-async")
			}
			if retryAfter := strings.TrimSpace(resp.Headers.Get("Retry-After")); retryAfter != "" {
				if _, err := strconv.ParseUint(retryAfter, 10, 64); err != nil {
					return fmt.Errorf("OData 4.0 Retry-After must be a nonnegative delay in seconds: %q", retryAfter)
				}
			}
			return nil
		default:
			return fmt.Errorf("expected %d or 202, got %d", synchronousStatus, resp.StatusCode)
		}
	}
	suite.AddTest("test_async_header_accepted",
		"GET may be synchronous or 202 with required async headers and valid optional Retry-After", func(ctx *framework.TestContext) error {
			resp, err := ctx.GET("/Products", framework.Header{Key: "Prefer", Value: "respond-async"}, framework.Header{Key: "OData-MaxVersion", Value: "4.0"})
			if err != nil {
				return err
			}
			if err := check(ctx, resp, 200); err != nil {
				return err
			}
			if resp.StatusCode == 200 {
				return ctx.AssertJSONField(resp, "value")
			}
			return nil
		})
	suite.AddTest("test_async_post",
		"POST may be synchronous or 202 with required async headers", func(ctx *framework.TestContext) error {
			payload, err := buildProductPayload(ctx, "Async Header Fixture", 99.99)
			if err != nil {
				return err
			}
			resp, err := ctx.POST("/Products", payload, framework.Header{Key: "Prefer", Value: "respond-async"}, framework.Header{Key: "OData-MaxVersion", Value: "4.0"})
			if err != nil {
				return err
			}
			return check(ctx, resp, 201)
		})
	return suite
}
