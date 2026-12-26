package v4_0

import (
	"encoding/xml"
	"fmt"
	"strings"

	"github.com/nlstn/odata-compliance-suite/framework"
)

// entitySetConcurrencyDeclared checks the actual entity-set term, not the
// entity type or obsolete CSDL property ConcurrencyMode. The collection may
// be empty: that hides the ETag inputs without making concurrency optional.
func entitySetConcurrencyDeclared(ctx *framework.TestContext, entitySet string) (bool, error) {
	resp, err := ctx.GET("/$metadata")
	if err != nil {
		return false, err
	}
	if err := ctx.AssertStatusCode(resp, 200); err != nil {
		return false, err
	}
	return concurrencyDeclaredInMetadata(resp.Body, entitySet)
}

func concurrencyDeclaredInMetadata(body []byte, entitySet string) (bool, error) {
	type annotation struct {
		Term string `xml:"Term,attr"`
	}
	var doc struct {
		References []struct {
			Includes []struct {
				Namespace string `xml:"Namespace,attr"`
				Alias     string `xml:"Alias,attr"`
			} `xml:"Include"`
		} `xml:"Reference"`
		Schemas []struct {
			Namespace  string `xml:"Namespace,attr"`
			Alias      string `xml:"Alias,attr"`
			Containers []struct {
				Name string `xml:"Name,attr"`
				Sets []struct {
					Name        string       `xml:"Name,attr"`
					Annotations []annotation `xml:"Annotation"`
				} `xml:"EntitySet"`
			} `xml:"EntityContainer"`
			Annotations []struct {
				Target      string       `xml:"Target,attr"`
				Annotations []annotation `xml:"Annotation"`
			} `xml:"Annotations"`
		} `xml:"DataServices>Schema"`
	}
	if err := xml.Unmarshal(body, &doc); err != nil {
		return false, fmt.Errorf("parse metadata: %w", err)
	}
	aliases := map[string]string{}
	for _, ref := range doc.References {
		for _, include := range ref.Includes {
			if include.Alias != "" {
				aliases[include.Alias] = include.Namespace
			}
		}
	}
	for _, schema := range doc.Schemas {
		if schema.Alias != "" {
			aliases[schema.Alias] = schema.Namespace
		}
	}
	expand := func(qualified string) string {
		prefix, rest, ok := strings.Cut(qualified, ".")
		if ns := aliases[prefix]; ok && ns != "" {
			return ns + "." + rest
		}
		return qualified
	}
	hasTerm := func(annotations []annotation) bool {
		for _, a := range annotations {
			if expand(a.Term) == "Org.OData.Core.V1.OptimisticConcurrency" {
				return true
			}
		}
		return false
	}
	targets := map[string]bool{}
	for _, schema := range doc.Schemas {
		for _, container := range schema.Containers {
			for _, set := range container.Sets {
				if set.Name != entitySet {
					continue
				}
				targets[schema.Namespace+"."+container.Name+"/"+set.Name] = true
				if hasTerm(set.Annotations) {
					return true, nil
				}
			}
		}
	}
	if len(targets) == 0 {
		return false, fmt.Errorf("entity set %q not found in metadata", entitySet)
	}
	for _, schema := range doc.Schemas {
		for _, annotations := range schema.Annotations {
			if targets[expand(annotations.Target)] && hasTerm(annotations.Annotations) {
				return true, nil
			}
		}
	}
	return false, nil
}

// ConditionalRequests creates the 11.5.1 Conditional Requests (ETag) test suite
func ConditionalRequests() *framework.TestSuite {
	suite := framework.NewTestSuite(
		"11.5.1 Conditional Requests (ETag)",
		"Tests conditional request handling with ETags according to OData v4 specification.",
		"https://docs.oasis-open.org/odata/odata/v4.0/errata03/os/complete/part1-protocol/odata-v4.0-errata03-os-part1-protocol-complete.html#_Toc445374645",
	)

	// Helper function to get product path and ETag for each test
	// Note: Must refetch on each call because database is reseeded between tests
	getProductAndETag := func(ctx *framework.TestContext) (string, string, error) {
		path, err := firstEntityPath(ctx, "Products")
		if err != nil {
			return "", "", err
		}

		// Fetch the product to get its ETag
		resp, err := ctx.GET(path)
		if err != nil {
			return "", "", err
		}

		if err := ctx.AssertStatusCode(resp, 200); err != nil {
			return "", "", err
		}

		etag := resp.Headers.Get("ETag")
		return path, etag, nil
	}
	getName := func(ctx *framework.TestContext, path string) (string, error) {
		resp, err := ctx.GET(path)
		if err != nil {
			return "", err
		}
		if err := ctx.AssertStatusCode(resp, 200); err != nil {
			return "", err
		}
		var entity map[string]interface{}
		if err := ctx.GetJSON(resp, &entity); err != nil {
			return "", err
		}
		name, ok := entity["Name"].(string)
		if !ok {
			return "", fmt.Errorf("entity has no Name")
		}
		return name, nil
	}

	// Test 5: If-Match with non-matching ETag should return 412
	suite.AddTest(
		"test_if_match_non_matching",
		"If-Match with non-matching ETag returns 412 Precondition Failed",
		func(ctx *framework.TestContext) error {
			path, etag, err := getProductAndETag(ctx)
			if err != nil {
				return err
			}

			if etag == "" {
				return framework.NewError("No ETag support")
			}
			originalName, err := getName(ctx, path)
			if err != nil {
				return err
			}

			payload := map[string]interface{}{
				"Name": "Test update",
			}

			resp, err := ctx.PATCH(path, payload,
				framework.Header{Key: "Content-Type", Value: "application/json"},
				framework.Header{Key: "If-Match", Value: `"wrong-etag"`})
			if err != nil {
				return err
			}

			if err := ctx.AssertStatusCode(resp, 412); err != nil {
				return err
			}
			name, err := getName(ctx, path)
			if err != nil {
				return err
			}
			if name != originalName {
				return fmt.Errorf("failed If-Match PATCH changed Name from %q to %q", originalName, name)
			}
			return nil
		},
	)

	// Test 7: DELETE with matching If-Match should succeed
	suite.AddTest(
		"test_if_match_delete_matching",
		"If-Match with matching ETag allows DELETE",
		func(ctx *framework.TestContext) error {
			// Use a disposable entity without navigation dependents. Deleting an
			// arbitrary seeded entity may legitimately fail an integrity constraint,
			// which would test referential behavior rather than If-Match semantics.
			productID, err := createTestProduct(ctx, "Conditional Delete Product", 12.34)
			if err != nil {
				return err
			}
			path := fmt.Sprintf("/Products(%s)", productID)
			getResp, err := ctx.GET(path)
			if err != nil {
				return err
			}
			if err := ctx.AssertStatusCode(getResp, 200); err != nil {
				return err
			}
			etag := getResp.Headers.Get("ETag")

			if etag == "" {
				return framework.NewError("No ETag support")
			}

			resp, err := ctx.DELETE(path,
				framework.Header{Key: "If-Match", Value: etag})
			if err != nil {
				return err
			}

			return ctx.AssertStatusCode(resp, 204)
		},
	)

	// Test 8: DELETE with non-matching If-Match should return 412
	suite.AddTest(
		"test_if_match_delete_non_matching",
		"If-Match with non-matching ETag returns 412 on DELETE",
		func(ctx *framework.TestContext) error {
			path, etag, err := getProductAndETag(ctx)
			if err != nil {
				return err
			}

			if etag == "" {
				return framework.NewError("No ETag support")
			}

			resp, err := ctx.DELETE(path,
				framework.Header{Key: "If-Match", Value: `"wrong-etag"`})
			if err != nil {
				return err
			}

			if err := ctx.AssertStatusCode(resp, 412); err != nil {
				return err
			}
			_, err = getName(ctx, path)
			return err
		},
	)

	// Test 9: Stale ETag on PATCH returns 412
	// Steps: GET entity → capture ETag → PATCH (makes ETag stale) → PATCH again
	// with the original ETag → must get 412 Precondition Failed.
	suite.AddTest(
		"test_if_match_stale_etag_412",
		"PATCH with stale ETag (after concurrent modification) returns 412",
		func(ctx *framework.TestContext) error {
			path, etag, err := getProductAndETag(ctx)
			if err != nil {
				return err
			}

			if etag == "" {
				return framework.NewError("No ETag support")
			}

			// First PATCH: succeeds and increments the Version, making originalETag stale.
			firstPatch, err := ctx.PATCH(path, map[string]interface{}{
				"Name": "StaleETagFirstPatch",
			},
				framework.Header{Key: "Content-Type", Value: "application/json"},
				framework.Header{Key: "If-Match", Value: etag})
			if err != nil {
				return err
			}
			if firstPatch.StatusCode != 200 && firstPatch.StatusCode != 204 {
				return fmt.Errorf("first PATCH expected 200 or 204, got %d", firstPatch.StatusCode)
			}

			// Second PATCH: uses the original (now stale) ETag — must be rejected with 412.
			stalePatch, err := ctx.PATCH(path, map[string]interface{}{
				"Name": "StaleETagSecondPatch",
			},
				framework.Header{Key: "Content-Type", Value: "application/json"},
				framework.Header{Key: "If-Match", Value: etag})
			if err != nil {
				return err
			}

			if err := ctx.AssertStatusCode(stalePatch, 412); err != nil {
				return err
			}
			name, err := getName(ctx, path)
			if err != nil {
				return err
			}
			if name != "StaleETagFirstPatch" {
				return fmt.Errorf("stale If-Match PATCH changed Name to %q", name)
			}
			return nil
		},
	)

	return suite
}
