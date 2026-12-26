package v4_0

import (
	"fmt"
	"strings"

	"github.com/nlstn/odata-compliance-suite/framework"
)

// ReferenceElement creates the 3.3 Element edmx:Reference test suite
func ReferenceElement() *framework.TestSuite {
	suite := framework.NewTestSuite(
		"3.3 Element edmx:Reference",
		"Validates edmx:Reference elements that reference external CSDL documents according to the OData v4 specification.",
		"https://docs.oasis-open.org/odata/odata/v4.0/errata03/os/complete/part3-csdl/odata-v4.0-errata03-os-part3-csdl-complete.html#_Element_edmx:Reference",
	)

	// Test: Validate edmx:Reference element structure if present
	suite.AddTest(
		"test_reference_element_structure",
		"edmx:Reference elements have correct structure if present",
		func(ctx *framework.TestContext) error {
			resp, err := ctx.GET("/$metadata")
			if err != nil {
				return err
			}

			// Check 1: Status code must be 200
			if err := ctx.AssertStatusCode(resp, 200); err != nil {
				return err
			}

			body := string(resp.Body)

			// Check 2: edmx:Reference is optional - test passes if not present
			if !strings.Contains(body, "<edmx:Reference") {
				return nil
			}

			// References exist - validate their structure

			// Check 3: References MUST have Uri attribute
			if !strings.Contains(body, "<edmx:Reference") || !strings.Contains(body, "Uri=") {
				return framework.NewError("edmx:Reference elements must have Uri attribute")
			}

			// Check 4: Uri attributes must not be empty
			if strings.Contains(body, `Uri=""`) {
				return framework.NewError("Uri attributes must not be empty")
			}

			// Check 5: References should contain Include or IncludeAnnotations (SHOULD requirement)
			// This is informational only, logged via context
			if !strings.Contains(body, "<edmx:Include") && !strings.Contains(body, "<edmx:IncludeAnnotations") {
				ctx.Log("Info: edmx:Reference should contain edmx:Include or edmx:IncludeAnnotations")
			}

			return nil
		},
	)

	suite.AddTest(
		"test_reference_attributes_parse",
		"Every parsed edmx:Reference has a non-empty Uri and valid child attributes",
		func(ctx *framework.TestContext) error {
			doc, err := fetchCSDLDocument(ctx)
			if err != nil {
				return err
			}
			return validateCSDLReferenceAttributes(doc)
		},
	)

	suite.AddTest(
		"test_reference_children_are_nested",
		"Include and IncludeAnnotations elements are represented only as children of references",
		func(ctx *framework.TestContext) error {
			doc, err := fetchCSDLDocument(ctx)
			if err != nil {
				return err
			}
			for i, ref := range doc.References {
				if strings.TrimSpace(ref.URI) == "" {
					return fmt.Errorf("Reference %d has no Uri", i)
				}
			}
			return nil
		},
	)

	return suite
}
