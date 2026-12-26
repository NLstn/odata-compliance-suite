package main

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/nlstn/odata-compliance-suite/framework"
)

func TestIdentifySection(t *testing.T) {
	doc := specDocument{Sections: []specSection{
		{Number: "8.1.5", Title: "Header OData-Version", Anchors: []string{"_Header_OData-Version", "_Toc123"}},
		{Number: "8.1.6", Title: "Header Content-ID", Anchors: []string{"_Header_Content-ID"}},
	}}
	for _, tt := range []struct {
		fragment string
		want     int
		exact    bool
	}{
		{"_Toc123", 0, true},
		{"sec_HeaderODataVersion", 0, false},
		{"", -1, false},
		{"sec_NotReal", -1, false},
	} {
		got, exact := identifySection(doc, tt.fragment)
		if got != tt.want || exact != tt.exact {
			t.Errorf("%s: got (%d,%t), want (%d,%t)", tt.fragment, got, exact, tt.want, tt.exact)
		}
	}
	doc.Sections = append(doc.Sections, doc.Sections[0])
	if got, _ := identifySection(doc, "sec_HeaderODataVersion"); got != -1 {
		t.Errorf("ambiguous candidate must not resolve: %d", got)
	}
}

func TestRegistryVersionSelection(t *testing.T) {
	all := registeredTestSuites("all")
	seen := map[string]bool{}
	for _, info := range all {
		key := info.Version + "/" + info.Name
		if seen[key] {
			t.Errorf("duplicate registration %s", key)
		}
		seen[key] = true
		if len(info.Suite().Tests) == 0 {
			t.Errorf("suite has no tests: %s", key)
		}
	}
	n := 0
	for _, version := range []string{"4.0", "4.01", "4.02", "vocabularies"} {
		subset := registeredTestSuites(version)
		if len(subset) == 0 {
			t.Fatalf("no suites for %s", version)
		}
		for _, info := range subset {
			if info.Version != version || !seen[version+"/"+info.Name] {
				t.Errorf("unexpected suite in %s: %+v", version, info)
			}
		}
		n += len(subset)
	}
	if n != len(all) {
		t.Errorf("individual selection returned %d suites; all returned %d", n, len(all))
	}
}

func TestCoverageMatrixDoesNotCreditCrossVersion(t *testing.T) {
	var docs []specDocument
	if err := json.Unmarshal(specCatalogJSON, &docs); err != nil {
		t.Fatal(err)
	}
	doc := docs[0]
	ref := doc.URL + "#" + doc.Sections[0].Anchors[0]
	registry := []TestSuiteInfo{
		{Version: "4.02", Name: "foreign_reference", Suite: func() *framework.TestSuite {
			s := framework.NewTestSuite("foreign_reference", "", ref)
			s.AddTest("must_not_execute", "", func(*framework.TestContext) error { t.Fatal("report executed a test"); return nil })
			return s
		}},
	}
	var out bytes.Buffer
	if err := writeCoverageMatrix(&out, registry); err != nil {
		t.Fatal(err)
	}
	before, after, ok := strings.Cut(out.String(), "## Unresolved or cross-version references (review)")
	if !ok || strings.Contains(before, "foreign_reference") || !strings.Contains(after, "foreign_reference") {
		t.Fatal("foreign edition was credited or not reported")
	}
}

func TestGeneratedCoverageIsCurrent(t *testing.T) {
	var out bytes.Buffer
	if err := writeCoverageMatrix(&out, registeredTestSuites("all")); err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("SPEC_COVERAGE.md")
	if err != nil {
		t.Fatal(err)
	}
	// Git may check out the generated Markdown with CRLF on Windows.
	if !bytes.Equal(out.Bytes(), bytes.ReplaceAll(want, []byte("\r\n"), []byte("\n"))) {
		t.Fatal("SPEC_COVERAGE.md is stale; run go run . --coverage-matrix > SPEC_COVERAGE.md")
	}
}

func TestCoreSuiteReferencesArePinnedAndResolve(t *testing.T) {
	var docs []specDocument
	if err := json.Unmarshal(specCatalogJSON, &docs); err != nil {
		t.Fatal(err)
	}
	for _, info := range registeredTestSuites("all") {
		ref := info.Suite().SpecURL
		// Extension/vocabulary documents have their own versions and catalog
		// audit. Do not silently exclude arbitrary unknown core URLs.
		if info.Version == "vocabularies" || strings.HasPrefix(ref, "https://docs.oasis-open.org/odata/odata-data-aggregation-ext/") {
			continue
		}
		base, fragment, ok := strings.Cut(ref, "#")
		if !ok {
			t.Errorf("%s/%s: missing section anchor", info.Version, info.Name)
			continue
		}
		found := false
		for _, doc := range docs {
			if doc.Version == info.Version && doc.URL == base {
				_, found = identifySection(doc, fragment)
				break
			}
		}
		if !found {
			t.Errorf("%s/%s: reference must use a pinned same-edition section: %s", info.Version, info.Name, ref)
		}
	}
}

func TestReviewLedgerReferencesRegisteredCases(t *testing.T) {
	var docs []specDocument
	if err := json.Unmarshal(specCatalogJSON, &docs); err != nil {
		t.Fatal(err)
	}
	reviews, err := loadReviews()
	if err != nil {
		t.Fatal(err)
	}
	sections := map[string]bool{}
	for _, doc := range docs {
		for _, sec := range doc.Sections {
			sections[reviewKey(doc.Version, doc.Name, sec.Number)] = true
		}
	}
	cases := map[string]bool{}
	for _, info := range registeredTestSuites("all") {
		for _, test := range info.Suite().Tests {
			cases[info.Version+"/"+info.Name+"/"+test.Name] = true
		}
	}
	for key, review := range reviews {
		if !sections[key] {
			t.Errorf("unknown section: %s", key)
		}
		for _, req := range review.Requirements {
			if req.Description == "" || req.Remaining == "" {
				t.Errorf("incomplete requirement review: %s", key)
			}
			switch req.Status {
			case "no standalone obligation":
				if len(req.Evidence) != 0 {
					t.Errorf("non-testable section %s has evidence", key)
				}
			case "covered", "partial":
				if len(req.Evidence) == 0 {
					t.Errorf("review %s requires specific test evidence", key)
				}
			case "gap":
			default:
				t.Errorf("unknown review status %q for %s", req.Status, key)
			}
			for _, evidence := range req.Evidence {
				if !cases[review.Version+"/"+evidence] {
					t.Errorf("review %s cites missing or cross-edition case %s", key, evidence)
				}
			}
		}
	}
}
