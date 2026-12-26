package framework

import (
	"fmt"
	"mime"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// PropertyRequestTests checks concrete values of the seeded reference fixtures,
// using the version-specific Protocol provisions for property and raw reads.
func PropertyRequestTests(version, spec string) *TestSuite {
	suite := NewTestSuite("Individual property reads ("+version+")", "Verify raw property values and representation negotiation.", spec)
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
			return "", fmt.Errorf("expected exactly one %s fixture", name)
		}
		return fmt.Sprintf("/Products(%v)", rows[0]["ID"]), nil
	}
	raw := func(ctx *TestContext, path, accept, want string) error {
		resp, err := ctx.GET(path, headers(accept)...)
		if err != nil {
			return err
		}
		if err = ctx.AssertStatusCode(resp, 200); err != nil {
			return err
		}
		if err = ctx.AssertHeader(resp, "OData-Version", version); err != nil {
			return err
		}
		mt, _, err := mime.ParseMediaType(resp.Headers.Get("Content-Type"))
		if err != nil || mt != "text/plain" {
			return fmt.Errorf("expected text/plain, got %q", resp.Headers.Get("Content-Type"))
		}
		if strings.HasSuffix(path, "/Price/$value") || strings.HasSuffix(path, "/Dimensions/Length/$value") {
			got, err := strconv.ParseFloat(string(resp.Body), 64)
			expected, _ := strconv.ParseFloat(want, 64)
			if err != nil || got != expected {
				return fmt.Errorf("raw numeric value %q, want %s", resp.Body, want)
			}
			return nil
		}
		if strings.HasSuffix(path, "/ID/$value") && strings.EqualFold(string(resp.Body), want) {
			return nil
		}
		if string(resp.Body) != want {
			return fmt.Errorf("raw response %q, want %q", resp.Body, want)
		}
		return nil
	}
	for _, tc := range []struct{ id, path, want string }{
		{"raw_string", "Name", "Laptop"},
		{"raw_decimal", "Price", "999.99"},
		{"raw_nested_string", "ShippingAddress/City", "Seattle"},
		{"raw_nested_decimal", "Dimensions/Length", "35.5"},
	} {
		suite.AddTest(tc.id, "Exact text/plain raw value: "+tc.path, func(ctx *TestContext) error {
			path, err := fixture(ctx, "Laptop")
			if err != nil {
				return err
			}
			return raw(ctx, path+"/"+tc.path+"/$value", "text/plain", tc.want)
		})
	}
	suite.AddTest("raw_datetime", "DateTimeOffset raw value uses text/plain date-time lexical representation", func(ctx *TestContext) error {
		path, err := fixture(ctx, "Laptop")
		if err != nil {
			return err
		}
		resp, err := ctx.GET(path+"/CreatedAt/$value", headers("text/plain")...)
		if err != nil {
			return err
		}
		if err = ctx.AssertStatusCode(resp, 200); err != nil {
			return err
		}
		mt, _, err := mime.ParseMediaType(resp.Headers.Get("Content-Type"))
		if err != nil || mt != "text/plain" {
			return fmt.Errorf("expected text/plain, got %q", resp.Headers.Get("Content-Type"))
		}
		got, err := time.Parse(time.RFC3339Nano, string(resp.Body))
		if err != nil || !got.Equal(time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC)) {
			return fmt.Errorf("wrong DateTimeOffset value %q", resp.Body)
		}
		return nil
	})
	suite.AddTest("raw_guid", "Edm.Guid raw value uses text/plain and the addressed entity ID", func(ctx *TestContext) error {
		path, err := fixture(ctx, "Laptop")
		if err != nil {
			return err
		}
		id := strings.TrimSuffix(strings.TrimPrefix(path, "/Products("), ")")
		return raw(ctx, path+"/ID/$value", "text/plain", id)
	})
	suite.AddTest("null_binary", "A null Edm.Binary property and its raw value both return 204", func(ctx *TestContext) error {
		path, err := fixture(ctx, "Office Chair")
		if err != nil {
			return err
		}
		for _, suffix := range []string{"/Data", "/Data/$value"} {
			resp, err := ctx.GET(path+suffix, headers("*/*")...)
			if err != nil {
				return err
			}
			if err := ctx.AssertStatusCode(resp, 204); err != nil {
				return err
			}
			if len(resp.Body) != 0 {
				return fmt.Errorf("null binary returned a body: %q", resp.Body)
			}
		}
		return nil
	})
	suite.AddTest("raw_binary", "Edm.Binary returns exact stored octets", func(ctx *TestContext) error {
		path, err := fixture(ctx, "Laptop")
		if err != nil {
			return err
		}
		resp, err := ctx.GET(path+"/Data/$value", headers("*/*")...)
		if err != nil {
			return err
		}
		if err = ctx.AssertStatusCode(resp, 200); err != nil {
			return err
		}
		if string(resp.Body) != "test" {
			return fmt.Errorf("wrong raw binary octets %q", resp.Body)
		}
		return nil
	})
	for _, tc := range []struct{ id, path, accept string }{
		{"raw_unsupported_accept", "Name/$value", "image/png"},
		{"raw_excluded_accept", "Name/$value", "text/plain;q=0,*/*;q=1"},
		{"raw_unsupported_format", "Name/$value?$format=image%2Fpng", "text/plain"},
		{"raw_nested_unsupported_accept", "ShippingAddress/City/$value", "image/png"},
	} {
		suite.AddTest(tc.id, "Reject unavailable raw property representation "+tc.path, func(ctx *TestContext) error {
			path, err := fixture(ctx, "Laptop")
			if err != nil {
				return err
			}
			resp, err := ctx.GET(path+"/"+tc.path, headers(tc.accept)...)
			if err != nil {
				return err
			}
			return ctx.AssertStatusCode(resp, 406)
		})
	}
	suite.AddTest("raw_format_override", "$format overrides incompatible Accept for a raw primitive property", func(ctx *TestContext) error {
		path, err := fixture(ctx, "Laptop")
		if err != nil {
			return err
		}
		return raw(ctx, path+"/Name/$value?$format=text%2Fplain", "image/png", "Laptop")
	})
	return suite
}
