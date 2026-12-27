package framework

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"strings"
)

func MultipartBatchContractTests(version, spec string) *TestSuite {
	suite := NewTestSuite("Multipart batch contract ("+version+")", "Parse actual ordered MIME responses and check error and async preference semantics.", spec)
	for _, tc := range []struct {
		name                     string
		missing, continueOnError bool
		statuses                 []int
	}{
		{"ordered_reads", false, false, []int{200, 200}},
		{"stop_after_error", true, false, []int{200, 404}},
		{"continue_after_error", true, true, []int{200, 404, 200}},
	} {
		suite.AddTestWithCapabilities(tc.name, tc.name, []RequiredCapability{Require(CapBatch, ""), Require(CapRead, "Products")}, func(ctx *TestContext) error {
			max := Header{Key: "OData-MaxVersion", Value: version}
			r, e := ctx.GET("/Products?$orderby=Name&$top=2&$select=ID,Name", max)
			if e != nil {
				return e
			}
			rows, e := ctx.ParseEntityCollection(r)
			if e != nil || len(rows) != 2 {
				return fmt.Errorf("need two products")
			}
			ids := []string{fmt.Sprint(rows[0]["ID"]), fmt.Sprint(rows[1]["ID"])}
			if ids[0] == "" || ids[1] == "" || ids[0] == ids[1] {
				return fmt.Errorf("invalid fixture ids")
			}
			paths := []string{"/Products(" + ids[0] + ")"}
			if tc.missing {
				paths = append(paths, "/Products(00000000-0000-0000-0000-000000000000)")
			}
			paths = append(paths, "/Products("+ids[1]+")")
			lines := []string{}
			for i, path := range paths {
				lines = append(lines, "--ordered_boundary", "Content-Type: application/http", "Content-Transfer-Encoding: binary", "", "GET "+path+" HTTP/1.1", "Accept: application/json")
				if i == 0 {
					lines = append(lines, "Prefer: respond-async")
				}
				lines = append(lines, "", "")
			}
			lines = append(lines, "--ordered_boundary--", "")
			headers := []Header{max}
			if tc.continueOnError {
				headers = append(headers, Header{Key: "Prefer", Value: "odata.continue-on-error"})
			}
			response, e := ctx.POSTRaw("/$batch", []byte(strings.Join(lines, "\r\n")), "multipart/mixed; boundary=ordered_boundary", headers...)
			if e != nil {
				return e
			}
			if e = ctx.AssertStatusCode(response, 200); e != nil {
				return e
			}
			if e = ctx.AssertHeader(response, "OData-Version", version); e != nil {
				return e
			}
			media, params, e := mime.ParseMediaType(response.Headers.Get("Content-Type"))
			if e != nil || media != "multipart/mixed" || params["boundary"] == "" {
				return fmt.Errorf("invalid batch content type")
			}
			reader := multipart.NewReader(bytes.NewReader(response.Body), params["boundary"])
			successes := 0
			for i, status := range tc.statuses {
				part, e := reader.NextPart()
				if e != nil {
					return fmt.Errorf("missing response part %d: %w", i, e)
				}
				if part.Header.Get("Content-Type") != "application/http" {
					return fmt.Errorf("invalid MIME content type for part %d", i)
				}
				inner, e := http.ReadResponse(bufio.NewReader(part), nil)
				if e != nil {
					return e
				}
				body, e := io.ReadAll(inner.Body)
				inner.Body.Close()
				part.Close()
				if e != nil {
					return e
				}
				if inner.StatusCode != status {
					return fmt.Errorf("part %d status %d, want %d", i, inner.StatusCode, status)
				}
				if status == 200 {
					var value map[string]interface{}
					if e = json.Unmarshal(body, &value); e != nil {
						return e
					}
					if value["ID"] != ids[successes] {
						return fmt.Errorf("part %d returned wrong identity", i)
					}
					if inner.Header.Get("Preference-Applied") == "respond-async" {
						return fmt.Errorf("batch part incorrectly applied respond-async")
					}
					successes++
				} else {
					var failure map[string]interface{}
					if e = json.Unmarshal(body, &failure); e != nil || failure["error"] == nil {
						return fmt.Errorf("part %d missing OData error", i)
					}
				}
			}
			if _, e = reader.NextPart(); e != io.EOF {
				return fmt.Errorf("unexpected extra response part: %v", e)
			}
			return nil
		})
	}
	return suite
}
