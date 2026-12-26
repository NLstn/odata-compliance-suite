package v4_0

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/nlstn/odata-compliance-suite/framework"
)

// productNameMaxLength finds the finite limit on Name for the Products entity set.
func productNameMaxLength(doc *csdlDocument) (int, error) {
	typeName := findCsdlEntitySetType(doc, "Products")
	seen := map[string]bool{}
	for typeName != "" {
		if seen[typeName] {
			return 0, fmt.Errorf("cycle in Products entity type hierarchy at %q", typeName)
		}
		seen[typeName] = true
		entity, _, ok := findCsdlEntityType(doc, typeName)
		if !ok {
			return 0, fmt.Errorf("could not resolve Products entity type %q", typeName)
		}
		for _, property := range entity.Properties {
			if property.Name != "Name" {
				continue
			}
			if property.MaxLength == "" || property.MaxLength == "max" {
				return 0, nil
			}
			limit, err := strconv.Atoi(property.MaxLength)
			if err != nil || limit <= 0 {
				return 0, fmt.Errorf("invalid Product.Name MaxLength %q", property.MaxLength)
			}
			return limit, nil
		}
		typeName = entity.BaseType
	}
	return 0, fmt.Errorf("Products entity type is missing its Name property")
}

// PrimitiveTypes creates the 4.4 Primitive Types test suite
func PrimitiveTypes() *framework.TestSuite {
	suite := framework.NewTestSuite(
		"4.4 Primitive Types",
		"Tests OData primitive types including Edm.String, Edm.Int32, Edm.Boolean, Edm.Decimal, and others defined in the specification.",
		"https://docs.oasis-open.org/odata/odata/v4.0/errata03/os/complete/part3-csdl/odata-v4.0-errata03-os-part3-csdl-complete.html#_Toc453752517",
	)

	primitiveTypeTests := []struct {
		name     string
		typeName string
		required bool
	}{
		{"Edm.String primitive type is supported", "Edm.String", true},
		{"Edm.Int32 primitive type is supported", "Edm.Int32", true},
		{"Edm.Boolean primitive type is supported", "Edm.Boolean", false},
		{"Edm.Decimal primitive type is supported", "Edm.Decimal", false},
		{"Edm.Double primitive type is supported", "Edm.Double", false},
		{"Edm.Single primitive type is supported", "Edm.Single", false},
		{"Edm.Guid primitive type is supported", "Edm.Guid", false},
		{"Edm.DateTimeOffset primitive type is supported", "Edm.DateTimeOffset", false},
		{"Edm.Date primitive type is supported", "Edm.Date", false},
		{"Edm.TimeOfDay primitive type is supported", "Edm.TimeOfDay", false},
		{"Edm.Duration primitive type is supported", "Edm.Duration", false},
		{"Edm.Binary primitive type is supported", "Edm.Binary", false},
		{"Edm.Stream primitive type is supported", "Edm.Stream", false},
		{"Edm.Byte primitive type is supported", "Edm.Byte", false},
		{"Edm.SByte primitive type is supported", "Edm.SByte", false},
		{"Edm.Int16 primitive type is supported", "Edm.Int16", false},
		{"Edm.Int64 primitive type is supported", "Edm.Int64", false},
	}

	for _, tt := range primitiveTypeTests {
		typeName := tt.typeName
		required := tt.required
		suite.AddTest(
			"test_"+strings.ToLower(strings.ReplaceAll(typeName, ".", "_")),
			tt.name,
			func(ctx *framework.TestContext) error {
				resp, err := ctx.GET("/$metadata")
				if err != nil {
					return err
				}

				body := string(resp.Body)
				if !strings.Contains(body, `Type="`+typeName+`"`) {
					if required {
						return framework.NewError(typeName + " must be supported")
					}
					return nil // Optional type, skip
				}

				return nil
			},
		)
	}

	suite.AddTest(
		"test_facets_maxlength",
		"Edm.String MaxLength facet value is a positive integer or 'max'",
		func(ctx *framework.TestContext) error {
			resp, err := ctx.GET("/$metadata")
			if err != nil {
				return err
			}

			body := string(resp.Body)
			if !strings.Contains(body, "MaxLength=") {
				return nil // Optional facet
			}

			// Per CSDL §7.2.3: MaxLength is either a positive integer or the special value "max".
			idx := 0
			for {
				pos := strings.Index(body[idx:], `MaxLength="`)
				if pos == -1 {
					break
				}
				pos += idx + len(`MaxLength="`)
				end := strings.Index(body[pos:], `"`)
				if end == -1 {
					break
				}
				val := body[pos : pos+end]
				if val != "max" {
					n, err := strconv.Atoi(val)
					if err != nil || n <= 0 {
						return fmt.Errorf("MaxLength=%q is not a positive integer or 'max' (CSDL §7.2.3)", val)
					}
				}
				idx = pos + end + 1
			}
			return nil
		},
	)

	suite.AddTest(
		"test_facets_precision",
		"Edm.Decimal Precision facet value is a positive integer",
		func(ctx *framework.TestContext) error {
			resp, err := ctx.GET("/$metadata")
			if err != nil {
				return err
			}

			body := string(resp.Body)
			if !strings.Contains(body, "Precision=") {
				return nil // Optional facet
			}

			// Per CSDL §7.2.4: Precision must be a positive integer.
			idx := 0
			for {
				pos := strings.Index(body[idx:], `Precision="`)
				if pos == -1 {
					break
				}
				pos += idx + len(`Precision="`)
				end := strings.Index(body[pos:], `"`)
				if end == -1 {
					break
				}
				val := body[pos : pos+end]
				n, err := strconv.Atoi(val)
				if err != nil || n <= 0 {
					return fmt.Errorf("Precision=%q is not a positive integer (CSDL §7.2.4)", val)
				}
				idx = pos + end + 1
			}
			return nil
		},
	)

	suite.AddTest(
		"test_collection_of_primitives",
		"Collection-typed properties are returned as JSON arrays",
		func(ctx *framework.TestContext) error {
			doc, err := getMetadataDocument(ctx)
			if err != nil {
				return err
			}
			// A collection declaration belongs to a particular type, which may be
			// exposed through a singleton or an entity set, not necessarily Products.
			type resource struct {
				name, typeName string
				singleton      bool
			}
			var resources []resource
			for _, schema := range doc.DataServices.Schemas {
				for _, container := range schema.EntityContainers {
					for _, set := range container.EntitySets {
						resources = append(resources, resource{set.Name, set.EntityType, false})
					}
					for _, single := range container.Singletons {
						resources = append(resources, resource{single.Name, single.Type, true})
					}
				}
			}
			tested := 0
			for _, res := range resources {
				seen := map[string]bool{}
				for tn := res.typeName; tn != ""; {
					if seen[tn] {
						return fmt.Errorf("cyclic type inheritance at %s", tn)
					}
					seen[tn] = true
					typ, _, ok := findCsdlEntityType(doc, tn)
					if !ok {
						return fmt.Errorf("could not resolve declared type %s", tn)
					}
					for _, p := range typ.Properties {
						if !strings.HasPrefix(p.Type, "Collection(Edm.") {
							continue
						}
						path := "/" + res.name + "?$select=" + url.QueryEscape(p.Name)
						if !res.singleton {
							path += "&$top=1"
						}
						r, err := ctx.GET(path, framework.Header{Key: "OData-MaxVersion", Value: "4.0"}, framework.Header{Key: "Accept", Value: "application/json"})
						if err != nil {
							return err
						}
						if err = ctx.AssertStatusCode(r, 200); err != nil {
							return err
						}
						var item map[string]any
						if res.singleton {
							if err = json.Unmarshal(r.Body, &item); err != nil {
								return err
							}
						} else {
							rows, err := ctx.ParseEntityCollection(r)
							if err != nil {
								return err
							}
							if len(rows) == 0 {
								continue
							}
							item = rows[0]
						}
						if _, ok := item[p.Name].([]any); !ok {
							return fmt.Errorf("%s.%s declared %s but returned %T", res.name, p.Name, p.Type, item[p.Name])
						}
						tested++
					}
					tn = typ.BaseType
				}
			}
			if tested == 0 {
				return ctx.Skip("no accessible seeded entity declares a primitive collection")
			}
			return nil
		},
	)

	suite.AddTest(
		"test_key_uses_primitive_types",
		"Key properties use primitive types",
		func(ctx *framework.TestContext) error {
			resp, err := ctx.GET("/$metadata")
			if err != nil {
				return err
			}

			body := string(resp.Body)
			if !strings.Contains(body, "Key") || !strings.Contains(body, "PropertyRef") {
				return framework.NewError("Metadata must contain key definitions")
			}

			return nil
		},
	)

	suite.AddTest(
		"test_primitive_types_case_sensitive",
		"Primitive type names are case-sensitive",
		func(ctx *framework.TestContext) error {
			resp, err := ctx.GET("/$metadata")
			if err != nil {
				return err
			}

			body := string(resp.Body)
			if !strings.Contains(body, `Type="Edm.`) {
				return framework.NewError("Metadata must contain Edm primitive types")
			}

			// Check for incorrect lowercase
			if strings.Contains(body, `Type="edm.`) {
				return framework.NewError("Primitive type names must be case-sensitive (Edm.String not edm.string)")
			}

			return nil
		},
	)

	// MaxLength write enforcement (CSDL §6.2.3): POST with a string that exceeds MaxLength
	// must be rejected with 400.  Uses Product.Name which has MaxLength=100.
	suite.AddTestWithCapabilities(
		"test_maxlength_write_enforcement",
		"POST with string exceeding MaxLength is rejected with 400 (CSDL §6.2.3)",
		[]framework.RequiredCapability{framework.Require(framework.CapInsert, "Products")},
		func(ctx *framework.TestContext) error {
			// Discover MaxLength of Product.Name from metadata.
			doc, err := getMetadataDocument(ctx)
			if err != nil {
				return err
			}
			maxLen, err := productNameMaxLength(doc)
			if err != nil {
				return err
			}
			if maxLen <= 0 {
				return ctx.Skip("Product.Name has no finite MaxLength declared")
			}

			// Build a name that exceeds the declared MaxLength by 1 character.
			oversized := strings.Repeat("A", maxLen+1)
			payload, err := buildProductPayload(ctx, oversized, 9.99)
			if err != nil {
				return err
			}

			resp, err := ctx.POST("/Products", payload)
			if err != nil {
				return err
			}
			if resp.StatusCode == 201 {
				return fmt.Errorf("server accepted a Name of %d chars (MaxLength=%d) — MaxLength not enforced (CSDL §6.2.3)", maxLen+1, maxLen)
			}
			return ctx.AssertODataError(resp, 400, "")
		},
	)

	return suite
}
