package v4_01

import (
	"fmt"
	"strings"

	"github.com/nlstn/odata-compliance-suite/framework"
)

// HeaderODataVersion creates the 8.2.6 Header OData-Version test suite for OData 4.01 negotiation.
func HeaderODataVersion() *framework.TestSuite {
	suite := framework.NewTestSuite(
		"8.2.6 Header OData-Version",
		"Tests OData 4.01 version negotiation behavior for default responses and explicit 4.01 negotiation.",
		"https://docs.oasis-open.org/odata/odata/v4.01/os/part1-protocol/odata-v4.01-os-part1-protocol.html#sec_HeaderODataVersion",
	)

	suite.AddTest(
		"test_default_response_version_401",
		"Service document returns a supported OData-Version when no maximum is supplied",
		func(ctx *framework.TestContext) error {
			resp, err := ctx.GET("/")
			if err != nil {
				return err
			}

			if err := ctx.AssertStatusCode(resp, 200); err != nil {
				return err
			}

			version := strings.TrimSpace(resp.Headers.Get("OData-Version"))
			if version != "4.0" && version != "4.01" {
				return framework.NewError(fmt.Sprintf("expected OData-Version 4.0 or 4.01 by default, got %q", version))
			}

			return nil
		},
	)

	suite.AddTest(
		"test_explicit_maxversion_401_response",
		"Service document responds with OData-Version 4.01 when OData-MaxVersion is 4.01",
		func(ctx *framework.TestContext) error {
			resp, err := ctx.GET("/", framework.Header{Key: "OData-MaxVersion", Value: "4.01"})
			if err != nil {
				return err
			}

			if err := ctx.AssertStatusCode(resp, 200); err != nil {
				return err
			}

			version := strings.TrimSpace(resp.Headers.Get("OData-Version"))
			if version != "4.01" {
				return framework.NewError(fmt.Sprintf("expected OData-Version 4.01, got %q", version))
			}

			return nil
		},
	)

	// Test: Entity collection response must carry exactly one OData-Version header value.
	// A server that emits duplicate case-variant fields causes HTTP recipients to combine
	// them into "4.01,4.01", which is not a valid OData-Version value.
	// OData Protocol 4.01 §8.1.5 requires a single OData-Version response header.
	suite.AddTest(
		"test_no_duplicate_odata_version_entity",
		"Entity collection response contains exactly one OData-Version header value",
		func(ctx *framework.TestContext) error {
			resp, err := ctx.GET("/Products?$top=1", framework.Header{Key: "OData-MaxVersion", Value: "4.01"})
			if err != nil {
				return err
			}

			if err := ctx.AssertStatusCode(resp, 200); err != nil {
				return err
			}

			var values []string
			for key, vals := range resp.Headers {
				if strings.EqualFold(key, "OData-Version") {
					values = append(values, vals...)
				}
			}

			if len(values) == 0 {
				return framework.NewError("OData-Version header not found in entity collection response")
			}
			if len(values) != 1 {
				return framework.NewError(fmt.Sprintf("OData-Version header must appear exactly once (OData Protocol §8.1.5), got %d values: %v", len(values), values))
			}

			version := strings.TrimSpace(values[0])
			if version != "4.01" {
				return framework.NewError(fmt.Sprintf("OData-Version must be \"4.01\", got: %q", version))
			}

			return nil
		},
	)

	// Test: Error response must also carry exactly one OData-Version header value.
	// The original defect (go-odata#874) was triggered by layered response writers,
	// so error paths are especially prone to emitting duplicates.
	suite.AddTest(
		"test_no_duplicate_odata_version_error",
		"Error response contains exactly one OData-Version header value",
		func(ctx *framework.TestContext) error {
			resp, err := ctx.GET("/",
				framework.Header{Key: "OData-MaxVersion", Value: "3.0"},
			)
			if err != nil {
				return err
			}

			var values []string
			for key, vals := range resp.Headers {
				if strings.EqualFold(key, "OData-Version") {
					values = append(values, vals...)
				}
			}

			if len(values) == 0 {
				return framework.NewError("OData-Version header not found in error response")
			}
			if len(values) != 1 {
				return framework.NewError(fmt.Sprintf("OData-Version header must appear exactly once in error responses (OData Protocol §8.1.5), got %d values: %v", len(values), values))
			}

			version := strings.TrimSpace(values[0])
			if version != "4.0" && version != "4.01" {
				return framework.NewError(fmt.Sprintf("OData-Version must be \"4.0\" or \"4.01\" in error responses, got: %q", version))
			}

			return nil
		},
	)

	suite.AddTest(
		"test_bodyless_request_ignores_payload_version",
		"A malformed request version on a bodyless GET is rejected or returns a correctly versioned response",
		func(ctx *framework.TestContext) error {
			resp, err := ctx.GET("/Products?$top=1",
				framework.Header{Key: "OData-Version", Value: "4.1"},
				framework.Header{Key: "OData-MaxVersion", Value: "4.01"})
			if err != nil {
				return err
			}
			if resp.StatusCode >= 400 && resp.StatusCode < 500 {
				return nil // Rejecting a malformed HTTP header is permitted.
			}
			if err := ctx.AssertStatusCode(resp, 200); err != nil {
				return err
			}
			return ctx.AssertHeader(resp, "OData-Version", "4.01")
		},
	)

	// Preserve the 4.01 payload case formerly grouped into the 4.0 suite.
	suite.AddTest(
		"test_typed_request_payload_401",
		"A typed 4.01 payload persists the submitted structural data",
		func(ctx *framework.TestContext) error {
			namespace, err := productNamespace(ctx)
			if err != nil || namespace == "" {
				return fmt.Errorf("reference Product namespace missing: %v", err)
			}
			payload, err := productPayload401(ctx)
			if err != nil {
				return err
			}
			payload["Name"] = "Protocol 4.01 typed payload fixture"
			payload["@type"] = namespace + ".Product"
			max := framework.Header{Key: "OData-MaxVersion", Value: "4.01"}
			resp, err := ctx.POST("/Products", payload, max, framework.Header{Key: "OData-Version", Value: "4.01"})
			if err != nil {
				return err
			}
			if err := ctx.AssertStatusCode(resp, 201); err != nil {
				return err
			}
			if err := ctx.AssertHeader(resp, "OData-Version", "4.01"); err != nil {
				return err
			}
			var created map[string]interface{}
			if err := ctx.GetJSON(resp, &created); err != nil {
				return err
			}
			key, ok := created["ID"].(string)
			if !ok || key == "" {
				return fmt.Errorf("created fixture must return a GUID ID")
			}
			read, err := ctx.GET(fmt.Sprintf("/Products(%s)", key), max)
			if err != nil {
				return err
			}
			if err := ctx.AssertStatusCode(read, 200); err != nil {
				return err
			}
			var got map[string]interface{}
			if err := ctx.GetJSON(read, &got); err != nil {
				return err
			}
			if got["Name"] != payload["Name"] || got["Price"] != payload["Price"] || got["CategoryID"] != payload["CategoryID"] {
				return fmt.Errorf("4.01 payload data was not persisted correctly: %v", got)
			}
			return nil
		},
	)

	return suite
}
