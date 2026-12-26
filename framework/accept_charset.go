package framework

import (
	"fmt"
	"mime"
	"net/url"
	"strings"
)

// RegisterAcceptCharsetTests exercises the same normative §8.2.1 cases in
// each protocol edition, with an explicit response version and known data.
func RegisterAcceptCharsetTests(suite *TestSuite, version string) {
	max := Header{Key: "OData-MaxVersion", Value: version}
	path := "/Products?$top=1"
	suite.AddTest("Accept-Charset overrides Accept charset",
		"Accept-Charset UTF-8 overrides an incompatible charset parameter in Accept", func(ctx *TestContext) error {
			resp, err := ctx.GET(path, max,
				Header{Key: "Accept", Value: "application/json;charset=iso-8859-1"},
				Header{Key: "Accept-Charset", Value: "utf-8"})
			if err != nil {
				return err
			}
			if err := ctx.AssertStatusCode(resp, 200); err != nil {
				return err
			}
			if err := ctx.AssertHeader(resp, "OData-Version", version); err != nil {
				return err
			}
			media, params, err := mime.ParseMediaType(resp.Headers.Get("Content-Type"))
			if err != nil || media != "application/json" {
				return fmt.Errorf("expected JSON, got %q", resp.Headers.Get("Content-Type"))
			}
			if charset := params["charset"]; charset != "" && !strings.EqualFold(charset, "utf-8") {
				return fmt.Errorf("incorrect response charset %q", charset)
			}
			items, err := ctx.ParseEntityCollection(resp)
			if err != nil || len(items) != 1 || items[0]["ID"] == nil {
				return fmt.Errorf("expected one fixture entity: %v", err)
			}
			return nil
		})
	suite.AddTest("Accept-Charset exclusion overrides Accept charset",
		"An explicit zero quality for every charset cannot silently return an unacceptable representation", func(ctx *TestContext) error {
			resp, err := ctx.GET(path, max,
				Header{Key: "Accept", Value: "application/json;charset=utf-8"},
				Header{Key: "Accept-Charset", Value: "utf-8;q=0, *;q=0"})
			if err != nil {
				return err
			}
			return ctx.AssertStatusCode(resp, 406)
		})
	suite.AddTest("Atom must not add an unsolicited charset",
		"Optional Atom representation must omit charset when Accept did not include one", func(ctx *TestContext) error {
			resp, err := ctx.GET(path, max, Header{Key: "Accept", Value: "application/atom+xml"})
			if err != nil {
				return err
			}
			if resp.StatusCode == 406 {
				return ctx.Skip("Atom representation unsupported")
			}
			if err := ctx.AssertStatusCode(resp, 200); err != nil {
				return err
			}
			if err := ctx.AssertHeader(resp, "OData-Version", version); err != nil {
				return err
			}
			media, params, err := mime.ParseMediaType(resp.Headers.Get("Content-Type"))
			if err != nil || media != "application/atom+xml" {
				return fmt.Errorf("expected Atom, got %q", resp.Headers.Get("Content-Type"))
			}
			if _, present := params["charset"]; present {
				return fmt.Errorf("response includes a charset parameter not requested in Accept")
			}
			return nil
		})
	suite.AddTestWithCapabilities("Unacceptable response charset rejects entity writes before mutation",
		"Create and update with return=representation and no acceptable charset fail without changing fixture data",
		[]RequiredCapability{Require(CapInsert, "Products"), Require(CapUpdate, "Products")}, func(ctx *TestContext) error {
			return checkRejectedRepresentationWrites(ctx, version, "charset", []Header{
				{Key: "Accept", Value: "application/json;charset=utf-8"},
				{Key: "Accept-Charset", Value: "utf-8;q=0,*;q=0"},
			})
		})
}

func RegisterResponseFormatRejection(suite *TestSuite, version string) {
	suite.AddTestWithCapabilities("Unacceptable response format rejects entity writes before mutation",
		"Create, PATCH and PUT requiring an unacceptable representation must not modify data",
		[]RequiredCapability{Require(CapInsert, "Products"), Require(CapUpdate, "Products")}, func(ctx *TestContext) error {
			return checkRejectedRepresentationWrites(ctx, version, "format", []Header{{Key: "Accept", Value: "application/x-odata-unsupported-fixture"}})
		})
}

func checkRejectedRepresentationWrites(ctx *TestContext, version, reason string, negotiation []Header) error {
	max := Header{Key: "OData-MaxVersion", Value: version}
	versionHeader := Header{Key: "OData-Version", Value: version}
	denied := append([]Header{max, versionHeader, {Key: "Prefer", Value: "return=representation"}}, negotiation...)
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
	name := "Rejected " + reason + " create " + version
	payload := map[string]interface{}{"Name": name, "Price": 15.0, "CategoryID": items[0]["ID"], "Status": 1}
	created, err := ctx.POST("/Products", payload, denied...)
	if err != nil {
		return err
	}
	if err := ctx.AssertStatusCode(created, 406); err != nil {
		return err
	}
	query := "/Products?$filter=" + url.QueryEscape("Name eq '"+name+"'")
	read, err := ctx.GET(query, max)
	if err != nil {
		return err
	}
	if err := ctx.AssertStatusCode(read, 200); err != nil {
		return err
	}
	products, err := ctx.ParseEntityCollection(read)
	if err != nil || len(products) != 0 {
		return fmt.Errorf("rejected create changed persisted data: %v", err)
	}
	// Use a disposable product for the update, not a seeded entity
	// with dependent navigation data.
	payload["Name"] = "Rejected " + reason + " update fixture " + version
	valid, err := ctx.POST("/Products", payload, max, versionHeader)
	if err != nil {
		return err
	}
	if err := ctx.AssertStatusCode(valid, 201); err != nil {
		return err
	}
	var original map[string]interface{}
	if err := ctx.GetJSON(valid, &original); err != nil {
		return err
	}
	id, ok := original["ID"].(string)
	if !ok || id == "" {
		return fmt.Errorf("fixture create missing GUID")
	}
	entityPath := fmt.Sprintf("/Products(%s)", id)
	for _, fullReplace := range []bool{false, true} {
		var rejected *HTTPResponse
		if fullReplace {
			payload["Name"] = "This put must not happen"
			rejected, err = ctx.PUT(entityPath, payload, denied...)
		} else {
			rejected, err = ctx.PATCH(entityPath, map[string]interface{}{"Name": "This patch must not happen"}, denied...)
		}
		if err != nil {
			return err
		}
		if err := ctx.AssertStatusCode(rejected, 406); err != nil {
			return err
		}
		read, err := ctx.GET(entityPath, max)
		if err != nil {
			return err
		}
		if err := ctx.AssertStatusCode(read, 200); err != nil {
			return err
		}
		var after map[string]interface{}
		if err := ctx.GetJSON(read, &after); err != nil {
			return err
		}
		for _, field := range []string{"Name", "Price", "Version", "CategoryID"} {
			if after[field] != original[field] {
				return fmt.Errorf("rejected write modified %s", field)
			}
		}
	}
	return nil
}
