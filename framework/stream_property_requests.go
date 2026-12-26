package framework

import (
	"encoding/json"
	"fmt"
	"mime"
	"net/url"
	"strings"
)

// StreamPropertyRequestTests covers canonical named-stream reads and edits,
// rather than the media entity's separate /$value resource.
func StreamPropertyRequestTests(version, spec string) *TestSuite {
	suite := NewTestSuite("Named stream properties ("+version+")", "Canonical raw stream URLs and actual representations", spec)
	headers := func(accept string) []Header {
		return []Header{{Key: "OData-MaxVersion", Value: version}, {Key: "Accept", Value: accept}}
	}
	fixture := func(ctx *TestContext, name string) (string, error) {
		resp, err := ctx.GET("/Products?"+url.Values{"$filter": {"Name eq '" + name + "'"}}.Encode(), headers("application/json")...)
		if err != nil {
			return "", err
		}
		if err = ctx.AssertStatusCode(resp, 200); err != nil {
			return "", err
		}
		rows, err := ctx.ParseEntityCollection(resp)
		if err != nil {
			return "", err
		}
		if len(rows) != 1 || rows[0]["Name"] != name || rows[0]["ID"] == nil {
			return "", fmt.Errorf("expected unique %s product", name)
		}
		return fmt.Sprintf("/Products(%v)", rows[0]["ID"]), nil
	}
	verify := func(ctx *TestContext, r *HTTPResponse, wantBody, wantType string) error {
		if err := ctx.AssertStatusCode(r, 200); err != nil {
			return err
		}
		if err := ctx.AssertHeader(r, "OData-Version", version); err != nil {
			return err
		}
		mt, _, err := mime.ParseMediaType(r.Headers.Get("Content-Type"))
		if err != nil || mt != wantType || string(r.Body) != wantBody {
			return fmt.Errorf("stream returned type %q and body %q, want %q and %q", r.Headers.Get("Content-Type"), r.Body, wantType, wantBody)
		}
		return nil
	}
	verifyLink := func(ctx *TestContext, responsePath, entityPath string, obj map[string]any) error {
		link, _ := obj["Photo@odata.mediaReadLink"].(string)
		if version != "4.0" && link == "" {
			link, _ = obj["Photo@mediaReadLink"].(string)
		}
		if link == "" {
			// A convention-derived read URL does not require an explicit override.
			r, err := ctx.GET(entityPath+"/Photo", headers("image/png")...)
			if err != nil {
				return err
			}
			return verify(ctx, r, "fixture-photo", "image/png")
		}
		parsed, err := url.Parse(link)
		if err != nil {
			return err
		}
		base, err := url.Parse(strings.TrimRight(ctx.ServerURL(), "/") + responsePath)
		if err != nil {
			return err
		}
		resolved := base.ResolveReference(parsed)
		service, err := url.Parse(strings.TrimRight(ctx.ServerURL(), "/") + "/")
		if err != nil {
			return err
		}
		if resolved.Scheme != service.Scheme || resolved.Host != service.Host || !strings.HasPrefix(resolved.Path, service.Path) || resolved.User != nil {
			return fmt.Errorf("reference fixture stream link must remain within the test service")
		}
		r, err := ctx.GETNextLink(resolved.String(), headers("image/png")...)
		if err != nil {
			return err
		}
		return verify(ctx, r, "fixture-photo", "image/png")
	}
	for _, tc := range []struct {
		id, suffix, accept string
		status             int
	}{
		{"canonical_read", "", "image/png", 200},
		{"canonical_wildcard", "", "image/*", 200},
		{"incompatible_accept", "", "text/plain", 406},
		{"zero_quality", "", "image/png;q=0,*/*;q=1", 406},
		{"invalid_value_suffix", "/$value", "*/*", 400},
	} {
		suite.AddTest(tc.id, "Named stream "+tc.id, func(ctx *TestContext) error {
			path, err := fixture(ctx, "Laptop")
			if err != nil {
				return err
			}
			r, err := ctx.GET(path+"/Photo"+tc.suffix, headers(tc.accept)...)
			if err != nil {
				return err
			}
			if tc.status == 200 {
				return verify(ctx, r, "fixture-photo", "image/png")
			}
			if tc.id == "invalid_value_suffix" && version != "4.02" && r.StatusCode == 404 {
				return nil
			}
			return ctx.AssertStatusCode(r, tc.status)
		})
	}
	suite.AddTest("null_stream", "A null stream returns no content", func(ctx *TestContext) error {
		path, err := fixture(ctx, "Office Chair")
		if err != nil {
			return err
		}
		r, err := ctx.GET(path+"/Photo", headers("*/*")...)
		if err != nil {
			return err
		}
		if err = ctx.AssertStatusCode(r, 204); err != nil {
			return err
		}
		if len(r.Body) != 0 {
			return fmt.Errorf("null stream has a body")
		}
		return nil
	})
	suite.AddTest("head_stream", "HEAD describes the raw stream without returning bytes", func(ctx *TestContext) error {
		path, err := fixture(ctx, "Laptop")
		if err != nil {
			return err
		}
		r, err := ctx.HEAD(path+"/Photo", headers("image/png")...)
		if err != nil {
			return err
		}
		return verify(ctx, r, "", "image/png")
	})
	suite.AddTest("missing_entity", "Missing stream entity returns 404", func(ctx *TestContext) error {
		r, err := ctx.GET("/Products(00000000-0000-0000-0000-000000000000)/Photo", headers("*/*")...)
		if err != nil {
			return err
		}
		return ctx.AssertStatusCode(r, 404)
	})
	suite.AddTest("stream_link", "Advertised stream read link returns the stream", func(ctx *TestContext) error {
		path, err := fixture(ctx, "Laptop")
		if err != nil {
			return err
		}
		r, err := ctx.GET(path, headers("application/json;odata.metadata=full")...)
		if err != nil {
			return err
		}
		if err = ctx.AssertStatusCode(r, 200); err != nil {
			return err
		}
		var obj map[string]any
		if err := json.Unmarshal(r.Body, &obj); err != nil {
			return err
		}
		return verifyLink(ctx, path, path, obj)
	})
	suite.AddTest("collection_stream_link", "Collection stream read link returns the stream", func(ctx *TestContext) error {
		path, err := fixture(ctx, "Laptop")
		if err != nil {
			return err
		}
		r, err := ctx.GET("/Products", headers("application/json;odata.metadata=full")...)
		if err != nil {
			return err
		}
		rows, err := ctx.ParseEntityCollection(r)
		if err != nil {
			return err
		}
		for _, obj := range rows {
			if obj["Name"] != "Laptop" {
				continue
			}
			return verifyLink(ctx, "/Products", path, obj)
		}
		return fmt.Errorf("Laptop absent from reference collection")
	})
	suite.AddTest("canonical_put", "Canonical stream PUT preserves the containing entity", func(ctx *TestContext) (result error) {
		path, err := fixture(ctx, "Laptop")
		if err != nil {
			return err
		}
		defer func() {
			r, err := ctx.PUTRaw(path+"/Photo", []byte("fixture-photo"), "image/png", headers("*/*")...)
			if err == nil {
				err = ctx.AssertStatusCode(r, 204)
			}
			if result == nil && err != nil {
				result = fmt.Errorf("restore fixture: %w", err)
			}
		}()
		r, err := ctx.PUTRaw(path+"/Photo", []byte("updated photo"), "text/plain", headers("*/*")...)
		if err != nil {
			return err
		}
		if err = ctx.AssertStatusCode(r, 204); err != nil {
			return err
		}
		r, err = ctx.GET(path+"/Photo", headers("text/plain")...)
		if err != nil {
			return err
		}
		if err = verify(ctx, r, "updated photo", "text/plain"); err != nil {
			return err
		}
		r, err = ctx.GET(path+"/Name/$value", headers("text/plain")...)
		if err != nil {
			return err
		}
		if err = verify(ctx, r, "Laptop", "text/plain"); err != nil {
			return err
		}
		// A JSON stream is a media representation, not a property wrapper.
		r, err = ctx.PUTRaw(path+"/Photo", []byte(`{"fixture":true}`), "application/json", headers("*/*")...)
		if err != nil {
			return err
		}
		if err = ctx.AssertStatusCode(r, 204); err != nil {
			return err
		}
		r, err = ctx.GET(path+"/Photo", headers("application/json")...)
		if err != nil {
			return err
		}
		if err = verify(ctx, r, `{"fixture":true}`, "application/json"); err != nil {
			return err
		}
		// Empty is different from null, across drivers which represent an empty blob as nil.
		r, err = ctx.PUTRaw(path+"/Photo", []byte{}, "text/plain", headers("*/*")...)
		if err != nil {
			return err
		}
		if err = ctx.AssertStatusCode(r, 204); err != nil {
			return err
		}
		r, err = ctx.GET(path+"/Photo", headers("text/plain")...)
		if err != nil {
			return err
		}
		return verify(ctx, r, "", "text/plain")
	})
	if version == "4.02" {
		suite.AddTest("ignore_format", "A stream property ignores $format", func(ctx *TestContext) error {
			path, err := fixture(ctx, "Laptop")
			if err != nil {
				return err
			}
			r, err := ctx.GET(path+"/Photo?$format=json", headers("image/png")...)
			if err != nil {
				return err
			}
			return verify(ctx, r, "fixture-photo", "image/png")
		})
	}
	return suite
}
