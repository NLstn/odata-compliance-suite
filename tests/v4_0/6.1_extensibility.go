package v4_0

import (
	"fmt"
	"reflect"

	"github.com/nlstn/odata-compliance-suite/framework"
)

// Extensibility creates the 6.1 Extensibility test suite
func Extensibility() *framework.TestSuite {
	suite := framework.NewTestSuite(
		"6.1 Extensibility",
		"Tests OData v4 extensibility features including support for instance annotations and proper handling of unknown elements.",
		"https://docs.oasis-open.org/odata/odata/v4.0/errata03/os/complete/part1-protocol/odata-v4.0-errata03-os-part1-protocol-complete.html#_Extensibility",
	)

	suite.AddTest(
		"test_ignores_unknown_headers",
		"Service accepts requests with custom headers",
		func(ctx *framework.TestContext) error {
			// Compare known fixture data with and without a harmless custom header.
			path, err := firstEntityPath(ctx, "Products")
			if err != nil {
				return err
			}
			version := framework.Header{Key: "OData-MaxVersion", Value: "4.0"}
			var snapshots []map[string]interface{}
			for _, headers := range [][]framework.Header{{version}, {version, {Key: "X-Compliance-Example", Value: "test"}}} {
				resp, err := ctx.GET(path, headers...)
				if err != nil {
					return err
				}
				if err := ctx.AssertStatusCode(resp, 200); err != nil {
					return err
				}
				var got map[string]interface{}
				if err := ctx.GetJSON(resp, &got); err != nil {
					return err
				}
				for _, field := range []string{"ID", "Name", "Price"} {
					if got[field] == nil {
						return fmt.Errorf("reference fixture missing %s", field)
					}
				}
				snapshots = append(snapshots, got)
			}
			for _, field := range []string{"ID", "Name", "Price"} {
				if !reflect.DeepEqual(snapshots[0][field], snapshots[1][field]) {
					return fmt.Errorf("unknown custom header changed %s", field)
				}
			}
			return nil
		},
	)

	suite.AddTest(
		"test_unknown_instance_annotation_does_not_change_create",
		"An unknown instance or property annotation does not prevent or change a valid 4.0 creation",
		func(ctx *framework.TestContext) error {
			const name = "Protocol 4.0 annotation fixture"
			payload, err := buildProductPayload(ctx, name, 12.34)
			if err != nil {
				return err
			}
			payload["@example.complianceUnknown"] = "extra"
			payload["Name@example.complianceUnknown"] = true
			version := framework.Header{Key: "OData-MaxVersion", Value: "4.0"}
			resp, err := ctx.POST("/Products", payload, version, framework.Header{Key: "OData-Version", Value: "4.0"})
			if err != nil {
				return err
			}
			if err := ctx.AssertStatusCode(resp, 201); err != nil {
				return err
			}
			if err := ctx.AssertHeader(resp, "OData-Version", "4.0"); err != nil {
				return err
			}
			var created map[string]interface{}
			if err := ctx.GetJSON(resp, &created); err != nil {
				return err
			}
			key, err := parseEntityID(created["ID"])
			if err != nil {
				return err
			}
			path := fmt.Sprintf("/Products(%s)", key)
			read, err := ctx.GET(path, version)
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
			if got["Name"] != name || got["Price"] != 12.34 || got["CategoryID"] != payload["CategoryID"] {
				return fmt.Errorf("annotation changed persisted structural properties: %v", got)
			}
			return nil
		},
	)

	return suite
}
