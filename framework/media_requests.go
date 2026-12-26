package framework

import (
	"fmt"
	"mime"
	"net/url"
)

// MediaRequestTests verifies the bytes and MIME type of the fixed reference
// media fixtures and negotiation of their available representations.
func MediaRequestTests(version, spec string) *TestSuite {
	suite := NewTestSuite("Media entity streams ("+version+")", "Read exact media stream bytes and apply media negotiation.", spec)
	headers := func(accept string) []Header {
		return []Header{{Key: "OData-MaxVersion", Value: version}, {Key: "Accept", Value: accept}}
	}
	fixturePath := func(ctx *TestContext, set, name string) (string, error) {
		resp, err := ctx.GET("/"+set+"?"+url.Values{"$filter": {"Name eq '" + name + "'"}}.Encode(), headers("application/json")...)
		if err != nil {
			return "", err
		}
		if err := ctx.AssertStatusCode(resp, 200); err != nil {
			return "", err
		}
		rows, err := ctx.ParseEntityCollection(resp)
		if err != nil {
			return "", err
		}
		if len(rows) != 1 || rows[0]["ID"] == nil || rows[0]["Name"] != name {
			return "", fmt.Errorf("expected exactly one %s fixture, got %v", name, rows)
		}
		return fmt.Sprintf("/%s(%v)/$value", set, rows[0]["ID"]), nil
	}
	check := func(ctx *TestContext, path, accept, media, content string) error {
		resp, err := ctx.GET(path, headers(accept)...)
		if err != nil {
			return err
		}
		if err := ctx.AssertStatusCode(resp, 200); err != nil {
			return err
		}
		if err := ctx.AssertHeader(resp, "OData-Version", version); err != nil {
			return err
		}
		mt, params, err := mime.ParseMediaType(resp.Headers.Get("Content-Type"))
		if err != nil || mt != media || len(params) != 0 {
			return fmt.Errorf("unexpected Content-Type %q, want %s", resp.Headers.Get("Content-Type"), media)
		}
		if string(resp.Body) != content {
			return fmt.Errorf("raw stream content %q, want %q", resp.Body, content)
		}
		return nil
	}
	suite.AddTest("raw_image", "Sample image returns exact stored octets and MIME type", func(ctx *TestContext) error {
		path, err := fixturePath(ctx, "MediaItems", "Sample Image")
		if err != nil {
			return err
		}
		return check(ctx, path, "image/png", "image/png", "fake-png-binary-data")
	})
	suite.AddTest("raw_document", "Sample document returns exact stored octets and MIME type", func(ctx *TestContext) error {
		path, err := fixturePath(ctx, "MediaItems", "Sample Document")
		if err != nil {
			return err
		}
		return check(ctx, path, "application/*", "application/pdf", "fake-pdf-binary-data")
	})
	suite.AddTest("unsupported_accept", "Reject an incompatible requested representation", func(ctx *TestContext) error {
		path, err := fixturePath(ctx, "MediaItems", "Sample Image")
		if err != nil {
			return err
		}
		resp, err := ctx.GET(path, headers("application/pdf")...)
		if err != nil {
			return err
		}
		return ctx.AssertStatusCode(resp, 406)
	})
	suite.AddTest("accept_specific_exclusion", "An exact q=0 exclusion takes precedence over a wildcard", func(ctx *TestContext) error {
		path, err := fixturePath(ctx, "MediaItems", "Sample Image")
		if err != nil {
			return err
		}
		resp, err := ctx.GET(path, headers("image/png;q=0,image/*;q=1,*/*;q=1")...)
		if err != nil {
			return err
		}
		return ctx.AssertStatusCode(resp, 406)
	})
	suite.AddTest("unsupported_parameter", "An unsupported media format parameter is rejected", func(ctx *TestContext) error {
		path, err := fixturePath(ctx, "MediaItems", "Sample Image")
		if err != nil {
			return err
		}
		resp, err := ctx.GET(path, headers("image/png;unsupported-example=1")...)
		if err != nil {
			return err
		}
		return ctx.AssertStatusCode(resp, 406)
	})
	suite.AddTest("format_overrides_accept", "Explicit media type in $format takes precedence over Accept", func(ctx *TestContext) error {
		path, err := fixturePath(ctx, "MediaItems", "Sample Image")
		if err != nil {
			return err
		}
		if err := check(ctx, path+"?$format=image/png", "application/pdf", "image/png", "fake-png-binary-data"); err != nil {
			return err
		}
		resp, err := ctx.GET(path+"?$format=application/pdf", headers("image/png")...)
		if err != nil {
			return err
		}
		return ctx.AssertStatusCode(resp, 406)
	})
	suite.AddTest("non_media_value", "Appending $value to a non-media entity returns 400", func(ctx *TestContext) error {
		path, err := fixturePath(ctx, "Products", "Laptop")
		if err != nil {
			return err
		}
		resp, err := ctx.GET(path, headers("application/json")...)
		if err != nil {
			return err
		}
		return ctx.AssertODataError(resp, 400, "")
	})
	suite.AddTest("missing_media_value", "Reading a missing media entity's stream returns 404", func(ctx *TestContext) error {
		resp, err := ctx.GET("/MediaItems(00000000-0000-0000-0000-000000000000)/$value", headers("application/json")...)
		if err != nil {
			return err
		}
		return ctx.AssertODataError(resp, 404, "")
	})
	suite.AddTestWithCapabilities("raw_json_media", "JSON media is returned as the stream itself, not as an OData entity envelope", []RequiredCapability{Require(CapInsert, "MediaItems"), Require(CapUpdate, "MediaItems"), Require(CapDelete, "MediaItems"), Require(CapRead, "MediaItems")}, func(ctx *TestContext) error {
		created, err := ctx.POSTRaw("/MediaItems", []byte("disposable"), "application/octet-stream", headers("application/json")...)
		if err != nil {
			return err
		}
		if err := ctx.AssertStatusCode(created, 201); err != nil {
			return err
		}
		var body map[string]interface{}
		if err := ctx.GetJSON(created, &body); err != nil {
			return err
		}
		id, ok := body["ID"].(string)
		if !ok || id == "" {
			return fmt.Errorf("created media item lacks key")
		}
		path := "/MediaItems(" + id + ")"
		defer func() { _, _ = ctx.DELETE(path, headers("application/json")...) }()
		const content = `{"example":"raw media, not structured OData"}`
		updated, err := ctx.PUTRaw(path+"/$value", []byte(content), "application/json", headers("application/json")...)
		if err != nil {
			return err
		}
		if err := ctx.AssertStatusCode(updated, 204); err != nil {
			return err
		}
		return check(ctx, path+"/$value", "application/json", "application/json", content)
	})
	return suite
}
