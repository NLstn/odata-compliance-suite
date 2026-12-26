package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"strings"
	"unicode"
)

//go:embed coverage/spec-sections.json
var specCatalogJSON []byte

//go:embed coverage/reviews.json
var specReviewsJSON []byte

type sectionReview struct {
	Version      string              `json:"version"`
	Document     string              `json:"document"`
	Section      string              `json:"section"`
	Requirements []requirementReview `json:"requirements"`
}
type requirementReview struct {
	Description string   `json:"description"`
	Status      string   `json:"status"`
	Evidence    []string `json:"evidence"`
	Remaining   string   `json:"remaining"`
}

func reviewKey(version, document, section string) string {
	return version + "/" + document + "/" + section
}

func loadReviews() (map[string]sectionReview, error) {
	var reviews []sectionReview
	if err := json.Unmarshal(specReviewsJSON, &reviews); err != nil {
		return nil, err
	}
	index := map[string]sectionReview{}
	for _, review := range reviews {
		key := reviewKey(review.Version, review.Document, review.Section)
		if _, exists := index[key]; exists || len(review.Requirements) == 0 {
			return nil, fmt.Errorf("duplicate or empty review: %s", key)
		}
		index[key] = review
	}
	return index, nil
}

type specDocument struct {
	Version  string        `json:"version"`
	Name     string        `json:"name"`
	URL      string        `json:"url"`
	Aliases  []string      `json:"aliases"`
	Sections []specSection `json:"sections"`
}

type specSection struct {
	Number  string   `json:"number"`
	Title   string   `json:"title"`
	Anchors []string `json:"anchors"`
}

type suiteReference struct {
	Version   string
	Name      string
	URL       string
	Tests     int
	TestNames []string
}

type sectionKey struct {
	Document int
	Section  int
}

// The matrix indexes existing suite references, not individual MUST statements.
// A legacy/misspelled reference may suggest a unique heading by title; it is
// explicitly not counted as a resolved link until the source is corrected.
func identifySection(doc specDocument, fragment string) (int, bool) {
	for i, sec := range doc.Sections {
		for _, anchor := range sec.Anchors {
			if anchor == fragment {
				return i, true
			}
		}
	}
	if fragment == "" {
		return -1, false
	}
	target := normalizeHeading(strings.TrimPrefix(fragment, "sec_"))
	match := -1
	for i, sec := range doc.Sections {
		if normalizeHeading(sec.Title) == target {
			if match >= 0 {
				return -1, false
			}
			match = i
		}
	}
	return match, false
}

func normalizeHeading(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, s)
}

func markdownCell(s string) string {
	s = strings.ReplaceAll(s, "|", "\\|")
	return strings.ReplaceAll(s, "\n", " ")
}

func writeCoverageMatrix(w io.Writer, registry []TestSuiteInfo) error {
	var docs []specDocument
	if err := json.Unmarshal(specCatalogJSON, &docs); err != nil {
		return err
	}
	reviews, err := loadReviews()
	if err != nil {
		return err
	}
	byURL := map[string]int{}
	for i, doc := range docs {
		if doc.Version == "" || doc.Name == "" || doc.URL == "" || len(doc.Sections) == 0 {
			return fmt.Errorf("incomplete specification document: %+v", doc)
		}
		seen := map[string]bool{}
		for _, section := range doc.Sections {
			if section.Number == "" || section.Title == "" || len(section.Anchors) == 0 || seen[section.Number] {
				return fmt.Errorf("invalid section in %s: %+v", doc.URL, section)
			}
			seen[section.Number] = true
		}
		for _, base := range append([]string{doc.URL}, doc.Aliases...) {
			if _, exists := byURL[base]; exists {
				return fmt.Errorf("duplicate specification document URL: %s", base)
			}
			byURL[base] = i
		}
	}
	resolved := map[sectionKey][]suiteReference{}
	candidates := map[sectionKey][]suiteReference{}
	var unresolved, outside []suiteReference
	for _, info := range registry {
		suite := info.Suite()
		ref := suiteReference{Version: info.Version, Name: info.Name, URL: suite.SpecURL, Tests: len(suite.Tests)}
		for _, test := range suite.Tests {
			ref.TestNames = append(ref.TestNames, test.Name)
		}
		u, err := url.Parse(ref.URL)
		if err != nil {
			unresolved = append(unresolved, ref)
			continue
		}
		fragment := u.Fragment
		u.Fragment = ""
		u.RawFragment = ""
		index, found := byURL[u.String()]
		if !found {
			outside = append(outside, ref)
			continue
		}
		// A suite may use a shared or older specification as context. Do not
		// silently credit a different edition with test coverage.
		if docs[index].Version != ref.Version {
			unresolved = append(unresolved, ref)
			continue
		}
		section, exact := identifySection(docs[index], fragment)
		if section < 0 {
			unresolved = append(unresolved, ref)
			continue
		}
		key := sectionKey{index, section}
		if exact {
			resolved[key] = append(resolved[key], ref)
		} else {
			candidates[key] = append(candidates[key], ref)
		}
	}

	var out strings.Builder
	fmt.Fprintln(&out, "# Specification coverage\n\nGenerated by `go run . --coverage-matrix`.")
	fmt.Fprintln(&out, "\nEach section lists registered test cases (suite/test ID). **Reviewed** means the assertions were inspected; it does not mean every obligation is covered or a test passed. **Initial mapping** is inherited from the suite's pinned section reference and still needs case-level review. **Unmapped** means no case has been assigned yet. The [review notes](coverage/reviews.json) record gaps and oracle corrections.")
	for i, doc := range docs {
		fmt.Fprintf(&out, "\n<details>\n<summary>%s · %s</summary>\n\n| Section | Tests |\n| --- | --- |\n", doc.Version, doc.Name)
		for j, sec := range doc.Sections {
			key := sectionKey{i, j}
			var mapped []string
			seen := map[string]bool{}
			add := func(label, id string) {
				if !seen[id] {
					mapped = append(mapped, label+" `"+id+"`")
					seen[id] = true
				}
			}
			if review, ok := reviews[reviewKey(doc.Version, doc.Name, sec.Number)]; ok {
				for _, req := range review.Requirements {
					for _, id := range req.Evidence {
						label := "Reviewed:"
						if req.Status == "gap" {
							label = "Needs correction:"
						}
						add(label, id)
					}
					if req.Status == "no standalone obligation" {
						mapped = append(mapped, "No standalone obligation")
					} else if len(req.Evidence) == 0 {
						mapped = append(mapped, "Review gap")
					}
				}
			}
			for _, ref := range resolved[key] {
				for _, name := range ref.TestNames {
					add("Initial mapping:", ref.Name+"/"+name)
				}
			}
			for _, ref := range candidates[key] {
				for _, name := range ref.TestNames {
					add("Candidate (invalid anchor):", ref.Name+"/"+name)
				}
			}
			if len(mapped) == 0 {
				mapped = append(mapped, "Unmapped")
			}
			fmt.Fprintf(&out, "| [%s](%s#%s) %s | %s |\n", sec.Number, doc.URL, url.PathEscape(sec.Anchors[0]), markdownCell(sec.Title), strings.Join(mapped, "<br>"))
		}
		fmt.Fprintln(&out, "\n</details>")
	}
	if len(unresolved) > 0 {
		writeReferenceTable(&out, "Unresolved or cross-version references (review)", unresolved)
	}
	writeReferenceTable(&out, "Extension and vocabulary references (separate catalog)", outside)
	_, err = io.WriteString(w, out.String())
	return err
}

func writeReferenceTable(out *strings.Builder, heading string, refs []suiteReference) {
	fmt.Fprintf(out, "\n## %s\n\n", heading)
	if len(refs) == 0 {
		fmt.Fprintln(out, "None.")
		return
	}
	fmt.Fprintln(out, "| Version | Reference | Tests |\n| --- | --- | --- |")
	for _, ref := range refs {
		var entries []string
		for _, name := range ref.TestNames {
			entries = append(entries, "`"+ref.Name+"/"+name+"`")
		}
		fmt.Fprintf(out, "| %s | %s | %s |\n", ref.Version, markdownCell(ref.URL), strings.Join(entries, "<br>"))
	}
}
