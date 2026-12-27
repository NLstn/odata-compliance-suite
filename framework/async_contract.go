package framework

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

func AsyncContractTests(version, spec string) *TestSuite {
	suite := NewTestSuite("Asynchronous completion contract ("+version+")", "Verify completed monitor framing, inner status, and actual resource content.", spec)
	modes := []string{"application/json", "application/http"}
	if version == "4.0" {
		modes = append(modes, "")
	}
	for _, accept := range modes {
		for _, operation := range []string{"read", "create", "missing"} {
			id := operation + "_" + strings.TrimPrefix(accept, "application/")
			if accept == "" {
				id = operation + "_default"
			}
			required := []RequiredCapability{Require(CapRead, "Products")}
			if operation == "create" {
				required = append(required, Require(CapInsert, "Products"), Require(CapDelete, "Products"))
			}
			suite.AddTestWithCapabilities(id, "Async "+operation+" with monitor Accept "+accept, required, func(ctx *TestContext) error {
				max := Header{Key: "OData-MaxVersion", Value: version}
				var initial *HTTPResponse
				var err error
				const name = "Async Contract Fixture"
				headers := []Header{max, {Key: "Prefer", Value: "respond-async"}, {Key: "Accept", Value: "application/json"}}
				innerStatus := http.StatusOK
				switch operation {
				case "read":
					initial, err = ctx.GET("/Products?$orderby=Name&$top=1", headers...)
				case "create":
					innerStatus = http.StatusCreated
					initial, err = ctx.POST("/Products", map[string]interface{}{"Name": name, "Price": 15, "Status": 1}, headers...)
				case "missing":
					innerStatus = http.StatusNotFound
					initial, err = ctx.GET("/Products(00000000-0000-0000-0000-000000000000)", headers...)
				}
				if err != nil {
					return err
				}
				if initial.StatusCode == innerStatus {
					return ctx.Skip("service chose synchronous processing")
				}
				if err = ctx.AssertStatusCode(initial, 202); err != nil {
					return err
				}
				if version == "4.0" && len(initial.Body) != 0 {
					return fmt.Errorf("4.0 initial 202 must be empty")
				}
				base, err := url.Parse(ctx.ServerURL() + "/")
				if err != nil {
					return err
				}
				monitorHeaders := []Header{max}
				if accept != "" {
					monitorHeaders = append(monitorHeaders, Header{Key: "Accept", Value: accept})
				}
				var final *HTTPResponse
				location := initial.Headers.Get("Location")
				for i := 0; i < 100; i++ {
					link, err := url.Parse(location)
					if err != nil || location == "" {
						return fmt.Errorf("202 missing valid monitor Location")
					}
					resolved := base.ResolveReference(link)
					if resolved.Scheme != base.Scheme || resolved.Host != base.Host {
						return fmt.Errorf("monitor Location outside reference service")
					}
					final, err = ctx.GETNextLink(resolved.String(), monitorHeaders...)
					if err != nil {
						return err
					}
					if final.StatusCode != 202 {
						break
					}
					if version == "4.0" && len(final.Body) != 0 {
						return fmt.Errorf("4.0 pending 202 must be empty")
					}
					location = final.Headers.Get("Location")
					time.Sleep(20 * time.Millisecond)
				}
				if final == nil || final.StatusCode == 202 {
					return fmt.Errorf("monitor did not complete within polling window")
				}
				if err = ctx.AssertStatusCode(final, 200); err != nil {
					return err
				}
				if err = ctx.AssertHeader(final, "OData-Version", version); err != nil {
					return err
				}
				envelope := accept == "application/http" || (version == "4.0" && accept == "")
				body := final.Body
				resultHeaders := final.Headers
				if envelope {
					media, _, err := mime.ParseMediaType(final.Headers.Get("Content-Type"))
					if err != nil || media != "application/http" {
						return fmt.Errorf("completed monitor must contain application/http envelope, got %q", final.Headers.Get("Content-Type"))
					}
					inner, err := http.ReadResponse(bufio.NewReader(bytes.NewReader(body)), nil)
					if err != nil {
						return fmt.Errorf("parse embedded response: %w", err)
					}
					defer inner.Body.Close()
					if inner.StatusCode != innerStatus {
						return fmt.Errorf("inner status %d, want %d", inner.StatusCode, innerStatus)
					}
					body, err = io.ReadAll(inner.Body)
					if err != nil {
						return err
					}
					resultHeaders = inner.Header
				}
				if version != "4.0" || !envelope {
					if final.Headers.Get("AsyncResult") != strconv.Itoa(innerStatus) {
						return fmt.Errorf("AsyncResult %q, want %d", final.Headers.Get("AsyncResult"), innerStatus)
					}
				} else if final.Headers.Get("AsyncResult") != "" {
					return fmt.Errorf("4.0 HTTP envelope must not use AsyncResult")
				}
				result := &HTTPResponse{StatusCode: innerStatus, Headers: resultHeaders, Body: body}
				switch operation {
				case "read":
					items, err := ctx.ParseEntityCollection(result)
					if err != nil || len(items) != 1 {
						return fmt.Errorf("expected exactly one result: %v", err)
					}
					sync, err := ctx.GET("/Products?$orderby=Name&$top=1", max)
					if err != nil {
						return err
					}
					expected, err := ctx.ParseEntityCollection(sync)
					if err != nil || len(expected) != 1 || items[0]["ID"] != expected[0]["ID"] {
						return fmt.Errorf("async returned wrong resource")
					}
				case "create":
					var entity map[string]interface{}
					if err = ctx.GetJSON(result, &entity); err != nil {
						return err
					}
					key, _ := entity["ID"].(string)
					if key == "" || entity["Name"] != name || entity["Price"] != 15.0 || resultHeaders.Get("Location") == "" {
						return fmt.Errorf("wrong async create representation")
					}
					p := "/Products(" + key + ")"
					defer func() { _, _ = ctx.DELETE(p, max, Header{Key: "If-Match", Value: "*"}) }()
					read, err := ctx.GET(p, max)
					if err != nil {
						return err
					}
					var persisted map[string]interface{}
					if err = ctx.GetJSON(read, &persisted); err != nil {
						return err
					}
					if persisted["ID"] != key || persisted["Name"] != name {
						return fmt.Errorf("async create result not persisted")
					}
				case "missing":
					if err = ctx.AssertODataError(result, 404, ""); err != nil {
						return err
					}
				}
				return nil
			})
		}
	}
	return suite
}
