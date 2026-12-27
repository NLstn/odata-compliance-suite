package framework

import (
	"encoding/xml"
	"fmt"
)

func CSDLWireContractTests(version, spec string) *TestSuite {
	suite := NewTestSuite("CSDL wire contract ("+version+")", "Check schema-valid referential constraints and annotation expression syntax.", spec)
	max := Header{Key: "OData-MaxVersion", Value: version}
	suite.AddTest("xml_referential_constraint", "Referential constraints describe dependent properties on single-valued navigation only", func(ctx *TestContext) error {
		r, e := ctx.GET("/$metadata", max, Header{Key: "Accept", Value: "application/xml"})
		if e != nil {
			return e
		}
		if e = ctx.AssertStatusCode(r, 200); e != nil {
			return e
		}
		var doc struct {
			Schemas []struct {
				Entities []struct {
					Name       string `xml:"Name,attr"`
					Navigation []struct {
						Name        string `xml:"Name,attr"`
						Type        string `xml:"Type,attr"`
						Constraints []struct {
							Property           string `xml:"Property,attr"`
							ReferencedProperty string `xml:"ReferencedProperty,attr"`
						} `xml:"ReferentialConstraint"`
					} `xml:"NavigationProperty"`
				} `xml:"EntityType"`
			} `xml:"DataServices>Schema"`
		}
		if e = xml.Unmarshal(r.Body, &doc); e != nil {
			return e
		}
		var product, category bool
		for _, schema := range doc.Schemas {
			for _, entity := range schema.Entities {
				for _, nav := range entity.Navigation {
					if entity.Name == "Product" && nav.Name == "Category" {
						product = true
						if len(nav.Constraints) != 1 || nav.Constraints[0].Property != "CategoryID" || nav.Constraints[0].ReferencedProperty != "ID" {
							return fmt.Errorf("incorrect Product.Category constraint")
						}
					}
					if entity.Name == "Category" && nav.Name == "Products" {
						category = true
						if len(nav.Constraints) != 0 {
							return fmt.Errorf("collection-valued Category.Products incorrectly contains a referential constraint")
						}
					}
				}
			}
		}
		if !product || !category {
			return fmt.Errorf("expected fixture navigation properties not found")
		}
		return nil
	})
	suite.AddTest("xml_model_fixture", "XML CSDL identifies the actual fixture keys, properties, facets, sets and stream kinds", func(ctx *TestContext) error {
		r, err := ctx.GET("/$metadata", max, Header{Key: "Accept", Value: "application/xml"})
		if err != nil {
			return err
		}
		if err = ctx.AssertStatusCode(r, 200); err != nil {
			return err
		}
		type property struct {
			Name      string `xml:"Name,attr"`
			Type      string `xml:"Type,attr"`
			Nullable  string `xml:"Nullable,attr"`
			MaxLength string `xml:"MaxLength,attr"`
		}
		type entity struct {
			Name      string `xml:"Name,attr"`
			HasStream bool   `xml:"HasStream,attr"`
			Key       []struct {
				Name string `xml:"Name,attr"`
			} `xml:"Key>PropertyRef"`
			Properties []property `xml:"Property"`
		}
		var doc struct {
			XMLName xml.Name `xml:"http://docs.oasis-open.org/odata/ns/edmx Edmx"`
			Version string   `xml:"Version,attr"`
			Schemas []struct {
				XMLName   xml.Name
				Namespace string   `xml:"Namespace,attr"`
				Entities  []entity `xml:"EntityType"`
				Complex   []struct {
					Name       string     `xml:"Name,attr"`
					Properties []property `xml:"Property"`
				} `xml:"ComplexType"`
				Enums []struct {
					Name    string `xml:"Name,attr"`
					IsFlags bool   `xml:"IsFlags,attr"`
					Members []struct {
						Name  string `xml:"Name,attr"`
						Value string `xml:"Value,attr"`
					} `xml:"Member"`
				} `xml:"EnumType"`
				Container struct {
					Name string `xml:"Name,attr"`
					Sets []struct {
						Name     string `xml:"Name,attr"`
						Type     string `xml:"EntityType,attr"`
						Bindings []struct {
							Path   string `xml:"Path,attr"`
							Target string `xml:"Target,attr"`
						} `xml:"NavigationPropertyBinding"`
					} `xml:"EntitySet"`
					Singletons []struct {
						Name string `xml:"Name,attr"`
						Type string `xml:"Type,attr"`
					} `xml:"Singleton"`
				} `xml:"EntityContainer"`
			} `xml:"DataServices>Schema"`
		}
		if err = xml.Unmarshal(r.Body, &doc); err != nil {
			return err
		}
		if doc.Version != version {
			return fmt.Errorf("XML version %s, want %s", doc.Version, version)
		}
		for _, schema := range doc.Schemas {
			if schema.Namespace != "ComplianceService" {
				continue
			}
			if schema.XMLName.Space != "http://docs.oasis-open.org/odata/ns/edm" {
				return fmt.Errorf("wrong EDM namespace")
			}
			types := map[string]entity{}
			for _, et := range schema.Entities {
				types[et.Name] = et
			}
			product, media, description := types["Product"], types["MediaItem"], types["ProductDescription"]
			if len(product.Key) != 1 || product.Key[0].Name != "ID" || len(description.Key) != 2 || description.Key[0].Name != "ProductID" || description.Key[1].Name != "LanguageKey" {
				return fmt.Errorf("incorrect fixture keys")
			}
			if !media.HasStream {
				return fmt.Errorf("MediaItem missing HasStream")
			}
			values := map[string]property{}
			for _, p := range product.Properties {
				values[p.Name] = p
			}
			for _, v := range []property{{Name: "ID", Type: "Edm.Guid", Nullable: "false"}, {Name: "Name", Type: "Edm.String", Nullable: "false", MaxLength: "100"}, {Name: "Description", Type: "Edm.String", Nullable: "true", MaxLength: "500"}, {Name: "Labels", Type: "Collection(Edm.String)", Nullable: "false"}, {Name: "Photo", Type: "Edm.Stream"}} {
				p, ok := values[v.Name]
				if !ok || p.Type != v.Type || (v.Nullable != "" && p.Nullable != v.Nullable) || (v.MaxLength != "" && p.MaxLength != v.MaxLength) {
					return fmt.Errorf("incorrect property %s: %+v", v.Name, p)
				}
			}
			foundComplex, foundEnum, foundSet, foundSingleton := false, false, false, false
			for _, complex := range schema.Complex {
				if complex.Name == "Dimensions" {
					for _, p := range complex.Properties {
						if p.Name == "Length" && p.Type == "Edm.Double" {
							foundComplex = true
						}
					}
				}
			}
			for _, enum := range schema.Enums {
				if enum.Name == "ProductStatus" && enum.IsFlags {
					for _, m := range enum.Members {
						if m.Name == "InStock" && m.Value == "1" {
							foundEnum = true
						}
					}
				}
			}
			for _, set := range schema.Container.Sets {
				if set.Name == "Products" && set.Type == "ComplianceService.Product" {
					for _, b := range set.Bindings {
						if b.Path == "Category" && b.Target == "Categories" {
							foundSet = true
						}
					}
				}
			}
			for _, singleton := range schema.Container.Singletons {
				if singleton.Name == "Company" && singleton.Type == "ComplianceService.CompanyInfo" {
					foundSingleton = true
				}
			}
			if !foundComplex || !foundEnum || !foundSet || !foundSingleton {
				return fmt.Errorf("missing required model fixture declaration")
			}
			return nil
		}
		return fmt.Errorf("missing reference schema")
	})
	suite.AddTest("xml_annotation_expressions", "XML CSDL collection, record and property path expressions use standard elements", func(ctx *TestContext) error {
		r, err := ctx.GET("/$metadata", max, Header{Key: "Accept", Value: "application/xml"})
		if err != nil {
			return err
		}
		if err = ctx.AssertStatusCode(r, 200); err != nil {
			return err
		}
		var doc struct {
			Schemas []struct {
				Annotations []struct {
					Target string `xml:"Target,attr"`
					Terms  []struct {
						Term       string `xml:"Term,attr"`
						Properties []struct {
							Name string `xml:"Property,attr"`
							Bool string `xml:"Bool,attr"`
						} `xml:"Record>PropertyValue"`
						Paths []string `xml:"Collection>PropertyPath"`
					} `xml:"Annotation"`
				} `xml:"Annotations"`
			} `xml:"DataServices>Schema"`
		}
		if err = xml.Unmarshal(r.Body, &doc); err != nil {
			return err
		}
		var read, concurrency bool
		for _, schema := range doc.Schemas {
			for _, group := range schema.Annotations {
				if group.Target != "ComplianceService.Container/Products" {
					continue
				}
				for _, term := range group.Terms {
					if term.Term == "Org.OData.Capabilities.V1.ReadRestrictions" {
						for _, p := range term.Properties {
							if p.Name == "Readable" && p.Bool == "true" {
								read = true
							}
						}
					}
					if term.Term == "Org.OData.Core.V1.OptimisticConcurrency" && len(term.Paths) == 1 && term.Paths[0] == "Version" {
						concurrency = true
					}
				}
			}
		}
		if !read || !concurrency {
			return fmt.Errorf("incorrect XML annotation record or collection")
		}
		return nil
	})
	suite.AddTest("xml_vocabulary_references", "XML vocabulary references include unique namespaces and URI values", func(ctx *TestContext) error {
		r, err := ctx.GET("/$metadata", max, Header{Key: "Accept", Value: "application/xml"})
		if err != nil {
			return err
		}
		if err = ctx.AssertStatusCode(r, 200); err != nil {
			return err
		}
		var doc struct {
			References []struct {
				URI      string `xml:"Uri,attr"`
				Includes []struct {
					Namespace string `xml:"Namespace,attr"`
					Alias     string `xml:"Alias,attr"`
				} `xml:"Include"`
			} `xml:"Reference"`
		}
		if err = xml.Unmarshal(r.Body, &doc); err != nil {
			return err
		}
		aliases := map[string]bool{}
		used := map[string]bool{}
		for _, ref := range doc.References {
			if ref.URI == "" {
				return fmt.Errorf("reference missing URI")
			}
			for _, inc := range ref.Includes {
				if inc.Namespace == "" {
					return fmt.Errorf("missing included namespace")
				}
				if inc.Alias != "" {
					if aliases[inc.Alias] {
						return fmt.Errorf("duplicate namespace alias %s", inc.Alias)
					}
					aliases[inc.Alias] = true
				}
				used[inc.Namespace] = true
			}
		}
		if !used["Org.OData.Core.V1"] || !used["Org.OData.Capabilities.V1"] {
			return fmt.Errorf("reference fixture lacks expected vocabulary references")
		}
		return nil
	})
	suite.AddTest("xml_operations_and_type_definitions", "XML CSDL imports, operation parameter and return types, and custom type definition", func(ctx *TestContext) error {
		r, err := ctx.GET("/$metadata", max, Header{Key: "Accept", Value: "application/xml"})
		if err != nil {
			return err
		}
		if err = ctx.AssertStatusCode(r, 200); err != nil {
			return err
		}
		type parameter struct {
			Name string `xml:"Name,attr"`
			Type string `xml:"Type,attr"`
		}
		type operation struct {
			Name    string      `xml:"Name,attr"`
			IsBound bool        `xml:"IsBound,attr"`
			Params  []parameter `xml:"Parameter"`
			Return  struct {
				Type string `xml:"Type,attr"`
			} `xml:"ReturnType"`
		}
		var doc struct {
			Schemas []struct {
				Namespace   string      `xml:"Namespace,attr"`
				Actions     []operation `xml:"Action"`
				Functions   []operation `xml:"Function"`
				Definitions []struct {
					Name       string `xml:"Name,attr"`
					Underlying string `xml:"UnderlyingType,attr"`
				} `xml:"TypeDefinition"`
				Container struct {
					Actions []struct {
						Name   string `xml:"Name,attr"`
						Action string `xml:"Action,attr"`
					} `xml:"ActionImport"`
					Functions []struct {
						Name     string `xml:"Name,attr"`
						Function string `xml:"Function,attr"`
					} `xml:"FunctionImport"`
				} `xml:"EntityContainer"`
			} `xml:"DataServices>Schema"`
		}
		if err = xml.Unmarshal(r.Body, &doc); err != nil {
			return err
		}
		a, f, ai, fi, td := false, false, false, false, false
		for _, schema := range doc.Schemas {
			if schema.Namespace != "ComplianceService" {
				continue
			}
			for _, op := range schema.Actions {
				if op.Name == "ApplyDiscount" && op.IsBound && len(op.Params) == 2 && op.Params[0].Type == "ComplianceService.Product" && op.Params[1].Name == "percentage" && op.Params[1].Type == "Edm.Double" && op.Return.Type == "ComplianceService.Product" {
					a = true
				}
			}
			for _, op := range schema.Functions {
				if op.Name == "GetTopProducts" && !op.IsBound && op.Return.Type == "Collection(ComplianceService.Product)" {
					f = true
				}
			}
			for _, imp := range schema.Container.Actions {
				if imp.Name == "ResetAllPrices" && imp.Action == "ComplianceService.ResetAllPrices" {
					ai = true
				}
			}
			for _, imp := range schema.Container.Functions {
				if imp.Name == "GetTopProducts" && imp.Function == "ComplianceService.GetTopProducts" {
					fi = true
				}
			}
			for _, definition := range schema.Definitions {
				if definition.Name == "ReleaseDateValue" && definition.Underlying == "Edm.Date" {
					td = true
				}
			}
		}
		if !a || !f || !ai || !fi || !td {
			return fmt.Errorf("incorrect operation, import or type-definition declaration")
		}
		return nil
	})
	if version == "4.0" {
		return suite
	}
	get := func(ctx *TestContext) (map[string]interface{}, error) {
		r, e := ctx.GET("/$metadata", max, Header{Key: "Accept", Value: "application/json"})
		if e != nil {
			return nil, e
		}
		if e = ctx.AssertStatusCode(r, 200); e != nil {
			return nil, e
		}
		var doc map[string]interface{}
		if e = ctx.GetJSON(r, &doc); e != nil {
			return nil, e
		}
		if doc["$Version"] != version {
			return nil, fmt.Errorf("metadata version %v, want %s", doc["$Version"], version)
		}
		schema, ok := doc["ComplianceService"].(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("missing reference schema")
		}
		return schema, nil
	}
	suite.AddTest("json_vocabulary_references", "JSON CSDL reference object contains expected vocabulary includes", func(ctx *TestContext) error {
		r, err := ctx.GET("/$metadata", max, Header{Key: "Accept", Value: "application/json"})
		if err != nil {
			return err
		}
		if err = ctx.AssertStatusCode(r, 200); err != nil {
			return err
		}
		var doc map[string]interface{}
		if err = ctx.GetJSON(r, &doc); err != nil {
			return err
		}
		refs, ok := doc["$Reference"].(map[string]interface{})
		if !ok {
			return fmt.Errorf("missing reference object")
		}
		used := map[string]bool{}
		aliases := map[string]bool{}
		for uri, value := range refs {
			if uri == "" {
				return fmt.Errorf("empty reference URI")
			}
			ref, ok := value.(map[string]interface{})
			if !ok {
				return fmt.Errorf("invalid reference")
			}
			includes, ok := ref["$Include"].([]interface{})
			if !ok {
				return fmt.Errorf("invalid include array")
			}
			for _, raw := range includes {
				inc, ok := raw.(map[string]interface{})
				if !ok {
					return fmt.Errorf("invalid include")
				}
				ns, ok := inc["$Namespace"].(string)
				if !ok || ns == "" {
					return fmt.Errorf("missing namespace")
				}
				if alias, ok := inc["$Alias"].(string); ok && alias != "" {
					if aliases[alias] {
						return fmt.Errorf("duplicate alias")
					}
					aliases[alias] = true
				}
				used[ns] = true
			}
		}
		if !used["Org.OData.Core.V1"] || !used["Org.OData.Capabilities.V1"] {
			return fmt.Errorf("missing vocabulary references")
		}
		return nil
	})
	suite.AddTest("json_model_fixture", "JSON CSDL has the same fixture keys, property facets, container binding and enum member", func(ctx *TestContext) error {
		schema, err := get(ctx)
		if err != nil {
			return err
		}
		product, ok := schema["Product"].(map[string]interface{})
		if !ok || product["$Kind"] != "EntityType" {
			return fmt.Errorf("missing Product")
		}
		desc, ok := schema["ProductDescription"].(map[string]interface{})
		if !ok {
			return fmt.Errorf("missing ProductDescription")
		}
		key, ok := product["$Key"].([]interface{})
		if !ok || len(key) != 1 || key[0] != "ID" {
			return fmt.Errorf("incorrect Product key")
		}
		key, ok = desc["$Key"].([]interface{})
		if !ok || len(key) != 2 || key[0] != "ProductID" || key[1] != "LanguageKey" {
			return fmt.Errorf("incorrect composite key")
		}
		for _, v := range []struct {
			name, typ            string
			nullable, collection bool
			length               float64
		}{
			{"ID", "Edm.Guid", false, false, 0}, {"Name", "Edm.String", false, false, 100}, {"Description", "Edm.String", true, false, 500}, {"Labels", "Edm.String", false, true, 0},
		} {
			p, ok := product[v.name].(map[string]interface{})
			if !ok || p["$Type"] != v.typ {
				return fmt.Errorf("invalid property %s", v.name)
			}
			nullable, _ := p["$Nullable"].(bool)
			collection, _ := p["$Collection"].(bool)
			if nullable != v.nullable || collection != v.collection || (v.length > 0 && p["$MaxLength"] != v.length) {
				return fmt.Errorf("incorrect property facets %s: %v", v.name, p)
			}
		}
		dimension, ok := schema["Dimensions"].(map[string]interface{})
		if !ok || dimension["$Kind"] != "ComplexType" {
			return fmt.Errorf("missing complex type")
		}
		length, ok := dimension["Length"].(map[string]interface{})
		if !ok || length["$Type"] != "Edm.Double" {
			return fmt.Errorf("incorrect complex type member")
		}
		enum, ok := schema["ProductStatus"].(map[string]interface{})
		if !ok || enum["$Kind"] != "EnumType" || enum["$IsFlags"] != true || enum["InStock"] != float64(1) {
			return fmt.Errorf("incorrect enum declaration")
		}
		container, ok := schema["Container"].(map[string]interface{})
		if !ok || container["$Kind"] != "EntityContainer" {
			return fmt.Errorf("missing container")
		}
		set, ok := container["Products"].(map[string]interface{})
		if !ok || set["$Collection"] != true || set["$Type"] != "ComplianceService.Product" {
			return fmt.Errorf("incorrect entity set")
		}
		binding, ok := set["$NavigationPropertyBinding"].(map[string]interface{})
		if !ok || binding["Category"] != "Categories" {
			return fmt.Errorf("incorrect navigation binding")
		}
		singleton, ok := container["Company"].(map[string]interface{})
		if !ok || singleton["$Type"] != "ComplianceService.CompanyInfo" || singleton["$Collection"] == true {
			return fmt.Errorf("incorrect singleton")
		}
		return nil
	})
	suite.AddTest("json_schema_version", "JSON CSDL advertises the same configured schema version as XML", func(ctx *TestContext) error {
		schema, err := get(ctx)
		if err != nil {
			return err
		}
		if schema["@Org.OData.Core.V1.SchemaVersion"] != "1.0" {
			return fmt.Errorf("JSON schema version annotation missing or incorrect")
		}
		return nil
	})
	suite.AddTest("json_referential_constraint", "JSON CSDL constraint is a dependent-property-to-principal-property object", func(ctx *TestContext) error {
		schema, e := get(ctx)
		if e != nil {
			return e
		}
		product, ok := schema["Product"].(map[string]interface{})
		if !ok {
			return fmt.Errorf("missing Product")
		}
		nav, ok := product["Category"].(map[string]interface{})
		if !ok {
			return fmt.Errorf("missing Category navigation")
		}
		constraints, ok := nav["$ReferentialConstraint"].(map[string]interface{})
		if !ok || len(constraints) != 1 || constraints["CategoryID"] != "ID" {
			return fmt.Errorf("invalid CSDL constraint: %v", nav["$ReferentialConstraint"])
		}
		category, ok := schema["Category"].(map[string]interface{})
		if !ok {
			return fmt.Errorf("missing Category")
		}
		products, ok := category["Products"].(map[string]interface{})
		if !ok {
			return fmt.Errorf("missing Products navigation")
		}
		if _, present := products["$ReferentialConstraint"]; present {
			return fmt.Errorf("collection navigation exposes invalid constraint")
		}
		return nil
	})
	suite.AddTest("json_annotation_expressions", "JSON CSDL records and collections use direct JSON values, property paths are strings", func(ctx *TestContext) error {
		schema, e := get(ctx)
		if e != nil {
			return e
		}
		var products map[string]interface{}
		for _, value := range schema {
			if c, ok := value.(map[string]interface{}); ok && c["$Kind"] == "EntityContainer" {
				products, _ = c["Products"].(map[string]interface{})
				break
			}
		}
		if products == nil {
			return fmt.Errorf("missing Products entity set")
		}
		record, ok := products["@Org.OData.Capabilities.V1.ReadRestrictions"].(map[string]interface{})
		if !ok || record["Readable"] != true {
			return fmt.Errorf("incorrect direct record expression: %v", products["@Org.OData.Capabilities.V1.ReadRestrictions"])
		}
		collection, ok := products["@Org.OData.Core.V1.OptimisticConcurrency"].([]interface{})
		if !ok || len(collection) != 1 || collection[0] != "Version" {
			return fmt.Errorf("incorrect collection/property path expression: %v", products["@Org.OData.Core.V1.OptimisticConcurrency"])
		}
		return nil
	})
	suite.AddTest("json_operation_and_stream_shapes", "JSON CSDL overload arrays, collection return descriptors, named and media stream types", func(ctx *TestContext) error {
		schema, err := get(ctx)
		if err != nil {
			return err
		}
		for _, name := range []string{"ApplyDiscount", "GetTotalPrice", "GetTopProducts"} {
			overloads, ok := schema[name].([]interface{})
			if !ok || len(overloads) == 0 {
				return fmt.Errorf("%s is not an operation overload array", name)
			}
			for _, raw := range overloads {
				def, ok := raw.(map[string]interface{})
				if !ok {
					return fmt.Errorf("invalid overload %s", name)
				}
				if name == "GetTopProducts" {
					ret, ok := def["$ReturnType"].(map[string]interface{})
					if !ok || ret["$Type"] != "ComplianceService.Product" || ret["$Collection"] != true {
						return fmt.Errorf("invalid collection return type: %v", ret)
					}
				}
			}
		}
		media, ok := schema["MediaItem"].(map[string]interface{})
		if !ok || media["$HasStream"] != true {
			return fmt.Errorf("media entity missing $HasStream")
		}
		product, ok := schema["Product"].(map[string]interface{})
		if !ok {
			return fmt.Errorf("missing Product")
		}
		photo, ok := product["Photo"].(map[string]interface{})
		if !ok || photo["$Type"] != "Edm.Stream" {
			return fmt.Errorf("named stream declared as %v", photo)
		}
		return nil
	})
	suite.AddTest("json_operations_and_type_definitions", "JSON CSDL declares action/function imports, parameter binding and custom type definitions", func(ctx *TestContext) error {
		schema, err := get(ctx)
		if err != nil {
			return err
		}
		container, ok := schema["Container"].(map[string]interface{})
		if !ok {
			return fmt.Errorf("missing container")
		}
		for _, v := range []struct{ name, key, reference string }{{"ResetAllPrices", "$Action", "ComplianceService.ResetAllPrices"}, {"GetTopProducts", "$Function", "ComplianceService.GetTopProducts"}} {
			imp, ok := container[v.name].(map[string]interface{})
			if !ok || imp[v.key] != v.reference {
				return fmt.Errorf("incorrect import %s", v.name)
			}
		}
		defs, ok := schema["ApplyDiscount"].([]interface{})
		if !ok || len(defs) != 1 {
			return fmt.Errorf("missing action overload")
		}
		def, ok := defs[0].(map[string]interface{})
		if !ok || def["$Kind"] != "Action" || def["$IsBound"] != true {
			return fmt.Errorf("incorrect action binding")
		}
		ps, ok := def["$Parameter"].([]interface{})
		if !ok || len(ps) != 2 {
			return fmt.Errorf("incorrect parameter list")
		}
		binding, ok := ps[0].(map[string]interface{})
		if !ok || binding["$Type"] != "ComplianceService.Product" {
			return fmt.Errorf("missing correct binding parameter")
		}
		param, ok := ps[1].(map[string]interface{})
		if !ok || param["$Name"] != "percentage" || param["$Type"] != "Edm.Double" {
			return fmt.Errorf("incorrect action parameter")
		}
		ret, ok := def["$ReturnType"].(map[string]interface{})
		if !ok || ret["$Type"] != "ComplianceService.Product" {
			return fmt.Errorf("incorrect action return type")
		}
		td, ok := schema["ReleaseDateValue"].(map[string]interface{})
		if !ok || td["$Kind"] != "TypeDefinition" || td["$UnderlyingType"] != "Edm.Date" {
			return fmt.Errorf("incorrect custom type definition")
		}
		return nil
	})
	return suite
}
