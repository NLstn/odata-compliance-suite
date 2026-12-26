package framework

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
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
	// The reference fixture links Laptop to Sample Image; Coffee Mug has
	// a null optional attachment. The navigation path uses the parent key.
	navigationPath := func(ctx *TestContext, product, navigation string) (string, error) {
		path, err := fixturePath(ctx, "Products", product)
		if err != nil {
			return "", err
		}
		return strings.TrimSuffix(path, "/$value") + "/" + navigation + "/$value", nil
	}
	suite.AddTest("navigation_stream", "Read the media stream through a single-valued navigation property", func(ctx *TestContext) error {
		path, err := navigationPath(ctx, "Laptop", "Attachment")
		if err != nil {
			return err
		}
		if err := check(ctx, path, "image/png", "image/png", "fake-png-binary-data"); err != nil {
			return err
		}
		head, err := ctx.HEAD(path, headers("image/png")...)
		if err != nil {
			return err
		}
		if err := ctx.AssertStatusCode(head, 200); err != nil {
			return err
		}
		if err := ctx.AssertHeader(head, "Content-Type", "image/png"); err != nil {
			return err
		}
		if len(head.Body) != 0 {
			return fmt.Errorf("HEAD media navigation returned body bytes")
		}
		return nil
	})
	suite.AddTest("null_navigation_stream", "A null optional media navigation property returns 404 for $value", func(ctx *TestContext) error {
		path, err := navigationPath(ctx, "Coffee Mug", "Attachment")
		if err != nil {
			return err
		}
		resp, err := ctx.GET(path, headers("application/json")...)
		if err != nil {
			return err
		}
		return ctx.AssertODataError(resp, 404, "")
	})
	suite.AddTest("non_media_navigation_stream", "Non-media single-valued and collection navigation properties do not expose raw media streams", func(ctx *TestContext) error {
		for _, nav := range []string{"Category", "Descriptions"} {
			path, err := navigationPath(ctx, "Laptop", nav)
			if err != nil {
				return err
			}
			resp, err := ctx.GET(path, headers("application/json")...)
			if err != nil {
				return err
			}
			if err := ctx.AssertODataError(resp, 400, ""); err != nil {
				return err
			}
		}
		return nil
	})
	suite.AddTest("navigation_stream_negotiation", "A media stream reached via navigation also honors Accept and $format", func(ctx *TestContext) error {
		path, err := navigationPath(ctx, "Laptop", "Attachment")
		if err != nil {
			return err
		}
		resp, err := ctx.GET(path, headers("image/png;q=0,*/*;q=1")...)
		if err != nil {
			return err
		}
		if err := ctx.AssertStatusCode(resp, 406); err != nil {
			return err
		}
		return check(ctx, path+"?$format=image/png", "application/pdf", "image/png", "fake-png-binary-data")
	})
	suite.AddTestWithCapabilities("batch_navigation_stream", "A batch GET of a media navigation stream returns its actual MIME type and raw body", []RequiredCapability{Require(CapBatch, "")}, func(ctx *TestContext) error {
		path, err := navigationPath(ctx, "Laptop", "Attachment")
		if err != nil {
			return err
		}
		body := fmt.Sprintf("--batch_media\r\nContent-Type: application/http\r\nContent-Transfer-Encoding: binary\r\n\r\nGET %s HTTP/1.1\r\nAccept: image/png\r\n\r\n\r\n--batch_media--\r\n", strings.TrimPrefix(path, "/"))
		resp, err := ctx.POSTRaw("/$batch", []byte(body), "multipart/mixed; boundary=batch_media", headers("multipart/mixed")...)
		if err != nil {
			return err
		}
		if err := ctx.AssertStatusCode(resp, 200); err != nil {
			return err
		}
		media, params, err := mime.ParseMediaType(resp.Headers.Get("Content-Type"))
		if err != nil || media != "multipart/mixed" || params["boundary"] == "" {
			return fmt.Errorf("invalid batch content type %q", resp.Headers.Get("Content-Type"))
		}
		reader := multipart.NewReader(bytes.NewReader(resp.Body), params["boundary"])
		part, err := reader.NextPart()
		if err != nil {
			return err
		}
		defer part.Close()
		inner, err := http.ReadResponse(bufio.NewReader(part), nil)
		if err != nil {
			return err
		}
		defer inner.Body.Close()
		stream, err := io.ReadAll(inner.Body)
		if err != nil {
			return err
		}
		if inner.StatusCode != 200 || inner.Header.Get("Content-Type") != "image/png" || string(stream) != "fake-png-binary-data" {
			return fmt.Errorf("unexpected batch media stream: status=%d type=%q body=%q", inner.StatusCode, inner.Header.Get("Content-Type"), stream)
		}
		return nil
	})
	return suite
}
