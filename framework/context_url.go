package framework

import (
	"fmt"
	"net/url"
	"strings"
)

// ContextURLTests exercises common Protocol §10 templates under an explicit
// response version. Fixtures use ordinary, non-contained navigation bindings.
func ContextURLTests(version, spec, group string) *TestSuite {
	suite := NewTestSuite("10 Context URL "+group+" ("+version+")", "Validate the metadata resource and the response-specific fragment.", spec)
	headers := []Header{{Key: "OData-MaxVersion", Value: version}, {Key: "Accept", Value: "application/json;odata.metadata=minimal"}}
	read := func(ctx *TestContext, path string, fragments ...string) (map[string]interface{}, error) {
		resp, err := ctx.GET(path, headers...)
		if err != nil {
			return nil, err
		}
		if err = ctx.AssertStatusCode(resp, 200); err != nil {
			return nil, err
		}
		if err = ctx.AssertHeader(resp, "OData-Version", version); err != nil {
			return nil, err
		}
		var body map[string]interface{}
		if err = ctx.GetJSON(resp, &body); err != nil {
			return nil, err
		}
		if err := assertContextFragment(ctx, version, path, body, fragments...); err != nil {
			return nil, err
		}
		return body, nil
	}

	product := func(ctx *TestContext) (map[string]interface{}, error) {
		b, err := read(ctx, "/Products?$top=1", "Products")
		if err != nil {
			return nil, err
		}
		items, ok := b["value"].([]interface{})
		if !ok || len(items) != 1 {
			return nil, fmt.Errorf("expected a seeded product")
		}
		item, ok := items[0].(map[string]interface{})
		if !ok || item["ID"] == nil || item["CategoryID"] == nil {
			return nil, fmt.Errorf("seeded product lacks ID or CategoryID")
		}
		return item, nil
	}
	entityPath := func(p map[string]interface{}) string { return fmt.Sprintf("/Products(%v)", p["ID"]) }
	addCase := func(caseGroup, id, description string, fn func(*TestContext) error) {
		if group == caseGroup {
			suite.AddTest(id, description, fn)
		}
	}
	add := func(id, description string, fn func(*TestContext) error) { addCase("core", id, description, fn) }
	add("service_document", "Service document context identifies metadata without a fragment", func(ctx *TestContext) error { _, err := read(ctx, "/", ""); return err })
	add("collection", "Entity collection context identifies its entity set", func(ctx *TestContext) error { _, err := product(ctx); return err })
	add("entity", "Individual entity context omits the key and includes /$entity", func(ctx *TestContext) error {
		p, err := product(ctx)
		if err != nil {
			return err
		}
		b, err := read(ctx, entityPath(p), "Products/$entity")
		if err == nil && b["ID"] != p["ID"] {
			return fmt.Errorf("wrong entity")
		}
		return err
	})
	add("singleton", "Singleton context does not include /$entity", func(ctx *TestContext) error { _, err := read(ctx, "/Company", "Company"); return err })
	add("projected_collection", "Projected collection context lists selected properties", func(ctx *TestContext) error {
		_, err := read(ctx, "/Products?$select=Name&$top=1", "Products(Name)")
		return err
	})
	add("projected_entity", "Projected entity and singleton context use their respective templates", func(ctx *TestContext) error {
		p, err := product(ctx)
		if err != nil {
			return err
		}
		if _, err = read(ctx, entityPath(p)+"?$select=Name", "Products(Name)/$entity"); err != nil {
			return err
		}
		_, err = read(ctx, "/Company?$select=Name", "Company(Name)")
		return err
	})
	add("expanded_collection", "Nested selection and unrestricted expansion use version-specific fragments", func(ctx *TestContext) error {
		body, err := read(ctx, "/Products?$select=Name&$expand=Category($select=Name)&$top=1", "Products(Name,Category(Name))", "Products(Category(Name),Name)")
		if err != nil {
			return err
		}
		rows, ok := body["value"].([]interface{})
		if !ok || len(rows) != 1 {
			return fmt.Errorf("expected a seeded expanded product")
		}
		row, ok := rows[0].(map[string]interface{})
		if !ok {
			return fmt.Errorf("expanded product is not an object")
		}
		category, ok := row["Category"].(map[string]interface{})
		if !ok || category["Name"] == nil {
			return fmt.Errorf("expanded Category.Name missing")
		}
		// An explicitly selected navigation property is listed even when expanded.
		selected := []string{"Products(Name,Category)", "Products(Category,Name)"}
		if version != "4.0" {
			selected = []string{"Products(Name,Category,Category())", "Products(Name,Category(),Category)", "Products(Category,Name,Category())", "Products(Category,Category(),Name)", "Products(Category(),Name,Category)", "Products(Category(),Category,Name)"}
		}
		if _, err = read(ctx, "/Products?$select=Name,Category&$expand=Category&$top=1", selected...); err != nil {
			return err
		}
		want := "Products"
		if version != "4.0" {
			want = "Products(Category())"
		}
		_, err = read(ctx, "/Products?$expand=Category&$top=1", want)
		return err
	})
	add("expanded_entity", "Expanded individual entity uses nested selection and version-specific fragments", func(ctx *TestContext) error {
		p, err := product(ctx)
		if err != nil {
			return err
		}
		if _, err = read(ctx, entityPath(p)+"?$select=Name&$expand=Category($select=Name)", "Products(Name,Category(Name))/$entity", "Products(Category(Name),Name)/$entity"); err != nil {
			return err
		}
		want := "Products/$entity"
		if version != "4.0" {
			want = "Products(Category())/$entity"
		}
		_, err = read(ctx, entityPath(p)+"?$expand=Category", want)
		return err
	})
	add("bound_navigation_collection", "Collection reached through a non-contained binding identifies the target entity set", func(ctx *TestContext) error {
		p, err := product(ctx)
		if err != nil {
			return err
		}
		_, err = read(ctx, fmt.Sprintf("/Categories(%v)/Products", p["CategoryID"]), "Products")
		return err
	})
	add("bound_navigation_entity", "Single navigation and keyed navigation member identify the target entity set", func(ctx *TestContext) error {
		p, err := product(ctx)
		if err != nil {
			return err
		}
		b, err := read(ctx, entityPath(p)+"/Category", "Categories/$entity")
		if err != nil {
			return err
		}
		if b["ID"] != p["CategoryID"] {
			return fmt.Errorf("wrong category")
		}
		b, err = read(ctx, fmt.Sprintf("/Categories(%v)/Products(%v)", p["CategoryID"], p["ID"]), "Products/$entity")
		if err == nil && b["ID"] != p["ID"] {
			return fmt.Errorf("wrong product")
		}
		return err
	})
	add("reference_collection", "Collection of references uses Collection($ref)", func(ctx *TestContext) error {
		p, err := product(ctx)
		if err != nil {
			return err
		}
		_, err = read(ctx, fmt.Sprintf("/Categories(%v)/Products/$ref", p["CategoryID"]), "Collection($ref)")
		return err
	})
	add("reference_entity", "Single reference uses $ref", func(ctx *TestContext) error {
		p, err := product(ctx)
		if err != nil {
			return err
		}
		_, err = read(ctx, entityPath(p)+"/Category/$ref", "$ref")
		return err
	})
	add("property", "Property context identifies canonical entity and property (or permitted type)", func(ctx *TestContext) error {
		p, err := product(ctx)
		if err != nil {
			return err
		}
		want := strings.TrimPrefix(entityPath(p), "/") + "/Name"
		fragments := []string{want}
		if version != "4.0" {
			fragments = append(fragments, "Edm.String")
		}
		b, err := read(ctx, entityPath(p)+"/Name", fragments...)
		if err == nil && b["value"] != p["Name"] {
			return fmt.Errorf("wrong property value")
		}
		return err
	})
	add("primitive_operation", "Primitive operation result context identifies its declared return type", func(ctx *TestContext) error {
		p, err := product(ctx)
		if err != nil {
			return err
		}
		b, err := read(ctx, entityPath(p)+"/GetTotalPrice(taxRate=0)", "Edm.Double")
		if err == nil && b["value"] != p["Price"] {
			return fmt.Errorf("wrong operation result: %v", b["value"])
		}
		return err
	})
	addCase("delta", "delta", "Delta response identifies the defining entity set", func(ctx *TestContext) error {
		resp, err := ctx.GET("/Products", append(append([]Header(nil), headers...), Header{Key: "Prefer", Value: "odata.track-changes"})...)
		if err != nil {
			return err
		}
		if err = ctx.AssertStatusCode(resp, 200); err != nil {
			return err
		}
		var body map[string]interface{}
		if err = ctx.GetJSON(resp, &body); err != nil {
			return err
		}
		link, _ := body["@odata.deltaLink"].(string)
		if version != "4.0" && link == "" {
			link, _ = body["@deltaLink"].(string)
		}
		if link == "" {
			return ctx.Skip("service did not provide an optional delta link")
		}
		base, err := url.Parse(strings.TrimRight(ctx.ServerURL(), "/") + "/")
		if err != nil {
			return err
		}
		u, err := url.Parse(link)
		if err != nil {
			return err
		}
		u = base.ResolveReference(u)
		if u.Scheme != base.Scheme || u.Host != base.Host || !strings.HasPrefix(u.Path, base.Path) {
			return fmt.Errorf("delta link outside reference service")
		}
		path := "/" + strings.TrimPrefix(u.Path, base.Path)
		if u.RawQuery != "" {
			path += "?" + u.RawQuery
		}
		_, err = read(ctx, path, "Products/$delta")
		return err
	})
	addCase("virtual", "all", "Virtual all collection identifies each canonical member", func(ctx *TestContext) error {
		p, err := product(ctx)
		if err != nil {
			return err
		}
		resp, err := ctx.GET("/$all", headers...)
		if err != nil {
			return err
		}
		if resp.StatusCode == 404 || resp.StatusCode == 501 {
			return ctx.Skip("optional $all not implemented")
		}
		if err = ctx.AssertStatusCode(resp, 200); err != nil {
			return err
		}
		if err = ctx.AssertHeader(resp, "OData-Version", version); err != nil {
			return err
		}
		var body map[string]interface{}
		if err = ctx.GetJSON(resp, &body); err != nil {
			return err
		}
		if err = assertContextFragment(ctx, version, "/$all", body, "Collection(Edm.EntityType)"); err != nil {
			return err
		}
		values, ok := body["value"].([]interface{})
		if !ok || len(values) == 0 {
			return fmt.Errorf("$all has no entities")
		}
		foundProduct, foundCategory, foundCompany := false, false, false
		valid := []string{"Products/$entity", "Categories/$entity", "ProductDescriptions/$entity", "MediaItems/$entity", "ReadOnlyItems/$entity", "DecimalSamples/$entity", "HierarchyNodes/$entity", "Company"}
		for _, raw := range values {
			item, ok := raw.(map[string]interface{})
			if !ok {
				return fmt.Errorf("$all item is not an entity")
			}
			if err = assertContextFragment(ctx, version, "/$all", item, valid...); err != nil {
				return err
			}
			if item["ID"] == p["ID"] && item["Price"] == p["Price"] {
				if err = assertContextFragment(ctx, version, "/$all", item, "Products/$entity"); err != nil {
					return err
				}
				foundProduct = true
			}
			if item["ID"] == p["CategoryID"] {
				if err = assertContextFragment(ctx, version, "/$all", item, "Categories/$entity"); err != nil {
					return err
				}
				foundCategory = true
			}
			if assertContextFragment(ctx, version, "/$all", item, "Company") == nil {
				foundCompany = true
			}
		}
		if !foundProduct || !foundCategory || !foundCompany {
			return fmt.Errorf("$all missing the known product, category or singleton")
		}
		return nil
	})
	addCase("virtual", "crossjoin", "Crossjoin context identifies abstract complex collection, not individual rows", func(ctx *TestContext) error {
		path := "/$crossjoin(Products,Categories)?$top=1"
		resp, err := ctx.GET(path, headers...)
		if err != nil {
			return err
		}
		if resp.StatusCode == 404 || resp.StatusCode == 501 {
			return ctx.Skip("optional crossjoin not implemented")
		}
		if err = ctx.AssertStatusCode(resp, 200); err != nil {
			return err
		}
		if err = ctx.AssertHeader(resp, "OData-Version", version); err != nil {
			return err
		}
		var body map[string]interface{}
		if err = ctx.GetJSON(resp, &body); err != nil {
			return err
		}
		if err = assertContextFragment(ctx, version, path, body, "Collection(Edm.ComplexType)"); err != nil {
			return err
		}
		values, ok := body["value"].([]interface{})
		if !ok || len(values) != 1 {
			return fmt.Errorf("expected one crossjoin row")
		}
		item, ok := values[0].(map[string]interface{})
		if !ok {
			return fmt.Errorf("crossjoin row is not an object")
		}
		if item["@odata.context"] != nil || item["@context"] != nil {
			return fmt.Errorf("crossjoin row must not have a context URL")
		}
		return nil
	})
	return suite
}

// assertContextFragment resolves relative URLs without dereferencing any
// server-supplied link. Fragments are compared as decoded URI components.
func assertContextFragment(ctx *TestContext, version, path string, body map[string]interface{}, fragments ...string) error {
	raw, _ := body["@odata.context"].(string)
	if version != "4.0" && raw == "" {
		raw, _ = body["@context"].(string)
	}
	if raw == "" {
		return fmt.Errorf("%s: missing context URL", path)
	}
	base, err := url.Parse(strings.TrimRight(ctx.ServerURL(), "/") + path)
	if err != nil {
		return err
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return err
	}
	resolved := base.ResolveReference(parsed)
	meta, err := url.Parse(strings.TrimRight(ctx.ServerURL(), "/") + "/$metadata")
	if err != nil {
		return err
	}
	fragment := resolved.Fragment
	resolved.Fragment = ""
	resolved.RawFragment = ""
	if resolved.String() != meta.String() {
		return fmt.Errorf("%s: context metadata URL %s, expected %s", path, resolved, meta)
	}
	for _, want := range fragments {
		if fragment == want {
			return nil
		}
	}
	return fmt.Errorf("%s: context fragment %q, want one of %q", path, fragment, fragments)
}
