package framework

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"math/big"
	"mime"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// PropertyRequestTests checks concrete values of the seeded reference fixtures,
// using the version-specific Protocol provisions for property and raw reads.
func PropertyRequestTests(version, spec string) *TestSuite {
	suite := NewTestSuite("Individual property reads ("+version+")", "Verify structured and raw property values and representation negotiation.", spec)
	headers := func(accept string) []Header {
		return []Header{{Key: "OData-MaxVersion", Value: version}, {Key: "Accept", Value: accept}}
	}
	fixture := func(ctx *TestContext, set, name string) (string, error) {
		resp, err := ctx.GET("/"+set+"?"+url.Values{"$filter": {"Name eq '" + name + "'"}}.Encode(), headers("application/json")...)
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
		return fmt.Sprintf("/%s(%v)", set, rows[0]["ID"]), nil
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
			path, err := fixture(ctx, "Products", "Laptop")
			if err != nil {
				return err
			}
			return raw(ctx, path+"/"+tc.path+"/$value", "text/plain", tc.want)
		})
	}
	// The ABNF enumValue permits names and numeric members. Check the
	// semantic flags value instead of prescribing one particular spelling.
	suite.AddTest("raw_enum_flags", "Raw enum represents the seeded InStock and Featured flags", func(ctx *TestContext) error {
		path, err := fixture(ctx, "Products", "Laptop")
		if err != nil {
			return err
		}
		r, err := ctx.GET(path+"/Status/$value", headers("text/plain")...)
		if err != nil {
			return err
		}
		if err = ctx.AssertStatusCode(r, 200); err != nil {
			return err
		}
		mt, _, err := mime.ParseMediaType(r.Headers.Get("Content-Type"))
		if err != nil || mt != "text/plain" {
			return fmt.Errorf("wrong enum media type %q", r.Headers.Get("Content-Type"))
		}
		members := map[string]int64{"None": 0, "InStock": 1, "OnSale": 2, "Discontinued": 4, "Featured": 8}
		var mask int64
		for _, part := range strings.Split(string(r.Body), ",") {
			n, ok := members[part]
			if !ok {
				n, err = strconv.ParseInt(part, 10, 64)
				if err != nil {
					return fmt.Errorf("invalid enum value %q", r.Body)
				}
			}
			mask |= n
		}
		if mask != 9 {
			return fmt.Errorf("wrong flags value %q", r.Body)
		}
		return nil
	})
	for _, tc := range []struct {
		id, path string
		want     int64
	}{
		{"raw_byte", "Rating", 200}, {"raw_sbyte", "Temperature", -10}, {"raw_int16", "Quantity", 1200}, {"raw_int64", "Dimensions/SampleCount", 9007199254740993},
	} {
		suite.AddTest(tc.id, "Raw integer value: "+tc.path, func(ctx *TestContext) error {
			path, err := fixture(ctx, "Products", "Laptop")
			if err != nil {
				return err
			}
			r, err := ctx.GET(path+"/"+tc.path+"/$value", headers("text/plain")...)
			if err != nil {
				return err
			}
			if err = ctx.AssertStatusCode(r, 200); err != nil {
				return err
			}
			mt, _, err := mime.ParseMediaType(r.Headers.Get("Content-Type"))
			if err != nil || mt != "text/plain" {
				return fmt.Errorf("wrong raw integer media type")
			}
			n, err := strconv.ParseInt(string(r.Body), 10, 64)
			grammar := map[string]string{"raw_byte": `^[0-9]{1,3}$`, "raw_sbyte": `^[+-]?[0-9]{1,3}$`, "raw_int16": `^[+-]?[0-9]{1,5}$`, "raw_int64": `^[+-]?[0-9]{1,19}$`}
			if err != nil || n != tc.want || !regexp.MustCompile(grammar[tc.id]).Match(r.Body) {
				return fmt.Errorf("integer value %q, want %d", r.Body, tc.want)
			}
			return nil
		})
	}
	suite.AddTest("raw_date", "Edm.Date type definition uses the actual date", func(ctx *TestContext) error {
		path, err := fixture(ctx, "Products", "Laptop")
		if err != nil {
			return err
		}
		return raw(ctx, path+"/ReleaseDate/$value", "text/plain", "2024-01-15")
	})
	suite.AddTest("raw_time_of_day", "Edm.TimeOfDay type definition uses the actual clock time", func(ctx *TestContext) error {
		path, err := fixture(ctx, "Products", "Laptop")
		if err != nil {
			return err
		}
		r, err := ctx.GET(path+"/OpenTime/$value", headers("text/plain")...)
		if err != nil {
			return err
		}
		if err = ctx.AssertStatusCode(r, 200); err != nil {
			return err
		}
		mt, _, err := mime.ParseMediaType(r.Headers.Get("Content-Type"))
		if err != nil || mt != "text/plain" {
			return fmt.Errorf("wrong time media type")
		}
		for _, layout := range []string{"15:04:05.999999999", "15:04"} {
			if tm, err := time.Parse(layout, string(r.Body)); err == nil && tm.Hour() == 9 && tm.Minute() == 30 && tm.Second() == 0 && tm.Nanosecond() == 0 {
				return nil
			}
		}
		return fmt.Errorf("wrong time-of-day value %q", r.Body)
	})
	// Unlike string comparison, a duration expressed as hours can be
	// equivalent to the seeded duration expressed as days.
	durationPattern := regexp.MustCompile(`(?i)^([+-]?)P(?:(\d+)D)?(?:T(?:(\d+)H)?(?:(\d+)M)?(?:(\d+(?:\.\d+)?)S)?)?$`)
	for _, tc := range []struct {
		id, path string
		seconds  int64
	}{
		{"raw_duration_days", "ShippingTime", 86400}, {"raw_duration_seconds", "ProcessingTime", 45}, {"raw_duration_zero", "Offset", 0},
	} {
		suite.AddTest(tc.id, "Raw duration: "+tc.path, func(ctx *TestContext) error {
			path, err := fixture(ctx, "Products", "Laptop")
			if err != nil {
				return err
			}
			r, err := ctx.GET(path+"/"+tc.path+"/$value", headers("text/plain")...)
			if err != nil {
				return err
			}
			if err = ctx.AssertStatusCode(r, 200); err != nil {
				return err
			}
			mt, _, err := mime.ParseMediaType(r.Headers.Get("Content-Type"))
			if err != nil || mt != "text/plain" {
				return fmt.Errorf("wrong duration media type")
			}
			match := durationPattern.FindStringSubmatch(string(r.Body))
			if match == nil {
				return fmt.Errorf("invalid duration %q", r.Body)
			}
			if version == "4.02" && match[1] == "+" {
				return fmt.Errorf("unexpected + duration sign")
			}
			sum := new(big.Rat)
			present := false
			for j, factor := range []int64{86400, 3600, 60, 1} {
				if match[j+2] != "" {
					present = true
					n, ok := new(big.Rat).SetString(match[j+2])
					if !ok {
						return fmt.Errorf("invalid duration component")
					}
					sum.Add(sum, n.Mul(n, big.NewRat(factor, 1)))
				}
			}
			if match[1] == "-" {
				sum.Neg(sum)
			}
			if !present || sum.Cmp(big.NewRat(tc.seconds, 1)) != 0 {
				return fmt.Errorf("wrong duration %q", r.Body)
			}
			return nil
		})
	}
	suite.AddTest("raw_single", "Edm.Single preserves the exact binary32 value", func(ctx *TestContext) error {
		path, err := fixture(ctx, "Products", "Laptop")
		if err != nil {
			return err
		}
		r, err := ctx.GET(path+"/Weight/$value", headers("text/plain")...)
		if err != nil {
			return err
		}
		if err = ctx.AssertStatusCode(r, 200); err != nil {
			return err
		}
		mt, _, err := mime.ParseMediaType(r.Headers.Get("Content-Type"))
		if err != nil || mt != "text/plain" {
			return fmt.Errorf("wrong single media type")
		}
		got, err := strconv.ParseFloat(string(r.Body), 32)
		if err != nil || float32(got) != float32(3.14) {
			return fmt.Errorf("wrong single value %q", r.Body)
		}
		return nil
	})
	suite.AddTest("raw_exact_decimal", "Edm.Decimal raw value follows decimal grammar and preserves the exact logical value", func(ctx *TestContext) error {
		path, err := fixture(ctx, "DecimalSamples", "Seed Decimal")
		if err != nil {
			return err
		}
		r, err := ctx.GET(path+"/Amount/$value", headers("text/plain")...)
		if err != nil {
			return err
		}
		if err = ctx.AssertStatusCode(r, 200); err != nil {
			return err
		}
		mt, _, err := mime.ParseMediaType(r.Headers.Get("Content-Type"))
		if err != nil || mt != "text/plain" {
			return fmt.Errorf("wrong decimal media type")
		}
		if !regexp.MustCompile(`^[+-]?[0-9]+(?:\.[0-9]+)?(?:[eE][+-]?[0-9]+)?$`).Match(r.Body) {
			return fmt.Errorf("invalid decimal lexical value %q", r.Body)
		}
		got, ok := new(big.Rat).SetString(string(r.Body))
		want, _ := new(big.Rat).SetString("123.45")
		if !ok || got.Cmp(want) != 0 {
			return fmt.Errorf("wrong decimal value %q", r.Body)
		}
		return nil
	})
	suite.AddTest("raw_boolean", "Edm.Boolean returns actual lowercase true value", func(ctx *TestContext) error {
		return raw(ctx, "/Company/Active/$value", "text/plain", "true")
	})
	suite.AddTest("raw_utf8", "String raw value preserves non-ASCII characters in UTF-8", func(ctx *TestContext) error {
		return raw(ctx, "/Company/Greeting/$value", "text/plain; charset=utf-8", "Grüße 世界")
	})
	suite.AddTest("raw_unavailable_charset", "A non-ASCII UTF-8 string cannot be returned as US-ASCII", func(ctx *TestContext) error {
		r, err := ctx.GET("/Company/Greeting/$value", headers("text/plain; charset=us-ascii")...)
		if err != nil {
			return err
		}
		return ctx.AssertStatusCode(r, 406)
	})
	suite.AddTest("raw_annotated_binary", "Annotated Edm.Binary returns its declared media type and exact content", func(ctx *TestContext) error {
		// Verify the fixture declares the media type in CSDL, not merely
		// a private server setting. Annotations can be inline or external.
		meta, err := ctx.GET("/$metadata", headers("application/xml")...)
		if err != nil {
			return err
		}
		if err = ctx.AssertStatusCode(meta, 200); err != nil {
			return err
		}
		if err = assertLogoMediaAnnotation(meta.Body); err != nil {
			return err
		}
		r, err := ctx.GET("/Company/Logo/$value", headers("image/svg+xml")...)
		if err != nil {
			return err
		}
		if err = ctx.AssertStatusCode(r, 200); err != nil {
			return err
		}
		mt, _, err := mime.ParseMediaType(r.Headers.Get("Content-Type"))
		if err != nil || mt != "image/svg+xml" {
			return fmt.Errorf("wrong annotated binary media type %q", r.Headers.Get("Content-Type"))
		}
		expected := `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="100" viewBox="0 0 100 100">
  <rect width="100" height="100" fill="#4A90E2"/>
  <text x="50" y="55" font-family="Arial" font-size="24" fill="white" text-anchor="middle">TS</text>
</svg>`
		if string(r.Body) != expected {
			return fmt.Errorf("annotated binary octets differ from fixture")
		}
		return nil
	})
	suite.AddTest("raw_annotated_binary_incompatible", "Annotated binary rejects incompatible requested representation", func(ctx *TestContext) error {
		r, err := ctx.GET("/Company/Logo/$value", headers("application/octet-stream")...)
		if err != nil {
			return err
		}
		return ctx.AssertStatusCode(r, 406)
	})
	suite.AddTest("raw_collection_invalid", "A primitive collection is not a single primitive raw value", func(ctx *TestContext) error {
		r, err := ctx.GET("/Company/Labels", headers("application/json")...)
		if err != nil {
			return err
		}
		if err = ctx.AssertStatusCode(r, 200); err != nil {
			return err
		}
		var body struct {
			Value []string `json:"value"`
		}
		if err = json.Unmarshal(r.Body, &body); err != nil {
			return err
		}
		if len(body.Value) != 2 || body.Value[0] != "one" || body.Value[1] != "two" {
			return fmt.Errorf("incorrect collection fixture")
		}
		r, err = ctx.GET("/Company/Labels/$value", headers("*/*")...)
		if err != nil {
			return err
		}
		if r.StatusCode != 400 && r.StatusCode != 404 {
			return fmt.Errorf("expected invalid collection raw path, got %d", r.StatusCode)
		}
		return nil
	})
	suite.AddTest("raw_missing_property", "Missing raw property returns 404", func(ctx *TestContext) error {
		path, err := fixture(ctx, "Products", "Laptop")
		if err != nil {
			return err
		}
		r, err := ctx.GET(path+"/NonExistent/$value", headers("*/*")...)
		if err != nil {
			return err
		}
		return ctx.AssertStatusCode(r, 404)
	})
	suite.AddTest("raw_complex_invalid", "A complex value is not a primitive raw value", func(ctx *TestContext) error {
		path, err := fixture(ctx, "Products", "Laptop")
		if err != nil {
			return err
		}
		r, err := ctx.GET(path+"/Dimensions/$value", headers("*/*")...)
		if err != nil {
			return err
		}
		if r.StatusCode != 400 && r.StatusCode != 404 {
			return fmt.Errorf("invalid complex raw path returned %d", r.StatusCode)
		}
		return nil
	})
	suite.AddTest("raw_entity_collection_invalid", "An entity collection has no primitive raw value", func(ctx *TestContext) error {
		r, err := ctx.GET("/Products/$value", headers("*/*")...)
		if err != nil {
			return err
		}
		if r.StatusCode != 400 && r.StatusCode != 404 {
			return fmt.Errorf("invalid entity collection raw path returned %d", r.StatusCode)
		}
		return nil
	})
	suite.AddTest("raw_null_nested", "Null nested primitive raw property returns empty 204", func(ctx *TestContext) error {
		path, err := fixture(ctx, "Products", "Coffee Mug")
		if err != nil {
			return err
		}
		r, err := ctx.GET(path+"/Dimensions/SampleCount/$value", headers("*/*")...)
		if err != nil {
			return err
		}
		if err = ctx.AssertStatusCode(r, 204); err != nil {
			return err
		}
		if len(r.Body) != 0 {
			return fmt.Errorf("null nested value has a body")
		}
		return nil
	})
	suite.AddTest("raw_datetime", "DateTimeOffset raw value uses text/plain date-time lexical representation", func(ctx *TestContext) error {
		path, err := fixture(ctx, "Products", "Laptop")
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
		path, err := fixture(ctx, "Products", "Laptop")
		if err != nil {
			return err
		}
		id := strings.TrimSuffix(strings.TrimPrefix(path, "/Products("), ")")
		return raw(ctx, path+"/ID/$value", "text/plain", id)
	})
	suite.AddTest("null_binary", "A null Edm.Binary property and its raw value both return 204", func(ctx *TestContext) error {
		path, err := fixture(ctx, "Products", "Office Chair")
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
		path, err := fixture(ctx, "Products", "Laptop")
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
			path, err := fixture(ctx, "Products", "Laptop")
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
		path, err := fixture(ctx, "Products", "Laptop")
		if err != nil {
			return err
		}
		return raw(ctx, path+"/Name/$value?$format=text%2Fplain", "image/png", "Laptop")
	})
	// JSON property responses follow JSON Format §§3.2, 7.1, 7.2 and 11,
	// in addition to the protocol's individual-property GET rules.
	structured := func(ctx *TestContext, path, accept string) (map[string]any, map[string]string, error) {
		resp, err := ctx.GET(path, headers(accept)...)
		if err != nil {
			return nil, nil, err
		}
		if err = ctx.AssertStatusCode(resp, 200); err != nil {
			return nil, nil, err
		}
		if err = ctx.AssertHeader(resp, "OData-Version", version); err != nil {
			return nil, nil, err
		}
		mt, params, err := mime.ParseMediaType(resp.Headers.Get("Content-Type"))
		if err != nil || mt != "application/json" {
			return nil, nil, fmt.Errorf("expected JSON, got %q", resp.Headers.Get("Content-Type"))
		}
		dec := json.NewDecoder(bytes.NewReader(resp.Body))
		dec.UseNumber()
		var value map[string]any
		if err = dec.Decode(&value); err != nil {
			return nil, nil, err
		}
		return value, params, nil
	}
	for _, tc := range []struct{ id, path, key, want string }{
		{"json_primitive", "/Name", "value", "Laptop"},
		{"json_nested", "/ShippingAddress/City", "value", "Seattle"},
		{"json_complex", "/ShippingAddress", "City", "Seattle"},
	} {
		suite.AddTest(tc.id, "JSON property representation: "+tc.path, func(ctx *TestContext) error {
			path, err := fixture(ctx, "Products", "Laptop")
			if err != nil {
				return err
			}
			data, _, err := structured(ctx, path+tc.path, "application/json")
			if err != nil {
				return err
			}
			if data[tc.key] != tc.want {
				return fmt.Errorf("expected %s=%q, got %v", tc.key, tc.want, data)
			}
			if tc.id == "json_primitive" {
				// Retain the default-format smoke test as well as explicit JSON.
				implicit, _, err := structured(ctx, path+tc.path, "")
				if err != nil {
					return err
				}
				if implicit[tc.key] != tc.want {
					return fmt.Errorf("wrong default representation: %v", implicit)
				}
			}
			if tc.id == "json_complex" {
				for key, want := range map[string]string{"Street": "123 Tech Way", "State": "WA", "PostalCode": "98101", "Country": "USA"} {
					if data[key] != want {
						return fmt.Errorf("complex %s=%v, want %s", key, data[key], want)
					}
				}
				if _, wrapped := data["value"]; wrapped {
					return fmt.Errorf("complex property must be represented directly, not wrapped")
				}
			}
			return nil
		})
	}
	for _, tc := range []struct{ id, path, accept string }{
		{"json_unavailable_format", "/Name", "image/png"},
		{"json_nested_unavailable_format", "/ShippingAddress/City", "image/png"},
		{"json_complex_unavailable_format", "/ShippingAddress", "image/png"},
		{"json_format_precedence_negative", "/Name?$format=image%2Fpng", "application/json"},
		{"json_charset_unavailable", "/Name", "application/json;charset=iso-8859-1"},
	} {
		suite.AddTest(tc.id, "Reject unavailable structured representation: "+tc.path, func(ctx *TestContext) error {
			path, err := fixture(ctx, "Products", "Laptop")
			if err != nil {
				return err
			}
			resp, err := ctx.GET(path+tc.path, headers(tc.accept)...)
			if err != nil {
				return err
			}
			return ctx.AssertStatusCode(resp, 406)
		})
	}
	suite.AddTest("json_format_precedence_positive", "$format=json overrides incompatible Accept, and preserves actual value", func(ctx *TestContext) error {
		path, err := fixture(ctx, "Products", "Laptop")
		if err != nil {
			return err
		}
		data, _, err := structured(ctx, path+"/Name?$format=json", "image/png")
		if err != nil {
			return err
		}
		if data["value"] != "Laptop" {
			return fmt.Errorf("wrong property value %v", data)
		}
		return nil
	})
	suite.AddTest("json_metadata_none", "metadata=none excludes context even when JSON is a fallback representation", func(ctx *TestContext) error {
		path, err := fixture(ctx, "Products", "Laptop")
		if err != nil {
			return err
		}
		data, params, err := structured(ctx, path+"/ShippingAddress/City", "image/png;q=1,application/json;odata.metadata=none;q=0.5")
		if err != nil {
			return err
		}
		if data["value"] != "Seattle" {
			return fmt.Errorf("wrong nested value %v", data)
		}
		if params["odata.metadata"] != "none" && params["metadata"] != "none" {
			return fmt.Errorf("metadata parameter not honored: %v", params)
		}
		if _, ok := data["@odata.context"]; ok {
			return fmt.Errorf("unexpected context: %v", data)
		}
		if _, ok := data["@context"]; ok {
			return fmt.Errorf("unexpected context: %v", data)
		}
		return nil
	})
	suite.AddTest("json_missing_property", "Unavailable property and nested member do not return a value", func(ctx *TestContext) error {
		path, err := fixture(ctx, "Products", "Laptop")
		if err != nil {
			return err
		}
		for _, suffix := range []string{"/NotAProperty", "/ShippingAddress/NotAProperty"} {
			resp, err := ctx.GET(path+suffix, headers("application/json")...)
			if err != nil {
				return err
			}
			if err = ctx.AssertStatusCode(resp, 404); err != nil {
				return err
			}
		}
		return nil
	})
	suite.AddTest("json_null_complex", "Null complex property returns 204 with no representation", func(ctx *TestContext) error {
		path, err := fixture(ctx, "Products", "Office Chair")
		if err != nil {
			return err
		}
		resp, err := ctx.GET(path+"/ShippingAddress", headers("application/json")...)
		if err != nil {
			return err
		}
		if err = ctx.AssertStatusCode(resp, 204); err != nil {
			return err
		}
		if len(resp.Body) != 0 {
			return fmt.Errorf("null complex returned a body")
		}
		return nil
	})
	suite.AddTest("json_enum", "Enum flags use JSON member-name strings, not numbers", func(ctx *TestContext) error {
		path, err := fixture(ctx, "Products", "Laptop")
		if err != nil {
			return err
		}
		data, _, err := structured(ctx, path+"/Status", "application/json")
		if err != nil {
			return err
		}
		v, ok := data["value"].(string)
		if !ok {
			return fmt.Errorf("enum value must be a string, got %v", data)
		}
		parts := strings.Split(v, ",")
		for i := range parts {
			parts[i] = strings.TrimSpace(parts[i])
		}
		if len(parts) != 2 || !(parts[0] == "InStock" && parts[1] == "Featured" || parts[0] == "Featured" && parts[1] == "InStock") {
			return fmt.Errorf("unexpected enum members %q", v)
		}
		return nil
	})
	for _, tc := range []struct{ id, set, name, prop, want string }{
		{"json_decimal", "DecimalSamples", "Seed Decimal", "Amount", "123.45"},
		{"json_int64", "MediaItems", "Sample Image", "Size", "1024"},
	} {
		for _, asString := range []bool{false, true} {
			suite.AddTest(tc.id+"_"+strconv.FormatBool(asString), "Preserve exact numeric value and negotiated IEEE754Compatible type", func(ctx *TestContext) error {
				path, err := fixture(ctx, tc.set, tc.name)
				if err != nil {
					return err
				}
				data, params, err := structured(ctx, path+"/"+tc.prop, "application/json;IEEE754Compatible="+strconv.FormatBool(asString))
				if err != nil {
					return err
				}
				var val string
				if asString {
					got, ok := data["value"].(string)
					if !ok {
						return fmt.Errorf("value must be a JSON string, got %v", data)
					}
					if !strings.EqualFold(params["ieee754compatible"], "true") {
						return fmt.Errorf("missing IEEE754Compatible=true in %v", params)
					}
					val = got
				} else {
					got, ok := data["value"].(json.Number)
					if !ok {
						return fmt.Errorf("value must be a JSON number, got %v", data)
					}
					val = got.String()
				}
				got, ok := new(big.Rat).SetString(val)
				want, _ := new(big.Rat).SetString(tc.want)
				if !ok || got.Cmp(want) != 0 {
					return fmt.Errorf("numeric property %q, want %s", val, tc.want)
				}
				return nil
			})
		}
	}
	suite.AddTest("json_null_nested_primitive", "Null single-valued nested property and raw value return 204", func(ctx *TestContext) error {
		path, err := fixture(ctx, "Products", "Coffee Mug")
		if err != nil {
			return err
		}
		for _, suffix := range []string{"/Dimensions/SampleCount", "/Dimensions/SampleCount/$value"} {
			resp, err := ctx.GET(path+suffix, headers("application/json")...)
			if err != nil {
				return err
			}
			if err = ctx.AssertStatusCode(resp, 204); err != nil {
				return err
			}
			if len(resp.Body) != 0 {
				return fmt.Errorf("null nested primitive returned a body")
			}
		}
		return nil
	})
	for _, asString := range []bool{false, true} {
		suite.AddTest("json_nested_int64_"+strconv.FormatBool(asString), "Nested primitive and containing complex value preserve exact large Int64 and requested numeric representation", func(ctx *TestContext) error {
			path, err := fixture(ctx, "Products", "Laptop")
			if err != nil {
				return err
			}
			accept := "application/json;IEEE754Compatible=" + strconv.FormatBool(asString)
			for _, tc := range []struct{ path, key string }{{"/Dimensions/SampleCount", "value"}, {"/Dimensions", "SampleCount"}} {
				data, params, err := structured(ctx, path+tc.path, accept)
				if err != nil {
					return err
				}
				if asString {
					if data[tc.key] != "9007199254740993" || !strings.EqualFold(params["ieee754compatible"], "true") {
						return fmt.Errorf("wrong exact string or content type: %v / %v", data, params)
					}
				} else {
					if data[tc.key] != json.Number("9007199254740993") {
						return fmt.Errorf("wrong exact number: %v", data)
					}
				}
			}
			return nil
		})
	}
	return suite
}

// The reference fixture is CompanyInfo/Logo. Accept inline and out-of-line
// CSDL annotations, including the conventional Core alias.
func assertLogoMediaAnnotation(data []byte) error {
	type annotation struct {
		Term    string `xml:"Term,attr"`
		Attr    string `xml:"String,attr"`
		Element string `xml:"String"`
	}
	type property struct {
		Name        string       `xml:"Name,attr"`
		Type        string       `xml:"Type,attr"`
		Annotations []annotation `xml:"Annotation"`
	}
	var doc struct {
		Schemas []struct {
			Namespace string `xml:"Namespace,attr"`
			Alias     string `xml:"Alias,attr"`
			Entities  []struct {
				Name       string     `xml:"Name,attr"`
				Properties []property `xml:"Property"`
			} `xml:"EntityType"`
			Blocks []struct {
				Target      string       `xml:"Target,attr"`
				Annotations []annotation `xml:"Annotation"`
			} `xml:"Annotations"`
		} `xml:"DataServices>Schema"`
	}
	if err := xml.Unmarshal(data, &doc); err != nil {
		return err
	}
	match := func(a []annotation) bool {
		for _, v := range a {
			if (v.Term == "Org.OData.Core.V1.MediaType" || v.Term == "Core.MediaType") && (v.Attr == "image/svg+xml" || v.Element == "image/svg+xml") {
				return true
			}
		}
		return false
	}
	targets := map[string]bool{}
	for _, sc := range doc.Schemas {
		for _, e := range sc.Entities {
			if e.Name == "CompanyInfo" {
				for _, p := range e.Properties {
					if p.Name == "Logo" && p.Type == "Edm.Binary" {
						if match(p.Annotations) {
							return nil
						}
						targets[sc.Namespace+".CompanyInfo/Logo"] = true
						if sc.Alias != "" {
							targets[sc.Alias+".CompanyInfo/Logo"] = true
						}
					}
				}
			}
		}
	}
	for _, sc := range doc.Schemas {
		for _, b := range sc.Blocks {
			if targets[b.Target] && match(b.Annotations) {
				return nil
			}
		}
	}
	return fmt.Errorf("reference CompanyInfo/Logo must declare Core.MediaType=image/svg+xml")
}
