package v4_0

import (
	"encoding/json"
	"fmt"

	"github.com/nlstn/odata-compliance-suite/framework"
)

// CreateEntity creates the 11.4.2 Create an Entity (POST) test suite
func CreateEntity() *framework.TestSuite {
	suite := framework.NewTestSuite(
		"11.4.2 Create an Entity (POST)",
		"Tests entity creation according to OData v4 specification.",
		"https://docs.oasis-open.org/odata/odata/v4.0/errata03/os/complete/part1-protocol/odata-v4.0-errata03-os-part1-protocol-complete.html#_Toc453752299",
	)

	// Track created IDs for cleanup
	var createdIDs []string

	// Test 1: POST should return 201 Created
	suite.AddTest(
		"test_post_returns_201",
		"POST entity returns 201 Created",
		func(ctx *framework.TestContext) error {
			payload, err := buildProductPayload(ctx, "ComplianceTestProduct1", 99.99)
			if err != nil {
				return err
			}

			resp, err := ctx.POST("/Products", payload)
			if err != nil {
				return err
			}

			if resp.StatusCode != 201 {
				return fmt.Errorf("expected status 201, got %d", resp.StatusCode)
			}

			var result map[string]interface{}
			if err := json.Unmarshal(resp.Body, &result); err != nil {
				return fmt.Errorf("failed to parse JSON: %w", err)
			}

			if id, ok := result["ID"]; ok {
				parsedID, err := parseEntityID(id)
				if err != nil {
					return err
				}
				createdIDs = append(createdIDs, parsedID)
			}

			return nil
		},
	)

	// Test 2: Location header should be present in 201 response
	suite.AddTest(
		"test_location_header",
		"Location header present in 201 response",
		func(ctx *framework.TestContext) error {
			payload, err := buildProductPayload(ctx, "ComplianceTestProduct2", 199.99)
			if err != nil {
				return err
			}

			resp, err := ctx.POST("/Products", payload)
			if err != nil {
				return err
			}

			if resp.StatusCode != 201 {
				return fmt.Errorf("expected status 201, got %d", resp.StatusCode)
			}

			location := resp.Headers.Get("Location")
			if location == "" {
				return fmt.Errorf("Location header missing")
			}

			var result map[string]interface{}
			if err := json.Unmarshal(resp.Body, &result); err == nil {
				if id, ok := result["ID"]; ok {
					parsedID, err := parseEntityID(id)
					if err != nil {
						return err
					}
					createdIDs = append(createdIDs, parsedID)
				}
			}

			return nil
		},
	)

	// Test 3: Created entity should be returned in response body
	suite.AddTest(
		"test_entity_in_response",
		"Created entity returned in response body",
		func(ctx *framework.TestContext) error {
			payload, err := buildProductPayload(ctx, "ComplianceTestProduct3", 299.99)
			if err != nil {
				return err
			}

			resp, err := ctx.POST("/Products", payload)
			if err != nil {
				return err
			}

			if resp.StatusCode != 201 {
				return fmt.Errorf("expected status 201, got %d", resp.StatusCode)
			}

			var result map[string]interface{}
			if err := json.Unmarshal(resp.Body, &result); err != nil {
				return fmt.Errorf("failed to parse JSON: %w", err)
			}

			if _, ok := result["ID"]; !ok {
				return fmt.Errorf("response missing 'ID' field")
			}

			name, ok := result["Name"].(string)
			if !ok || name != "ComplianceTestProduct3" {
				return fmt.Errorf("response missing or incorrect 'Name' field")
			}

			if id, ok := result["ID"]; ok {
				parsedID, err := parseEntityID(id)
				if err != nil {
					return err
				}
				createdIDs = append(createdIDs, parsedID)
			}

			return nil
		},
	)

	// Test 6: POST with a required field missing returns 400
	suite.AddTest(
		"test_post_missing_required_field",
		"POST with a missing required property returns 400",
		func(ctx *framework.TestContext) error {
			payload, err := buildProductPayload(ctx, "ComplianceTestMissingName", 10.00)
			if err != nil {
				return err
			}
			delete(payload, "Name")

			resp, err := ctx.POST("/Products", payload)
			if err != nil {
				return err
			}
			return ctx.AssertODataError(resp, 400, "")
		},
	)

	// Test 7: POST with a wrong-typed property returns 400
	suite.AddTest(
		"test_post_wrong_type_rejected",
		"POST with a wrong-typed property (Price as a string) returns 400",
		func(ctx *framework.TestContext) error {
			payload, err := buildProductPayload(ctx, "ComplianceTestWrongType", 10.00)
			if err != nil {
				return err
			}
			payload["Price"] = "not-a-number"

			resp, err := ctx.POST("/Products", payload)
			if err != nil {
				return err
			}
			return ctx.AssertODataError(resp, 400, "")
		},
	)

	// Test 8: a client-supplied value for the server-generated key is ignored
	suite.AddTest(
		"test_post_client_supplied_key_ignored",
		"POST with a client-supplied key value is ignored in favor of a server-generated key",
		func(ctx *framework.TestContext) error {
			const clientSuppliedID = "11111111-1111-1111-1111-111111111111"
			payload, err := buildProductPayload(ctx, "ComplianceTestClientKey", 10.00)
			if err != nil {
				return err
			}
			payload["ID"] = clientSuppliedID

			resp, err := ctx.POST("/Products", payload)
			if err != nil {
				return err
			}
			if err := ctx.AssertStatusCode(resp, 201); err != nil {
				return err
			}

			var created map[string]interface{}
			if err := ctx.GetJSON(resp, &created); err != nil {
				return fmt.Errorf("failed to parse created entity: %w", err)
			}
			createdID, err := parseEntityID(created["ID"])
			if err != nil {
				return err
			}
			if createdID == clientSuppliedID {
				return fmt.Errorf("server accepted the client-supplied key %q instead of generating its own", clientSuppliedID)
			}
			createdIDs = append(createdIDs, createdID)

			// The client-supplied ID must not exist as a distinct entity.
			verifyResp, err := ctx.GET(fmt.Sprintf("/Products(%s)", clientSuppliedID))
			if err != nil {
				return err
			}
			if verifyResp.StatusCode != 404 {
				return fmt.Errorf("expected the client-supplied key %q to not exist as an entity, got status %d", clientSuppliedID, verifyResp.StatusCode)
			}
			return nil
		},
	)

	return suite
}
