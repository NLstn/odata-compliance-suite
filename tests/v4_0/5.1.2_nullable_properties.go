package v4_0

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/nlstn/odata-compliance-suite/framework"
)

// NullableProperties creates the 5.1.2 Nullable Properties test suite
func NullableProperties() *framework.TestSuite {
	suite := framework.NewTestSuite(
		"5.1.2 Nullable Properties",
		"Tests handling of nullable properties including null values in filters and responses.",
		"https://docs.oasis-open.org/odata/odata/v4.0/errata03/os/complete/part3-csdl/odata-v4.0-errata03-os-part3-csdl-complete.html#_Attribute_Nullable",
	)

	// Test 1: Create entity with null value in nullable property
	suite.AddTest(
		"test_create_with_null",
		"Create entity with null value in nullable property",
		func(ctx *framework.TestContext) error {
			// LongText is a nullable property on ProductDescription
			productID, err := firstEntityID(ctx, "Products")
			if err != nil {
				return err
			}
			resp, err := ctx.POST("/ProductDescriptions", map[string]interface{}{
				"ProductID":   productID,
				"LanguageKey": "T1",
				"Description": "Test description with null",
				"LongText":    nil,
			})
			if err != nil {
				return err
			}

			if resp.StatusCode == 201 {
				return nil
			}
			return fmt.Errorf("expected status 201, got %d", resp.StatusCode)
		},
	)

	// Test 2: Filter for null values using eq null
	suite.AddTest(
		"test_filter_eq_null",
		"Filter for entities where property eq null",
		func(ctx *framework.TestContext) error {
			resp, err := ctx.GET("/ProductDescriptions?$filter=LongText eq null")
			if err != nil {
				return err
			}

			if resp.StatusCode == 400 {
				return framework.NewError("null literal handling in $filter not implemented")
			}
			if resp.StatusCode != 200 {
				return fmt.Errorf("expected status 200, got %d", resp.StatusCode)
			}

			var body map[string]interface{}
			if err := json.Unmarshal(resp.Body, &body); err != nil {
				return fmt.Errorf("response is not valid JSON: %w", err)
			}
			items, ok := body["value"].([]interface{})
			if !ok {
				return fmt.Errorf("response missing 'value' array")
			}
			for i, item := range items {
				entity, ok := item.(map[string]interface{})
				if !ok {
					continue
				}
				v, exists := entity["LongText"]
				if exists && v != nil {
					return fmt.Errorf("item %d: LongText eq null filter returned item with non-null LongText: %v", i, v)
				}
			}
			return nil
		},
	)

	// Test 3: Filter for non-null values using ne null
	suite.AddTest(
		"test_filter_ne_null",
		"Filter for entities where property ne null",
		func(ctx *framework.TestContext) error {
			resp, err := ctx.GET("/ProductDescriptions?$filter=LongText ne null")
			if err != nil {
				return err
			}

			if resp.StatusCode == 400 {
				return framework.NewError("null literal handling in $filter not implemented")
			}
			if resp.StatusCode != 200 {
				return fmt.Errorf("expected status 200, got %d", resp.StatusCode)
			}

			var body map[string]interface{}
			if err := json.Unmarshal(resp.Body, &body); err != nil {
				return fmt.Errorf("response is not valid JSON: %w", err)
			}
			items, ok := body["value"].([]interface{})
			if !ok {
				return fmt.Errorf("response missing 'value' array")
			}
			for i, item := range items {
				entity, ok := item.(map[string]interface{})
				if !ok {
					continue
				}
				v, exists := entity["LongText"]
				if exists && v == nil {
					return fmt.Errorf("item %d: LongText ne null filter returned item with null LongText", i)
				}
			}
			return nil
		},
	)

	// Test 4: Response includes null values as JSON null
	suite.AddTest(
		"test_response_null_representation",
		"Response represents null values as JSON null",
		func(ctx *framework.TestContext) error {
			// Create a ProductDescription with null LongText explicitly
			pid, err := firstEntityID(ctx, "Products")
			if err != nil {
				return err
			}
			createResp, err := ctx.POST("/ProductDescriptions", map[string]interface{}{
				"ProductID":   pid,
				"LanguageKey": "T2",
				"Description": "Test description for null representation",
				"LongText":    nil,
			})
			if err != nil {
				return err
			}

			if createResp.StatusCode != 201 {
				return fmt.Errorf("failed to create entity (status: %d)", createResp.StatusCode)
			}

			var createResult map[string]interface{}
			if err := json.Unmarshal(createResp.Body, &createResult); err != nil {
				return fmt.Errorf("failed to parse created entity: %w", err)
			}

			productID, ok := createResult["ProductID"].(string)
			if !ok {
				return fmt.Errorf("could not get ProductID from created entity")
			}

			langKey, ok := createResult["LanguageKey"].(string)
			if !ok {
				return fmt.Errorf("could not get LanguageKey from created entity")
			}

			// Get the entity and verify LongText is represented as null
			getResp, err := ctx.GET(fmt.Sprintf("/ProductDescriptions(ProductID=%s,LanguageKey='%s')", productID, langKey))
			if err != nil {
				return err
			}

			// Verify LongText is null in the response
			bodyStr := string(getResp.Body)
			if !strings.Contains(bodyStr, `"LongText":null`) {
				return fmt.Errorf("LongText not represented as null in JSON response")
			}

			return nil
		},
	)

	// Test 5: Update property to null
	suite.AddTest(
		"test_update_to_null",
		"Update property to null value",
		func(ctx *framework.TestContext) error {
			// Create a test entity with non-null LongText
			pid, err := firstEntityID(ctx, "Products")
			if err != nil {
				return err
			}
			createResp, err := ctx.POST("/ProductDescriptions", map[string]interface{}{
				"ProductID":   pid,
				"LanguageKey": "T3",
				"Description": "Test description for nullable update",
				"LongText":    "Some long text",
			})
			if err != nil {
				return err
			}

			if createResp.StatusCode != 201 {
				return fmt.Errorf("failed to create entity (status: %d)", createResp.StatusCode)
			}

			var createResult map[string]interface{}
			if err := json.Unmarshal(createResp.Body, &createResult); err != nil {
				return fmt.Errorf("failed to parse created entity: %w", err)
			}

			productID, ok := createResult["ProductID"].(string)
			if !ok {
				return fmt.Errorf("could not get ProductID from created entity")
			}

			langKey, ok := createResult["LanguageKey"].(string)
			if !ok {
				return fmt.Errorf("could not get LanguageKey from created entity")
			}

			// Now update LongText to null
			patchResp, err := ctx.PATCH(fmt.Sprintf("/ProductDescriptions(ProductID=%s,LanguageKey='%s')", productID, langKey), map[string]interface{}{
				"LongText": nil,
			})
			if err != nil {
				return err
			}

			if patchResp.StatusCode != 200 && patchResp.StatusCode != 204 {
				return fmt.Errorf("expected status 200 or 204, got %d", patchResp.StatusCode)
			}

			return nil
		},
	)

	// Test 6: Null literal in URL filter
	suite.AddTest(
		"test_null_literal_url",
		"Null literal in URL filter",
		func(ctx *framework.TestContext) error {
			resp, err := ctx.GET("/ProductDescriptions?$filter=LongText eq null")
			if err != nil {
				return err
			}

			if resp.StatusCode == 400 {
				return framework.NewError("null literal handling in $filter not implemented")
			}
			if resp.StatusCode != 200 {
				return fmt.Errorf("expected status 200, got %d", resp.StatusCode)
			}

			var body map[string]interface{}
			if err := json.Unmarshal(resp.Body, &body); err != nil {
				return fmt.Errorf("response is not valid JSON: %w", err)
			}
			items, ok := body["value"].([]interface{})
			if !ok {
				return fmt.Errorf("response missing 'value' array")
			}
			for i, item := range items {
				entity, ok := item.(map[string]interface{})
				if !ok {
					continue
				}
				v, exists := entity["LongText"]
				if exists && v != nil {
					return fmt.Errorf("item %d: LongText eq null filter returned item with non-null LongText: %v", i, v)
				}
			}
			return nil
		},
	)

	// Test 7: Accessing null property returns appropriate response
	suite.AddTest(
		"test_access_null_property",
		"Accessing null property returns appropriate response",
		func(ctx *framework.TestContext) error {
			// Create an entity with null LongText
			pid, err := firstEntityID(ctx, "Products")
			if err != nil {
				return err
			}
			createResp, err := ctx.POST("/ProductDescriptions", map[string]interface{}{
				"ProductID":   pid,
				"LanguageKey": "T4",
				"Description": "Test description for null property access",
				"LongText":    nil,
			})
			if err != nil {
				return err
			}

			if createResp.StatusCode != 201 {
				return fmt.Errorf("failed to create entity (status: %d)", createResp.StatusCode)
			}

			var createResult map[string]interface{}
			if err := json.Unmarshal(createResp.Body, &createResult); err != nil {
				return fmt.Errorf("failed to parse created entity: %w", err)
			}

			productID, ok := createResult["ProductID"].(string)
			if !ok {
				return fmt.Errorf("could not get ProductID from created entity")
			}

			langKey, ok := createResult["LanguageKey"].(string)
			if !ok {
				return fmt.Errorf("could not get LanguageKey from created entity")
			}

			path := fmt.Sprintf("/ProductDescriptions(ProductID=%s,LanguageKey='%s')", productID, langKey)
			read, err := ctx.GET(path)
			if err != nil {
				return err
			}
			if err := ctx.AssertStatusCode(read, 200); err != nil {
				return err
			}
			var entity map[string]interface{}
			if err := ctx.GetJSON(read, &entity); err != nil {
				return err
			}
			if value, present := entity["LongText"]; !present || value != nil {
				return fmt.Errorf("fixture must have a null LongText property")
			}
			for _, suffix := range []string{"/LongText", "/LongText/$value"} {
				resp, err := ctx.GET(path + suffix)
				if err != nil {
					return err
				}
				if err := ctx.AssertStatusCode(resp, 204); err != nil {
					return err
				}
				if len(resp.Body) != 0 {
					return fmt.Errorf("null property response must have an empty body")
				}
			}
			return nil
		},
	)

	// Test 8: Setting non-nullable property to null handled correctly
	suite.AddTest(
		"test_nonnullable_reject_null",
		"Setting non-nullable property to null handled correctly",
		func(ctx *framework.TestContext) error {
			// Try to create entity with required non-nullable field as null
			// Description is non-nullable
			pid, err := firstEntityID(ctx, "Products")
			if err != nil {
				return err
			}
			resp, err := ctx.POST("/ProductDescriptions", map[string]interface{}{
				"ProductID":   pid,
				"LanguageKey": "T5",
				"Description": nil, // Description is non-nullable
				"LongText":    "Some text",
			})
			if err != nil {
				return err
			}

			// Should return 400 Bad Request since Description is non-nullable
			if resp.StatusCode != 400 {
				return fmt.Errorf("expected status 400 for null in non-nullable property, got %d", resp.StatusCode)
			}

			return nil
		},
	)

	// Test: Omitting a Nullable=false property from POST must return 400 (CSDL §6.2.2)
	// Distinct from sending null: the property is absent from the request body entirely.
	suite.AddTest(
		"test_nonnullable_omit_required_field",
		"Omitting a Nullable=false property from POST returns 400 (CSDL §6.2.2)",
		func(ctx *framework.TestContext) error {
			pid, err := firstEntityID(ctx, "Products")
			if err != nil {
				return err
			}
			// POST a ProductDescription without the required Description field.
			resp, err := ctx.POST("/ProductDescriptions", map[string]interface{}{
				"ProductID":   pid,
				"LanguageKey": "T6",
				// "Description" omitted intentionally — Nullable=false
				"LongText": "Some text",
			})
			if err != nil {
				return err
			}
			// A Nullable=false property with no declared DefaultValue must cause 400.
			// If the server assigns a default (e.g. empty string) and returns 201,
			// skip rather than fail — the spec allows default-value behaviour.
			if resp.StatusCode == 201 {
				// Check that Description got a non-null value (server applied a default).
				var created map[string]interface{}
				if err := json.Unmarshal(resp.Body, &created); err != nil {
					return fmt.Errorf("POST succeeded but response is not JSON: %w", err)
				}
				if v, ok := created["Description"]; ok && v != nil {
					return ctx.Skip("server applied a default value for omitted Nullable=false Description — 201 is acceptable")
				}
				return framework.NewError("POST succeeded (201) but Description is null or absent — Nullable=false violation (CSDL §6.2.2)")
			}
			if resp.StatusCode != 400 {
				return fmt.Errorf("expected 400 for omitted Nullable=false property, got %d", resp.StatusCode)
			}
			return nil
		},
	)

	return suite
}
