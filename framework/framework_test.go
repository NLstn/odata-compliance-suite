package framework_test

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/nlstn/odata-compliance-suite/framework"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestSuiteRunFailsClosedWhenReseedFails(t *testing.T) {
	client := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if req.Method != http.MethodPost || req.URL.Path != "/Reseed" {
			t.Errorf("unexpected request %s %s", req.Method, req.URL.Path)
		}
		return &http.Response{
			StatusCode: http.StatusInternalServerError,
			Header:     make(http.Header),
			Body:       io.NopCloser(strings.NewReader("reseed unavailable")),
			Request:    req,
		}, nil
	})}

	suite := framework.NewTestSuite("setup", "setup", "https://example.test/spec")
	suite.ServerURL = "http://example.test"
	suite.Client = client
	suite.Out = io.Discard
	suite.Quiet = true
	testRan := false
	suite.AddTest("would_run", "would run", func(*framework.TestContext) error {
		testRan = true
		return nil
	})

	err := suite.Run()
	if err == nil || !strings.Contains(err.Error(), "could not reseed reference data") {
		t.Fatalf("Run() error = %v, want reseed setup failure", err)
	}
	if testRan {
		t.Fatal("test body ran against stale data after reseed failed")
	}
	if suite.Results.Total != 1 || suite.Results.Failed != 1 || suite.Results.Passed != 0 {
		t.Fatalf("unexpected results: %+v", suite.Results)
	}
	if len(suite.Results.Details) != 1 || !strings.Contains(suite.Results.Details[0].Error, "suite setup failed") {
		t.Fatalf("unexpected failure details: %+v", suite.Results.Details)
	}
}

func TestSuiteRunGatesCapabilitiesPerTest(t *testing.T) {
	client := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if req.Method != http.MethodPost || req.URL.Path != "/Reseed" {
			t.Errorf("unexpected request %s %s", req.Method, req.URL.Path)
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     make(http.Header),
			Body:       io.NopCloser(strings.NewReader(`{}`)),
			Request:    req,
		}, nil
	})}

	profile := framework.NewCapabilityProfile()
	profile.SetEntitySetCap("Products", framework.CapSort, false)

	suite := framework.NewTestSuite("mixed", "mixed", "https://example.test/spec")
	suite.ServerURL = "http://example.test"
	suite.Client = client
	suite.Out = io.Discard
	suite.Quiet = true
	suite.Capabilities = profile

	selectRan := false
	sortRan := false
	suite.AddTestWithCapabilities("select", "select", []framework.RequiredCapability{
		framework.Require(framework.CapSelect, "Products"),
	}, func(*framework.TestContext) error {
		selectRan = true
		return nil
	})
	suite.AddTestWithCapabilities("sort", "sort", []framework.RequiredCapability{
		framework.Require(framework.CapSort, "Products"),
	}, func(*framework.TestContext) error {
		sortRan = true
		return nil
	})

	if err := suite.Run(); err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if !selectRan || sortRan {
		t.Fatalf("selectRan=%v sortRan=%v, want true/false", selectRan, sortRan)
	}
	if suite.Results.Passed != 1 || suite.Results.Skipped != 1 || suite.Results.Failed != 0 {
		t.Fatalf("unexpected results: %+v", suite.Results)
	}
}

func TestSuiteRunDoesNotReseedWhenAllPerTestCapabilitiesAreUnsupported(t *testing.T) {
	client := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		t.Fatalf("unexpected request %s %s", req.Method, req.URL.Path)
		return nil, nil
	})}

	profile := framework.NewCapabilityProfile()
	profile.SetEntitySetCap("Products", framework.CapSelect, false)

	suite := framework.NewTestSuite("gated", "gated", "https://example.test/spec")
	suite.ServerURL = "http://example.test"
	suite.Client = client
	suite.Out = io.Discard
	suite.Quiet = true
	suite.Capabilities = profile
	suite.AddTestWithCapabilities("select", "select", []framework.RequiredCapability{
		framework.Require(framework.CapSelect, "Products"),
	}, func(*framework.TestContext) error {
		t.Fatal("gated test ran")
		return nil
	})

	if err := suite.Run(); err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if suite.Results.Skipped != 1 || suite.Results.Total != 1 {
		t.Fatalf("unexpected results: %+v", suite.Results)
	}
}

func TestRequestPreservesRepeatedODataVersionHeaders(t *testing.T) {
	var versions []string
	client := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if req.URL.Path == "/Reseed" {
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     make(http.Header),
				Body:       io.NopCloser(strings.NewReader(`{}`)),
				Request:    req,
			}, nil
		}
		versions = req.Header.Values("OData-Version")
		return &http.Response{
			StatusCode: http.StatusBadRequest,
			Header:     make(http.Header),
			Body:       io.NopCloser(strings.NewReader(`{}`)),
			Request:    req,
		}, nil
	})}

	suite := framework.NewTestSuite("headers", "headers", "https://example.test/spec")
	suite.ServerURL = "http://example.test"
	suite.Client = client
	suite.Out = io.Discard
	suite.Quiet = true
	suite.AddTest("repeated", "repeated", func(ctx *framework.TestContext) error {
		_, err := ctx.POST("/Products", map[string]interface{}{},
			framework.Header{Key: "OData-Version", Value: "4.0"},
			framework.Header{Key: "OData-Version", Value: "4.01"},
		)
		return err
	})

	if err := suite.Run(); err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if len(versions) != 2 || versions[0] != "4.0" || versions[1] != "4.01" {
		t.Fatalf("OData-Version values = %v, want [4.0 4.01]", versions)
	}
}

func TestAssertEntityOnlyAllowedFieldsIgnoresODataAnnotationsButCatchesLeaks(t *testing.T) {
	client := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     make(http.Header),
			Body:       io.NopCloser(strings.NewReader(`{}`)),
			Request:    req,
		}, nil
	})}

	suite := framework.NewTestSuite("select-completeness", "select-completeness", "https://example.test/spec")
	suite.ServerURL = "http://example.test"
	suite.Client = client
	suite.Out = io.Discard
	suite.Quiet = true

	// Control and property annotations are metadata, not structural
	// properties subject to $select, and must be exempt from the allow-list.
	entityWithAnnotations := map[string]interface{}{
		"ID":                        "1",
		"Name":                      "Widget",
		"@odata.id":                 "http://example.test/Products(1)",
		"@odata.etag":               `W/"1"`,
		"Photo@odata.mediaReadLink": "http://example.test/Products(1)/Photo",
	}
	// A genuinely unselected structural property must still be caught.
	entityWithLeak := map[string]interface{}{
		"ID":          "1",
		"Name":        "Widget",
		"Description": "unselected property that leaked through",
	}

	var errAnnotations, errLeak error
	suite.AddTest("check", "check", func(ctx *framework.TestContext) error {
		errAnnotations = ctx.AssertEntityOnlyAllowedFields(entityWithAnnotations, "ID", "Name")
		errLeak = ctx.AssertEntityOnlyAllowedFields(entityWithLeak, "ID", "Name")
		return nil
	})

	if err := suite.Run(); err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if errAnnotations != nil {
		t.Fatalf("control/property annotations should be exempt, got error: %v", errAnnotations)
	}
	if errLeak == nil {
		t.Fatal("expected an error for the unselected structural property leak, got nil")
	}
}

func TestRequestDefaultsToSuiteMaximumVersion(t *testing.T) {
	for _, version := range []string{"", "4.0", "4.01", "4.02"} {
		t.Run(version, func(t *testing.T) {
			var got []string
			client := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				if req.URL.Path != "/Reseed" {
					got = append(got, req.Header.Get("OData-MaxVersion"))
				}
				return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader("{}")), Request: req}, nil
			})}
			suite := framework.NewTestSuite("version", "version", "https://example.test/spec")
			suite.ServerURL = "http://example.test"
			suite.MaxVersion = version
			suite.Client = client
			suite.Out = io.Discard
			suite.Quiet = true
			suite.AddTest("requests", "requests", func(ctx *framework.TestContext) error {
				if _, err := ctx.GET("/Products"); err != nil {
					return err
				}
				if _, err := ctx.POST("/Products", map[string]interface{}{}, framework.Header{Key: "OData-MaxVersion", Value: "4.0"}); err != nil {
					return err
				}
				_, err := ctx.GETNextLink("http://example.test/Products?$skiptoken=opaque")
				return err
			})
			if err := suite.Run(); err != nil {
				t.Fatal(err)
			}
			if len(got) != 3 || got[0] != version || got[1] != "4.0" || got[2] != version {
				t.Fatalf("maximum versions = %v, want [%s 4.0 %s]", got, version, version)
			}
		})
	}
}
