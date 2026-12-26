package v4_0

import (
	"fmt"
	"net/url"

	"github.com/nlstn/odata-compliance-suite/framework"
)

// HeaderODataEntityId covers Protocol §8.3.3: the header is mandatory on a
// 204 create/upsert response, not on all successful creates.
func HeaderODataEntityId() *framework.TestSuite {
	suite := framework.NewTestSuite(
		"8.2.3 OData-EntityId Header",
		"Verify the entity-id when present and require it on a 204 create response.",
		"https://docs.oasis-open.org/odata/odata/v4.0/errata03/os/complete/part1-protocol/odata-v4.0-errata03-os-part1-protocol-complete.html#_Header_OData-EntityId",
	)
	check := func(ctx *framework.TestContext, preferMinimal bool) error {
		name := "EntityId Ordinary Fixture"
		if preferMinimal {
			name = "EntityId Minimal Fixture"
		}
		payload, err := buildProductPayload(ctx, name, 55.00)
		if err != nil {
			return err
		}
		headers := []framework.Header{{Key: "OData-MaxVersion", Value: "4.0"}, {Key: "OData-Version", Value: "4.0"}}
		if preferMinimal {
			headers = append(headers, framework.Header{Key: "Prefer", Value: "return=minimal"})
		}
		resp, err := ctx.POST("/Products", payload, headers...)
		if err != nil {
			return err
		}
		if resp.StatusCode != 201 && !(preferMinimal && resp.StatusCode == 204) {
			return fmt.Errorf("create returned %d (want 201 or, for return=minimal, 204)", resp.StatusCode)
		}
		if resp.StatusCode == 204 && len(resp.Body) != 0 {
			return fmt.Errorf("204 create response must have an empty body")
		}
		// Confirm that the fixture was actually created independently of the
		// optional header and without following an arbitrary header URL.
		query := "/Products?$filter=" + url.QueryEscape("Name eq '"+name+"'")
		read, err := ctx.GET(query, headers[0])
		if err != nil {
			return err
		}
		if err := ctx.AssertStatusCode(read, 200); err != nil {
			return err
		}
		products, err := ctx.ParseEntityCollection(read)
		if err != nil || len(products) != 1 {
			return fmt.Errorf("expected exactly one created fixture, got %d: %v", len(products), err)
		}
		wantID, err := parseEntityID(products[0]["ID"])
		if err != nil {
			return err
		}
		entityID := resp.Headers.Get("OData-EntityId")
		if entityID == "" {
			if resp.StatusCode == 204 {
				return fmt.Errorf("204 create response requires OData-EntityId")
			}
			return nil
		}
		// The protocol allows opaque IDs; $entity is the resolution endpoint
		// instead of assuming they are directly dereferenceable URLs.
		resolved, err := ctx.GET("/$entity?$id="+url.QueryEscape(entityID), headers[0])
		if err != nil {
			return err
		}
		if err := ctx.AssertStatusCode(resolved, 200); err != nil {
			return err
		}
		var entity map[string]interface{}
		if err := ctx.GetJSON(resolved, &entity); err != nil {
			return err
		}
		gotID, err := parseEntityID(entity["ID"])
		if err != nil || gotID != wantID || entity["Name"] != name {
			return fmt.Errorf("OData-EntityId resolved to wrong fixture: %q, want %q (%v)", gotID, wantID, err)
		}
		return nil
	}
	suite.AddTest("test_odata_entityid_header", "Optional OData-EntityId on 201 identifies the created entity", func(ctx *framework.TestContext) error {
		return check(ctx, false)
	})
	suite.AddTest("test_odata_entityid_header_return_minimal", "OData-EntityId is required on 204 and identifies the created entity", func(ctx *framework.TestContext) error {
		return check(ctx, true)
	})
	return suite
}
