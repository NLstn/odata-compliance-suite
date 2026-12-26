package framework

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"mime"
	"net/url"
	"slices"
	"strings"
)

// MetadataRequestTests checks the service document and metadata negotiation
// under an explicit response version. The suite's reference model is fixed;
// links outside this service are not followed.
func MetadataRequestTests(version, spec string) *TestSuite {
	suite := NewTestSuite("11.1 Metadata Requests ("+version+")", "Verify the service root and metadata document representations.", spec)
	request := func(ctx *TestContext, path, accept, charset string) (*HTTPResponse, error) {
		headers := []Header{{Key: "OData-MaxVersion", Value: version}}
		if accept != "" {
			headers = append(headers, Header{Key: "Accept", Value: accept})
		}
		if charset != "" {
			headers = append(headers, Header{Key: "Accept-Charset", Value: charset})
		}
		return ctx.GET(path, headers...)
	}
	type model struct {
		XMLName    xml.Name `xml:"Edmx"`
		Containers []struct {
			Sets []struct {
				Name string `xml:"Name,attr"`
			} `xml:"EntitySet"`
			Singletons []struct {
				Name string `xml:"Name,attr"`
			} `xml:"Singleton"`
			Functions []struct {
				Name    string `xml:"Name,attr"`
				Include bool   `xml:"IncludeInServiceDocument,attr"`
			} `xml:"FunctionImport"`
		} `xml:"DataServices>Schema>EntityContainer"`
	}
	metadata := func(ctx *TestContext, path, accept, charset string) (*model, error) {
		resp, err := request(ctx, path, accept, charset)
		if err != nil {
			return nil, err
		}
		if err := ctx.AssertStatusCode(resp, 200); err != nil {
			return nil, err
		}
		if err := ctx.AssertHeader(resp, "OData-Version", version); err != nil {
			return nil, err
		}
		media, _, err := mime.ParseMediaType(resp.Headers.Get("Content-Type"))
		if err != nil || media != "application/xml" {
			return nil, fmt.Errorf("expected application/xml metadata, got %q", resp.Headers.Get("Content-Type"))
		}
		var doc model
		if err := xml.Unmarshal(resp.Body, &doc); err != nil {
			return nil, err
		}
		if doc.XMLName.Space != "http://docs.oasis-open.org/odata/ns/edmx" || len(doc.Containers) != 1 {
			return nil, fmt.Errorf("expected Edmx and exactly one reference entity container")
		}
		return &doc, nil
	}
	suite.AddTest("default_xml", "GET $metadata without a format preference returns XML", func(ctx *TestContext) error { _, err := metadata(ctx, "/$metadata", "", ""); return err })
	suite.AddTest("explicit_xml", "Explicit XML media type returns XML metadata", func(ctx *TestContext) error { _, err := metadata(ctx, "/$metadata", "application/xml", ""); return err })
	suite.AddTest("format_overrides_accept", "$format=xml overrides a conflicting Accept preference", func(ctx *TestContext) error {
		_, err := metadata(ctx, "/$metadata?$format=xml", "application/json", "")
		return err
	})
	suite.AddTest("metadata_unsupported_parameter", "Unsupported format parameter is rejected", func(ctx *TestContext) error {
		resp, err := request(ctx, "/$metadata", "application/xml;unsupported-example=1", "")
		if err != nil {
			return err
		}
		return ctx.AssertStatusCode(resp, 406)
	})
	suite.AddTest("metadata_unsupported_format", "An explicitly requested unavailable representation is rejected", func(ctx *TestContext) error {
		resp, err := request(ctx, "/$metadata?$format=application/pdf", "application/xml", "")
		if err != nil {
			return err
		}
		return ctx.AssertStatusCode(resp, 406)
	})
	suite.AddTest("metadata_charset_override", "Accept-Charset overrides the media range's charset", func(ctx *TestContext) error {
		_, err := metadata(ctx, "/$metadata", "application/xml;charset=iso-8859-1", "utf-8")
		return err
	})
	suite.AddTest("metadata_charset_exclusion", "No available UTF-8 metadata representation satisfies an explicit charset exclusion", func(ctx *TestContext) error {
		resp, err := request(ctx, "/$metadata", "application/xml", "utf-8;q=0,*;q=0")
		if err != nil {
			return err
		}
		return ctx.AssertStatusCode(resp, 406)
	})
	suite.AddTest("metadata_accept_exclusion", "Explicit exclusion of XML and JSON overrides wildcard", func(ctx *TestContext) error {
		resp, err := request(ctx, "/$metadata", "application/xml;q=0,application/json;q=0,*/*;q=1", "")
		if err != nil {
			return err
		}
		return ctx.AssertStatusCode(resp, 406)
	})
	suite.AddTest("service_document_model", "Service root lists all eligible model entries, with correct kinds and usable fixture links", func(ctx *TestContext) error {
		doc, err := metadata(ctx, "/$metadata", "application/xml", "")
		if err != nil {
			return err
		}
		expected := map[string]string{}
		for _, s := range doc.Containers[0].Sets {
			expected[s.Name] = "EntitySet"
		}
		for _, s := range doc.Containers[0].Singletons {
			expected[s.Name] = "Singleton"
		}
		for _, f := range doc.Containers[0].Functions {
			if f.Include {
				expected[f.Name] = "FunctionImport"
			}
		}
		fixtures := []string{"Products", "Categories", "ProductDescriptions", "MediaItems", "ReadOnlyItems", "DecimalSamples", "Company"}
		for _, name := range fixtures {
			if _, ok := expected[name]; !ok {
				return fmt.Errorf("metadata missing reference fixture %s", name)
			}
		}
		resp, err := request(ctx, "/", "application/json", "")
		if err != nil {
			return err
		}
		if err = ctx.AssertStatusCode(resp, 200); err != nil {
			return err
		}
		if err = ctx.AssertHeader(resp, "OData-Version", version); err != nil {
			return err
		}
		med, _, err := mime.ParseMediaType(resp.Headers.Get("Content-Type"))
		if err != nil || med != "application/json" {
			return fmt.Errorf("service document media type %q", resp.Headers.Get("Content-Type"))
		}
		var body struct {
			Value []struct {
				Name string          `json:"name"`
				Kind json.RawMessage `json:"kind"`
				URL  string          `json:"url"`
			} `json:"value"`
		}
		if err = ctx.GetJSON(resp, &body); err != nil {
			return err
		}
		if body.Value == nil {
			return fmt.Errorf("service document value is not an array")
		}
		base, err := url.Parse(strings.TrimRight(ctx.ServerURL(), "/") + "/")
		if err != nil {
			return err
		}
		found := map[string]bool{}
		for _, entry := range body.Value {
			if entry.Name == "" || entry.URL == "" {
				return fmt.Errorf("service document entry missing name or url")
			}
			if found[entry.Name] {
				return fmt.Errorf("duplicate service document entry %s", entry.Name)
			}
			found[entry.Name] = true
			kind := "EntitySet"
			if entry.Kind != nil {
				if err := json.Unmarshal(entry.Kind, &kind); err != nil || string(entry.Kind) == "null" {
					return fmt.Errorf("%s has non-string kind", entry.Name)
				}
			}
			if wanted, ok := expected[entry.Name]; ok && kind != wanted {
				return fmt.Errorf("%s has kind %q, want %q", entry.Name, kind, wanted)
			}
			// Only follow the selected local fixture links, not arbitrary URLs advertised by a server.
			if !slices.Contains(fixtures, entry.Name) {
				continue
			}
			u, err := base.Parse(entry.URL)
			if err != nil {
				return err
			}
			if u.Scheme != base.Scheme || u.Host != base.Host || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.Path != base.Path+entry.Name {
				return fmt.Errorf("%s does not resolve to its reference resource", entry.Name)
			}
			got, err := request(ctx, "/"+entry.Name, "application/json", "")
			if err != nil {
				return err
			}
			if err = ctx.AssertStatusCode(got, 200); err != nil {
				return err
			}
			var data map[string]interface{}
			if err = ctx.GetJSON(got, &data); err != nil {
				return err
			}
			if entry.Name != "Company" {
				if v, ok := data["value"].([]interface{}); !ok || len(v) == 0 {
					return fmt.Errorf("%s link did not return seeded collection", entry.Name)
				}
			} else if _, ok := data["Name"].(string); !ok {
				return fmt.Errorf("Company link did not return singleton")
			}
		}
		for name := range expected {
			if !found[name] {
				return fmt.Errorf("eligible metadata entry %s is absent from service document", name)
			}
		}
		return nil
	})
	suite.AddTest("service_document_excluded_json", "Explicit JSON exclusion prevents use of the JSON service document", func(ctx *TestContext) error {
		resp, err := request(ctx, "/", "application/json;q=0,*/*;q=1", "")
		if err != nil {
			return err
		}
		if resp.StatusCode == 406 {
			return nil
		}
		if err := ctx.AssertStatusCode(resp, 200); err != nil {
			return err
		}
		media, _, err := mime.ParseMediaType(resp.Headers.Get("Content-Type"))
		if err != nil || media == "application/json" {
			return fmt.Errorf("JSON explicitly excluded but received %q", resp.Headers.Get("Content-Type"))
		}
		// A service offering AtomPub may choose it via the wildcard.
		if media != "application/atomsvc+xml" {
			return fmt.Errorf("unexpected service document format %q", media)
		}
		var atom struct {
			XMLName xml.Name `xml:"service"`
		}
		if err := xml.Unmarshal(resp.Body, &atom); err != nil {
			return err
		}
		if atom.XMLName.Space != "http://www.w3.org/2007/app" {
			return fmt.Errorf("not an AtomPub service document")
		}
		return nil
	})
	suite.AddTest("service_document_explicit_unsupported_format", "An Atom entity representation is not a service document format", func(ctx *TestContext) error {
		for _, test := range []struct{ path, accept string }{{"/", "application/atom+xml"}, {"/?$format=application%2Fatom%2Bxml", "application/json"}} {
			resp, err := request(ctx, test.path, test.accept, "")
			if err != nil {
				return err
			}
			if err = ctx.AssertStatusCode(resp, 406); err != nil {
				return err
			}
		}
		return nil
	})
	return suite
}
