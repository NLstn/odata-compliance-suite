package v4_0

import (
	"encoding/json"
	"fmt"
	"math"

	"github.com/nlstn/odata-compliance-suite/framework"
)

// ReturningResults creates the 11.4.12 Returning Results from Data Modification test suite
func ReturningResults() *framework.TestSuite {
	suite := framework.NewTestSuite(
		"11.4.12 Returning Results from Modifications",
		"Tests returning entities from POST, PATCH, PUT operations with Prefer header.",
		"https://docs.oasis-open.org/odata/odata/v4.0/errata03/os/complete/part1-protocol/odata-v4.0-errata03-os-part1-protocol-complete.html#_Toc370374903",
	)

	// Test 2: POST with return=representation returns 201 with entity
	suite.AddTest(
		"test_post_return_representation",
		"POST with return=representation returns 201 with entity",
		func(ctx *framework.TestContext) error {
			payload := map[string]interface{}{
				"Name":   "Representation Return Test",
				"Price":  149.99,
				"Status": 1,
			}

			resp, err := ctx.POST("/Products", payload,
				framework.Header{Key: "Content-Type", Value: "application/json"},
				framework.Header{Key: "Prefer", Value: "return=representation"})
			if err != nil {
				return err
			}

			if err := ctx.AssertStatusCode(resp, 201); err != nil {
				return err
			}

			// The response body must be a valid entity with the submitted values.
			var entity map[string]interface{}
			if err := json.Unmarshal(resp.Body, &entity); err != nil {
				return fmt.Errorf("POST return=representation body is not valid JSON: %w", err)
			}
			if _, ok := entity["ID"]; !ok {
				return fmt.Errorf("POST return=representation response missing ID field")
			}
			name, _ := entity["Name"].(string)
			if name != "Representation Return Test" {
				return fmt.Errorf("POST return=representation: Name=%q, expected %q", name, "Representation Return Test")
			}
			price, ok := entity["Price"].(float64)
			if !ok {
				return fmt.Errorf("POST return=representation response missing Price field")
			}
			if math.Abs(price-149.99) > 0.001 {
				return fmt.Errorf("POST return=representation: Price=%.2f, expected 149.99", price)
			}
			return nil
		},
	)

	// Test 3: PATCH with return=representation returns entity
	suite.AddTest(
		"test_patch_return_representation",
		"PATCH returns an updated entity when representation is honored",
		func(ctx *framework.TestContext) error {
			createPayload := map[string]interface{}{
				"Name":   "Patch Test",
				"Price":  50.00,
				"Status": 1,
			}

			createResp, err := ctx.POST("/Products", createPayload, framework.Header{Key: "Content-Type", Value: "application/json"})
			if err != nil {
				return err
			}

			if err := ctx.AssertStatusCode(createResp, 201); err != nil {
				return err
			}

			var createData map[string]interface{}
			if err := ctx.GetJSON(createResp, &createData); err != nil {
				return err
			}

			id := fmt.Sprintf("%v", createData["ID"])

			updatePayload := map[string]interface{}{
				"Price": 75.00,
			}

			patchResp, err := ctx.PATCH(fmt.Sprintf("/Products(%s)", id), updatePayload,
				framework.Header{Key: "Content-Type", Value: "application/json"},
				framework.Header{Key: "Prefer", Value: "return=representation"})
			if err != nil {
				return err
			}

			switch patchResp.StatusCode {
			case 200:
				var patchData map[string]interface{}
				if err := ctx.GetJSON(patchResp, &patchData); err != nil {
					return err
				}
				if patchData["Price"] != 75.0 || patchData["ID"] != createData["ID"] {
					return fmt.Errorf("200 PATCH returned a different resource or price")
				}
			case 204:
				if patchResp.Headers.Get("Preference-Applied") == "return=representation" || len(patchResp.Body) != 0 || patchResp.Headers.Get("ETag") != "" {
					return fmt.Errorf("204 PATCH cannot acknowledge return=representation or include content/ETag")
				}
			default:
				return fmt.Errorf("PATCH returned %d, want 200 or 204", patchResp.StatusCode)
			}
			read, err := ctx.GET(fmt.Sprintf("/Products(%s)", id))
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
			if entity["Price"] != 75.0 {
				return fmt.Errorf("PATCH did not persist the requested price")
			}
			return nil
		},
	)

	// Test 4: PATCH with return=minimal returns 204 No Content
	suite.AddTest(
		"test_patch_return_minimal",
		"PATCH returns 204 when minimal is honored or 200 with the resource",
		func(ctx *framework.TestContext) error {
			// First create an entity
			createPayload := map[string]interface{}{
				"Name":   "Patch Minimal Test",
				"Price":  60.00,
				"Status": 1,
			}

			createResp, err := ctx.POST("/Products", createPayload, framework.Header{Key: "Content-Type", Value: "application/json"})
			if err != nil {
				return err
			}

			if err := ctx.AssertStatusCode(createResp, 201); err != nil {
				return err
			}

			var createData map[string]interface{}
			if err := ctx.GetJSON(createResp, &createData); err != nil {
				return err
			}

			id := fmt.Sprintf("%v", createData["ID"])

			// Now PATCH with return=minimal
			updatePayload := map[string]interface{}{
				"Price": 85.00,
			}

			patchResp, err := ctx.PATCH(fmt.Sprintf("/Products(%s)", id), updatePayload,
				framework.Header{Key: "Content-Type", Value: "application/json"},
				framework.Header{Key: "Prefer", Value: "return=minimal"})
			if err != nil {
				return err
			}

			switch patchResp.StatusCode {
			case 204:
				if len(patchResp.Body) != 0 || patchResp.Headers.Get("ETag") != "" {
					return fmt.Errorf("204 PATCH must have an empty body and no ETag in 4.0")
				}
			case 200:
				if patchResp.Headers.Get("Preference-Applied") == "return=minimal" {
					return fmt.Errorf("200 PATCH cannot acknowledge return=minimal")
				}
				var representation map[string]interface{}
				if err := ctx.GetJSON(patchResp, &representation); err != nil {
					return err
				}
				if representation["ID"] != createData["ID"] || representation["Price"] != 85.0 {
					return fmt.Errorf("200 PATCH returned a different resource or price")
				}
			default:
				return fmt.Errorf("PATCH returned %d, want 200 or 204", patchResp.StatusCode)
			}
			read, err := ctx.GET(fmt.Sprintf("/Products(%s)", id))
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
			if entity["Price"] != 85.0 {
				return fmt.Errorf("204 PATCH did not persist the requested price")
			}
			return nil
		},
	)

	return suite
}
