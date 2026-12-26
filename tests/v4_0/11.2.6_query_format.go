package v4_0

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"strings"

	"github.com/nlstn/odata-compliance-suite/framework"
)

// QueryFormat creates the 11.2.6 Query Option $format test suite
func QueryFormat() *framework.TestSuite {
	suite := framework.NewTestSuite(
		"11.2.6 System Query Option $format",
		"Tests $format query option for specifying response format according to OData v4 specification.",
		"https://docs.oasis-open.org/odata/odata/v4.0/errata03/os/complete/part1-protocol/odata-v4.0-errata03-os-part1-protocol-complete.html#_Toc453752293",
	)

	// Test 1: $format=json returns JSON
	suite.AddTest(
		"test_format_json",
		"$format=json returns JSON response",
		func(ctx *framework.TestContext) error {
			resp, err := ctx.GET("/Products?$format=json")
			if err != nil {
				return err
			}
			if resp.StatusCode != 200 {
				return fmt.Errorf("expected status 200, got %d", resp.StatusCode)
			}

			contentType := resp.Headers.Get("Content-Type")
			if !strings.Contains(strings.ToLower(contentType), "application/json") {
				return fmt.Errorf("expected Content-Type to contain 'application/json', got: %s", contentType)
			}

			var result map[string]interface{}
			if err := json.Unmarshal(resp.Body, &result); err != nil {
				return fmt.Errorf("failed to parse JSON: %w", err)
			}

			if _, ok := result["value"]; !ok {
				return fmt.Errorf("response missing 'value' array")
			}

			return nil
		},
	)

	// Test 2: $format=xml returns XML (for metadata)
	suite.AddTest(
		"test_format_xml",
		"$format=xml on metadata returns XML",
		func(ctx *framework.TestContext) error {
			resp, err := ctx.GET("/$metadata?$format=xml")
			if err != nil {
				return err
			}
			if resp.StatusCode != 200 {
				return fmt.Errorf("expected status 200, got %d", resp.StatusCode)
			}

			contentType := resp.Headers.Get("Content-Type")
			if !strings.Contains(strings.ToLower(contentType), "application/xml") {
				return fmt.Errorf("expected Content-Type to contain 'application/xml', got: %s", contentType)
			}

			return nil
		},
	)

	// Test 3: Invalid $format returns error or is ignored
	suite.AddTest(
		"test_format_invalid",
		"Invalid $format value returns error",
		func(ctx *framework.TestContext) error {
			resp, err := ctx.GET("/Products?$format=invalid")
			if err != nil {
				return err
			}

			if resp.StatusCode != 406 && resp.StatusCode != 400 {
				return fmt.Errorf("expected status 400 or 406 for invalid $format, got %d", resp.StatusCode)
			}

			contentType := resp.Headers.Get("Content-Type")
			if !strings.Contains(strings.ToLower(contentType), "application/json") {
				return fmt.Errorf("expected Content-Type to contain 'application/json', got: %s", contentType)
			}

			var result map[string]interface{}
			if err := json.Unmarshal(resp.Body, &result); err != nil {
				return fmt.Errorf("response is not valid JSON: %v", err)
			}

			errorObj, ok := result["error"].(map[string]interface{})
			if !ok {
				return fmt.Errorf("error response must have 'error' object property")
			}

			code, ok := errorObj["code"].(string)
			if !ok || code == "" {
				return fmt.Errorf("error object must have 'code' property as non-empty string")
			}

			message, ok := errorObj["message"].(string)
			if !ok || message == "" {
				return fmt.Errorf("error object must have 'message' property as non-empty string")
			}

			return nil
		},
	)

	// Test 4: $format=atom returns Atom/XML for collection.
	// The Atom format is optional for JSON-capable services (Protocol §§6.6, 7).
	// If Atom is unsupported, the response format request must be rejected with 406.
	// We therefore accept either a valid Atom feed or a clean rejection — but
	// NOT a 200 JSON response (that would mean the service ignored $format).
	suite.AddTest(
		"test_format_atom_collection",
		"$format=atom returns Atom/XML for entity collection, or rejects cleanly if unsupported",
		func(ctx *framework.TestContext) error {
			resp, err := ctx.GET("/Products?$format=atom")
			if err != nil {
				return err
			}

			if resp.StatusCode != 200 {
				return assertFormatUnsupported(resp)
			}

			contentType := resp.Headers.Get("Content-Type")
			if !strings.Contains(strings.ToLower(contentType), "application/atom+xml") {
				return fmt.Errorf("service returned 200 for $format=atom but Content-Type is %q; a service that does not support Atom must reject with 406 rather than return another format", contentType)
			}

			// Validate well-formed XML
			if err := xml.Unmarshal(resp.Body, new(interface{})); err != nil {
				return fmt.Errorf("response is not valid XML: %v", err)
			}

			// Validate Atom feed structure: must contain <feed element
			bodyStr := string(resp.Body)
			if !strings.Contains(bodyStr, "<feed") {
				return fmt.Errorf("Atom feed response must contain <feed> element")
			}

			return nil
		},
	)

	// Test 5: $format=atom returns Atom/XML for single entity
	suite.AddTest(
		"test_format_atom_entity",
		"$format=atom returns Atom/XML for single entity",
		func(ctx *framework.TestContext) error {
			path, err := firstEntityPath(ctx, "Products")
			if err != nil {
				return err
			}
			entityURL := path + "?$format=atom"
			resp, err := ctx.GET(entityURL)
			if err != nil {
				return err
			}
			if resp.StatusCode != 200 {
				return assertFormatUnsupported(resp)
			}

			contentType := resp.Headers.Get("Content-Type")
			if !strings.Contains(strings.ToLower(contentType), "application/atom+xml") {
				return fmt.Errorf("service returned 200 for $format=atom but Content-Type is %q; a service that does not support Atom must reject with 406 rather than return another format", contentType)
			}

			// Validate well-formed XML
			if err := xml.Unmarshal(resp.Body, new(interface{})); err != nil {
				return fmt.Errorf("response is not valid XML: %v", err)
			}

			// Validate Atom entry structure
			bodyStr := string(resp.Body)
			if !strings.Contains(bodyStr, "<entry") {
				return fmt.Errorf("Atom entry response must contain <entry> element")
			}

			return nil
		},
	)

	// Test 6: Accept: application/atom+xml returns Atom/XML, or 406 if unsupported.
	// Atom is optional (see Test 4); a JSON-only service must answer an
	// Accept: application/atom+xml request with 406 Not Acceptable rather than
	// silently returning JSON.
	suite.AddTest(
		"test_accept_atom_xml",
		"Accept: application/atom+xml returns Atom/XML, or 406 if Atom is unsupported",
		func(ctx *framework.TestContext) error {
			resp, err := ctx.GETWithHeaders("/Products", map[string]string{
				"Accept": "application/atom+xml",
			})
			if err != nil {
				return err
			}

			if resp.StatusCode != 200 {
				if resp.StatusCode == 406 {
					return nil
				}
				return fmt.Errorf("expected 200 (Atom) or 406 (Atom unsupported), got %d", resp.StatusCode)
			}

			contentType := resp.Headers.Get("Content-Type")
			if !strings.Contains(strings.ToLower(contentType), "application/atom+xml") {
				return fmt.Errorf("service returned 200 for Accept: application/atom+xml but Content-Type is %q; a service that does not support Atom must respond 406 rather than return another format", contentType)
			}

			// Validate well-formed XML
			if err := xml.Unmarshal(resp.Body, new(interface{})); err != nil {
				return fmt.Errorf("response is not valid XML: %v", err)
			}

			return nil
		},
	)

	// Protocol §7: an explicit $format takes precedence over Accept, even
	// when the two would otherwise select incompatible representations.
	suite.AddTest(
		"test_format_overrides_accept",
		"$format selects JSON despite an incompatible Accept header",
		func(ctx *framework.TestContext) error {
			resp, err := ctx.GET("/Products?$top=1&$format=json",
				framework.Header{Key: "OData-MaxVersion", Value: "4.0"},
				framework.Header{Key: "Accept", Value: "application/x-odata-compliance-unsupported"})
			if err != nil {
				return err
			}
			if err := ctx.AssertStatusCode(resp, 200); err != nil {
				return err
			}
			if err := ctx.AssertHeader(resp, "OData-Version", "4.0"); err != nil {
				return err
			}
			if err := assertResponseMediaType(resp, "application/json"); err != nil {
				return err
			}
			items, err := ctx.ParseEntityCollection(resp)
			if err != nil || len(items) != 1 || items[0]["ID"] == nil {
				return fmt.Errorf("expected one fixture entity in JSON: %v", err)
			}
			return nil
		},
	)
	suite.AddTest(
		"test_unsupported_format_overrides_accept",
		"An unsupported, syntactically valid $format requires 406 despite Accept JSON",
		func(ctx *framework.TestContext) error {
			resp, err := ctx.GET("/Products?$format=application/x-odata-compliance-unsupported",
				framework.Header{Key: "OData-MaxVersion", Value: "4.0"},
				framework.Header{Key: "Accept", Value: "application/json"})
			if err != nil {
				return err
			}
			return ctx.AssertStatusCode(resp, 406)
		},
	)

	return suite
}

// Protocol §7 requires 406 Not Acceptable for an unsupported response format.
// 415 concerns unsupported request payload formats, not response negotiation.
func assertFormatUnsupported(resp *framework.HTTPResponse) error {
	if resp.StatusCode == 406 {
		return nil
	}
	return fmt.Errorf("expected 200 (format supported) or 406 (format unsupported), got %d", resp.StatusCode)
}
