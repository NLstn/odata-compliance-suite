package v4_0

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/nlstn/odata-compliance-suite/framework"
)

// QueryTopSkip creates the 11.2.5.3 and 11.2.5.4 System Query Options $top and $skip test suite
func QueryTopSkip() *framework.TestSuite {
	suite := framework.NewTestSuite(
		"11.2.5.3 System Query Options $top and $skip",
		"Tests $top and $skip query options for paging according to OData v4 specification.",
		"https://docs.oasis-open.org/odata/odata/v4.0/errata03/os/complete/part2-url-conventions/odata-v4.0-errata03-os-part2-url-conventions-complete.html#_Toc453752362",
	)
	topSkipCaps := []framework.RequiredCapability{
		framework.Require(framework.CapTop, "Products"),
		framework.Require(framework.CapSkip, "Products"),
	}

	// Test 4: Combine $skip and $top for paging, verifying the exact page slice
	suite.AddTestWithCapabilities(
		"test_skip_top_paging",
		"$skip and $top return the exact ordered page",
		topSkipCaps,
		func(ctx *framework.TestContext) error {
			// Use $orderby=ID so the ordering is deterministic and the page can be
			// compared against the corresponding slice of the full ordered list.
			allIDs, err := orderedProductIDs(ctx, "/Products?$orderby=ID")
			if err != nil {
				return err
			}
			totalCount := len(allIDs)

			const skip, top = 2, 3
			resp, err := ctx.GET(fmt.Sprintf("/Products?$orderby=ID&$skip=%d&$top=%d", skip, top))
			if err != nil {
				return err
			}
			if resp.StatusCode != 200 {
				return fmt.Errorf("expected status 200, got %d", resp.StatusCode)
			}

			pageIDs, err := pageProductIDs(resp)
			if err != nil {
				return err
			}

			// Expected slice: full ordered IDs[skip : skip+top] (clamped to length).
			start := skip
			if start > totalCount {
				start = totalCount
			}
			end := start + top
			if end > totalCount {
				end = totalCount
			}
			expected := allIDs[start:end]

			if len(pageIDs) != len(expected) {
				return fmt.Errorf("$skip=%d&$top=%d returned %d items, expected %d (total=%d)", skip, top, len(pageIDs), len(expected), totalCount)
			}
			for i := range expected {
				if pageIDs[i] != expected[i] {
					return fmt.Errorf("page item %d has ID %q, expected %q (page does not match the ordered slice)", i, pageIDs[i], expected[i])
				}
			}

			return nil
		},
	)

	return suite
}

// collectionSize returns the number of entities in a collection using the
// $count=true annotation (the true total, independent of server-driven paging).
func collectionSize(ctx *framework.TestContext, path string) (int, error) {
	sep := "?"
	if strings.Contains(path, "?") {
		sep = "&"
	}
	resp, err := ctx.GET(path + sep + "$count=true")
	if err != nil {
		return 0, err
	}
	if resp.StatusCode != 200 {
		return 0, fmt.Errorf("expected status 200 fetching count, got %d", resp.StatusCode)
	}
	var result map[string]interface{}
	if err := json.Unmarshal(resp.Body, &result); err != nil {
		return 0, fmt.Errorf("failed to parse JSON: %w", err)
	}
	count, ok := result["@odata.count"].(float64)
	if !ok {
		return 0, fmt.Errorf("@odata.count missing or not a number")
	}
	return int(count), nil
}

// orderedProductIDs fetches the full ordered list of product IDs, following any
// server-driven paging next links so the complete order is captured.
func orderedProductIDs(ctx *framework.TestContext, path string) ([]string, error) {
	ids := []string{}
	next := path
	first := true
	seen := map[string]bool{}
	for next != "" {
		if seen[next] {
			return nil, fmt.Errorf("repeated @odata.nextLink %q", next)
		}
		seen[next] = true
		var resp *framework.HTTPResponse
		var err error
		if first {
			resp, err = ctx.GET(next)
			first = false
		} else {
			resp, err = ctx.GETNextLink(next)
		}
		if err != nil {
			return nil, err
		}
		if resp.StatusCode != 200 {
			return nil, fmt.Errorf("expected status 200, got %d", resp.StatusCode)
		}
		pageIDs, err := pageProductIDs(resp)
		if err != nil {
			return nil, err
		}
		ids = append(ids, pageIDs...)

		var result map[string]interface{}
		if err := json.Unmarshal(resp.Body, &result); err != nil {
			return nil, fmt.Errorf("failed to parse JSON: %w", err)
		}
		nextLink, _ := result["@odata.nextLink"].(string)
		next = nextLink
	}
	return ids, nil
}

// pageProductIDs extracts the ID values, in order, from a single response page.
func pageProductIDs(resp *framework.HTTPResponse) ([]string, error) {
	var result map[string]interface{}
	if err := json.Unmarshal(resp.Body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}
	value, ok := result["value"].([]interface{})
	if !ok {
		return nil, fmt.Errorf("response missing 'value' array")
	}
	ids := make([]string, 0, len(value))
	for i, v := range value {
		item, ok := v.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("item %d is not an object", i)
		}
		ids = append(ids, fmt.Sprint(item["ID"]))
	}
	return ids, nil
}
