package v4_0

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/nlstn/odata-compliance-suite/framework"
)

// PreferenceIncludeAnnotations creates the 8.2.8.4 odata.include-annotations test suite.
func PreferenceIncludeAnnotations() *framework.TestSuite {
	suite := framework.NewTestSuite(
		"8.2.8.4 Preference odata.include-annotations",
		"Validates that the odata.include-annotations Prefer option is accepted, applied, and reported via Preference-Applied.",
		"https://docs.oasis-open.org/odata/odata/v4.0/errata03/os/complete/part1-protocol/odata-v4.0-errata03-os-part1-protocol-complete.html#_Toc445374560",
	)

	suite.AddTest(
		"test_include_annotations_wildcard_accepted",
		"Prefer: odata.include-annotations=\"*\" is accepted on collection reads",
		func(ctx *framework.TestContext) error {
			resp, err := ctx.GET("/Products?$top=3",
				framework.Header{Key: "Prefer", Value: `odata.include-annotations="*"`})
			if err != nil {
				return err
			}

			if resp.StatusCode < http.StatusOK || resp.StatusCode >= 300 {
				return framework.NewError(fmt.Sprintf("expected 2xx, got %d", resp.StatusCode))
			}

			if err := ctx.AssertJSONField(resp, "value"); err != nil {
				return framework.NewError(fmt.Sprintf("response must be a valid collection payload: %v", err))
			}

			return nil
		},
	)

	suite.AddTest(
		"test_include_annotations_exclude_all_accepted",
		"Prefer: odata.include-annotations=\"-*\" is accepted (suppress all annotations)",
		func(ctx *framework.TestContext) error {
			resp, err := ctx.GET("/Products?$top=3",
				framework.Header{Key: "Prefer", Value: `odata.include-annotations="-*"`})
			if err != nil {
				return err
			}

			if resp.StatusCode < http.StatusOK || resp.StatusCode >= 300 {
				return framework.NewError(fmt.Sprintf("expected 2xx, got %d", resp.StatusCode))
			}

			return nil
		},
	)

	suite.AddTest(
		"test_include_annotations_specific_term_accepted",
		"Prefer: odata.include-annotations with a specific term is accepted",
		func(ctx *framework.TestContext) error {
			resp, err := ctx.GET("/Products?$top=3",
				framework.Header{Key: "Prefer", Value: `odata.include-annotations="Org.OData.Core.V1.Computed"`})
			if err != nil {
				return err
			}

			if resp.StatusCode < http.StatusOK || resp.StatusCode >= 300 {
				return framework.NewError(fmt.Sprintf("expected 2xx, got %d", resp.StatusCode))
			}

			return nil
		},
	)

	suite.AddTest(
		"test_include_annotations_combined_rules_accepted",
		"Prefer: odata.include-annotations with combined include/exclude rules is accepted",
		func(ctx *framework.TestContext) error {
			resp, err := ctx.GET("/Products?$top=3",
				framework.Header{Key: "Prefer", Value: `odata.include-annotations="*,-Org.OData.Core.V1.Description"`})
			if err != nil {
				return err
			}

			if resp.StatusCode < http.StatusOK || resp.StatusCode >= 300 {
				return framework.NewError(fmt.Sprintf(
					"expected 2xx for combined include-annotations rule, got %d", resp.StatusCode))
			}

			return nil
		},
	)

	suite.AddTest(
		"test_include_annotations_on_entity_read",
		"Prefer: odata.include-annotations is accepted on individual entity reads",
		func(ctx *framework.TestContext) error {
			productPath, err := firstEntityPath(ctx, "Products")
			if err != nil {
				return err
			}

			resp, err := ctx.GET(productPath,
				framework.Header{Key: "Prefer", Value: `odata.include-annotations="*"`})
			if err != nil {
				return err
			}

			if resp.StatusCode != http.StatusOK {
				return framework.NewError(fmt.Sprintf("expected 200, got %d", resp.StatusCode))
			}

			// A service MAY ignore this hint. If it acknowledges the preference,
			// the echoed filter may differ from the requested value.
			applied := resp.Headers.Get("Preference-Applied")
			if applied != "" && !strings.Contains(strings.ToLower(applied), "odata.include-annotations") {
				return fmt.Errorf("unexpected applied preference: %q", applied)
			}
			if err := ctx.AssertJSONField(resp, "ID"); err != nil {
				return err
			}

			return nil
		},
	)

	suite.AddTest(
		"test_include_annotations_conflicting_identifier_no_exception",
		"Conflicting include/exclude of the same term must not cause an exception",
		func(ctx *framework.TestContext) error {
			resp, err := ctx.GET("/Products?$top=1",
				framework.Header{Key: "OData-MaxVersion", Value: "4.0"},
				framework.Header{Key: "Prefer", Value: `odata.include-annotations="Org.OData.Core.V1.Description,-Org.OData.Core.V1.Description"`})
			if err != nil {
				return err
			}
			if err := ctx.AssertStatusCode(resp, 200); err != nil {
				return err
			}
			return ctx.AssertJSONField(resp, "value")
		},
	)

	return suite
}
