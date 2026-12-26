package framework

import (
	"fmt"
	"net/url"
	"strings"
)

// CheckMinimalCreateResponse exercises Protocol §§9.1.2, 9.1.4 and Create Entity.
// Honoring return=minimal is optional; a bodyless 201 is never a valid outcome.
func CheckMinimalCreateResponse(ctx *TestContext, version string) error {
	max := Header{Key: "OData-MaxVersion", Value: version}
	requestVersion := Header{Key: "OData-Version", Value: version}
	categories, err := ctx.GET("/Categories?$top=1&$select=ID", max)
	if err != nil {
		return err
	}
	if err := ctx.AssertStatusCode(categories, 200); err != nil {
		return err
	}
	items, err := ctx.ParseEntityCollection(categories)
	if err != nil || len(items) != 1 || items[0]["ID"] == nil {
		return fmt.Errorf("reference fixture must contain a category: %v", err)
	}
	name := "Minimal Create Response " + version
	payload := map[string]interface{}{"Name": name, "Price": 15.0, "CategoryID": items[0]["ID"], "Status": 1}
	resp, err := ctx.POST("/Products", payload, max, requestVersion, Header{Key: "Prefer", Value: "return=minimal"})
	if err != nil {
		return err
	}
	if err := ctx.AssertHeader(resp, "OData-Version", version); err != nil {
		return err
	}
	var representation map[string]interface{}
	switch resp.StatusCode {
	case 201:
		if strings.EqualFold(strings.TrimSpace(resp.Headers.Get("Preference-Applied")), "return=minimal") {
			return fmt.Errorf("201 cannot acknowledge return=minimal")
		}
		if err := ctx.GetJSON(resp, &representation); err != nil {
			return fmt.Errorf("201 must contain the created resource: %w", err)
		}
		if representation["ID"] == nil {
			return fmt.Errorf("201 must contain the created entity ID")
		}
	case 204:
		if len(resp.Body) != 0 {
			return fmt.Errorf("204 must not contain a body")
		}
		if resp.Headers.Get("ETag") != "" {
			return fmt.Errorf("204 create with server-generated key must not contain ETag")
		}
		if resp.Headers.Get("OData-EntityId") == "" {
			return fmt.Errorf("204 create must include OData-EntityId")
		}
	default:
		return fmt.Errorf("create with return=minimal: expected 201 with resource or 204, got %d", resp.StatusCode)
	}
	if resp.Headers.Get("Location") == "" {
		return fmt.Errorf("create response must include Location")
	}
	read, err := ctx.GET("/Products?$filter="+url.QueryEscape("Name eq '"+name+"'"), max)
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
	want := products[0]
	if want["ID"] == nil || want["Name"] != name || want["Price"] != 15.0 {
		return fmt.Errorf("created fixture differs from submitted data")
	}
	if representation != nil {
		for _, field := range []string{"ID", "Name", "Price", "CategoryID"} {
			if representation[field] != want[field] {
				return fmt.Errorf("201 representation mismatch for %s", field)
			}
		}
	}
	if id := resp.Headers.Get("OData-EntityId"); id != "" {
		resolved, err := ctx.GET("/$entity?$id="+url.QueryEscape(id), max)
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
		if entity["ID"] != want["ID"] || entity["Name"] != name {
			return fmt.Errorf("OData-EntityId identifies a different resource")
		}
	}
	return nil
}

// RegisterMediaCreateResponse checks that binary creation returns the entity,
// not the media stream, unless the service honors return=minimal.
func RegisterMediaCreateResponse(suite *TestSuite, version string) {
	suite.AddTestWithCapabilities("Media create returns its created resource", "201 contains the media entity and 204 is empty", []RequiredCapability{Require(CapInsert, "MediaItems")}, func(ctx *TestContext) error {
		max := Header{Key: "OData-MaxVersion", Value: version}
		v := Header{Key: "OData-Version", Value: version}
		for _, minimal := range []bool{false, true} {
			headers := []Header{max, v, {Key: "Accept", Value: "application/json"}}
			if minimal {
				headers = append(headers, Header{Key: "Prefer", Value: "return=minimal"})
			}
			content := []byte("OData media fixture " + version)
			resp, err := ctx.POSTRaw("/MediaItems", content, "application/octet-stream", headers...)
			if err != nil {
				return err
			}
			var body map[string]interface{}
			if resp.StatusCode == 204 && minimal {
				if len(resp.Body) != 0 || resp.Headers.Get("OData-EntityId") == "" {
					return fmt.Errorf("204 media create requires empty body and entity ID")
				}
			} else if resp.StatusCode == 201 {
				if err := ctx.GetJSON(resp, &body); err != nil {
					return fmt.Errorf("201 media create must contain the entity: %w", err)
				}
				if body["ID"] == nil {
					return fmt.Errorf("201 media create missing ID")
				}
			} else {
				return fmt.Errorf("media create returned %d", resp.StatusCode)
			}
			location := resp.Headers.Get("Location")
			if location == "" {
				return fmt.Errorf("missing media Location")
			}
			// Resolve the returned ID using the same OData service, not an arbitrary URL.
			id := resp.Headers.Get("OData-EntityId")
			if id == "" {
				id = location
			}
			read, err := ctx.GET("/$entity?$id="+url.QueryEscape(id), max)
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
			key, ok := entity["ID"].(string)
			if !ok || key == "" {
				return fmt.Errorf("missing persisted media ID")
			}
			if body != nil && body["ID"] != key {
				return fmt.Errorf("201 body identifies wrong media entity")
			}
			stream, err := ctx.GET("/MediaItems("+key+")/$value", max)
			if err != nil {
				return err
			}
			if err := ctx.AssertStatusCode(stream, 200); err != nil {
				return err
			}
			if string(stream.Body) != string(content) {
				return fmt.Errorf("created media stream differs from the submitted bytes")
			}
		}
		return nil
	})
}

// RegisterNullPropertyResponse verifies an explicitly null single-valued
// structural property and the raw-value contrast with a non-null pointer.
func RegisterNullPropertyResponse(suite *TestSuite, version string) {
	suite.AddTestWithCapabilities("Null individual property has no response content", "A known null property and its raw value return 204; non-null values return their actual value", []RequiredCapability{Require(CapInsert, "Products"), Require(CapUpdate, "Products")}, func(ctx *TestContext) error {
		max := Header{Key: "OData-MaxVersion", Value: version}
		v := Header{Key: "OData-Version", Value: version}
		cat, err := ctx.GET("/Categories?$top=1&$select=ID", max)
		if err != nil {
			return err
		}
		if err := ctx.AssertStatusCode(cat, 200); err != nil {
			return err
		}
		items, err := ctx.ParseEntityCollection(cat)
		if err != nil || len(items) != 1 || items[0]["ID"] == nil {
			return fmt.Errorf("reference fixture must contain a category: %v", err)
		}
		payload := map[string]interface{}{"Name": "Null property response " + version, "Price": 15.0, "CategoryID": items[0]["ID"], "Status": 1, "Description": nil}
		created, err := ctx.POST("/Products", payload, max, v)
		if err != nil {
			return err
		}
		if err := ctx.AssertStatusCode(created, 201); err != nil {
			return err
		}
		var original map[string]interface{}
		if err := ctx.GetJSON(created, &original); err != nil {
			return err
		}
		id, ok := original["ID"].(string)
		if !ok || id == "" {
			return fmt.Errorf("missing fixture ID")
		}
		entityPath := "/Products(" + id + ")"
		current, err := ctx.GET(entityPath, max)
		if err != nil {
			return err
		}
		if err := ctx.AssertStatusCode(current, 200); err != nil {
			return err
		}
		var entity map[string]interface{}
		if err := ctx.GetJSON(current, &entity); err != nil {
			return err
		}
		if value, ok := entity["Description"]; !ok || value != nil {
			return fmt.Errorf("fixture must have a null Description")
		}
		propertyPath := entityPath + "/Description"
		for _, suffix := range []string{"", "/$value"} {
			result, err := ctx.GET(propertyPath+suffix, max)
			if err != nil {
				return err
			}
			if err := ctx.AssertStatusCode(result, 204); err != nil {
				return err
			}
			if len(result.Body) != 0 {
				return fmt.Errorf("null property response must have an empty body")
			}
		}
		updated, err := ctx.PATCH(entityPath, map[string]interface{}{"Description": "A known value"}, max, v)
		if err != nil {
			return err
		}
		if updated.StatusCode != 204 && updated.StatusCode != 200 {
			return fmt.Errorf("fixture update returned %d", updated.StatusCode)
		}
		result, err := ctx.GET(propertyPath, max)
		if err != nil {
			return err
		}
		if err := ctx.AssertStatusCode(result, 200); err != nil {
			return err
		}
		var property map[string]interface{}
		if err := ctx.GetJSON(result, &property); err != nil {
			return err
		}
		if property["value"] != "A known value" {
			return fmt.Errorf("wrong non-null property value")
		}
		raw, err := ctx.GET(propertyPath+"/$value", max)
		if err != nil {
			return err
		}
		if err := ctx.AssertStatusCode(raw, 200); err != nil {
			return err
		}
		if string(raw.Body) != "A known value" {
			return fmt.Errorf("wrong non-null raw property value")
		}
		return nil
	})
}
