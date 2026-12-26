package v4_0

import (
	"fmt"
	"net/url"

	"github.com/nlstn/odata-compliance-suite/framework"
)

// collectUnfilteredProductQuery checks that projection or sorting did not drop
// entities, even if the service returns its collection in multiple pages.
func collectUnfilteredProductQuery(ctx *framework.TestContext, path string) ([]map[string]interface{}, error) {
	all, err := fetchAllProducts(ctx)
	if err != nil {
		return nil, err
	}
	items, err := collectEntityCollection(ctx, path)
	if err != nil {
		return nil, err
	}
	if len(items) != len(all) {
		return nil, fmt.Errorf("query returned %d products, unfiltered collection has %d", len(items), len(all))
	}
	return items, nil
}

// QuerySelectOrderby creates the 11.2.5.2 System Query Option $select and $orderby test suite
func QuerySelectOrderby() *framework.TestSuite {
	suite := framework.NewTestSuite(
		"11.2.5.2 System Query Option $select and $orderby",
		"Tests $select and $orderby query options according to OData v4 specification, including property selection, ordering, and their combinations.",
		"https://docs.oasis-open.org/odata/odata/v4.0/errata03/os/complete/part2-url-conventions/odata-v4.0-errata03-os-part2-url-conventions-complete.html#_System_Query_Options",
	)
	selectCap := []framework.RequiredCapability{framework.Require(framework.CapSelect, "Products")}
	sortCap := []framework.RequiredCapability{framework.Require(framework.CapSort, "Products")}
	selectSortCaps := []framework.RequiredCapability{
		framework.Require(framework.CapSelect, "Products"),
		framework.Require(framework.CapSort, "Products"),
	}
	insertSortCaps := []framework.RequiredCapability{
		framework.Require(framework.CapInsert, "Products"),
		framework.Require(framework.CapSort, "Products"),
	}

	// Test 1: Basic $select with single property
	suite.AddTestWithCapabilities(
		"test_select_single",
		"$select with single property",
		selectCap,
		func(ctx *framework.TestContext) error {
			items, err := collectUnfilteredProductQuery(ctx, "/Products?$select="+url.QueryEscape("Name"))
			if err != nil {
				return err
			}
			if err := ctx.AssertMinCollectionSize(items, 1); err != nil {
				return err
			}

			for i, item := range items {
				if err := ctx.AssertEntityHasFields(item, "Name"); err != nil {
					return fmt.Errorf("selected entity %d: %w", i, err)
				}
			}

			return nil
		},
	)

	// Test 2: $select with multiple properties
	suite.AddTestWithCapabilities(
		"test_select_multiple",
		"$select with multiple properties",
		selectCap,
		func(ctx *framework.TestContext) error {
			items, err := collectUnfilteredProductQuery(ctx, "/Products?$select="+url.QueryEscape("Name,Price"))
			if err != nil {
				return err
			}
			if err := ctx.AssertMinCollectionSize(items, 1); err != nil {
				return err
			}

			for i, item := range items {
				if err := ctx.AssertEntityHasFields(item, "Name", "Price"); err != nil {
					return fmt.Errorf("selected entity %d: %w", i, err)
				}
			}

			return nil
		},
	)

	// Test 3: Basic $orderby ascending
	suite.AddTestWithCapabilities(
		"test_orderby_asc",
		"$orderby ascending",
		sortCap,
		func(ctx *framework.TestContext) error {
			items, err := collectUnfilteredProductQuery(ctx, "/Products?$orderby="+url.QueryEscape("Price asc"))
			if err != nil {
				return err
			}
			if err := ctx.AssertMinCollectionSize(items, 2); err != nil {
				return err
			}

			return ctx.AssertEntitiesSortedByFloat(items, "Price", true)
		},
	)

	// Test 4: $orderby descending
	suite.AddTestWithCapabilities(
		"test_orderby_desc",
		"$orderby descending",
		sortCap,
		func(ctx *framework.TestContext) error {
			items, err := collectUnfilteredProductQuery(ctx, "/Products?$orderby="+url.QueryEscape("Price desc"))
			if err != nil {
				return err
			}
			if err := ctx.AssertMinCollectionSize(items, 2); err != nil {
				return err
			}

			return ctx.AssertEntitiesSortedByFloat(items, "Price", false)
		},
	)

	// Test 5: $orderby with multiple properties
	suite.AddTestWithCapabilities(
		"test_orderby_multiple",
		"$orderby with multiple properties",
		sortCap,
		func(ctx *framework.TestContext) error {
			items, err := collectUnfilteredProductQuery(ctx, "/Products?$orderby="+url.QueryEscape("Name,Price desc"))
			if err != nil {
				return err
			}
			if err := ctx.AssertMinCollectionSize(items, 2); err != nil {
				return err
			}

			// Extract items and verify multi-level ordering
			type item struct {
				Name  string
				Price float64
			}
			var extracted []item
			for i, obj := range items {
				name, ok := obj["Name"].(string)
				if !ok {
					return fmt.Errorf("item %d missing Name field or not a string", i)
				}
				price, ok := obj["Price"].(float64)
				if !ok {
					return fmt.Errorf("item %d missing Price field or not a number", i)
				}
				extracted = append(extracted, item{Name: name, Price: price})
			}

			// Verify ordering: first by Name asc, then by Price desc
			for i := 1; i < len(extracted); i++ {
				prev := extracted[i-1]
				curr := extracted[i]

				// Compare Name first
				if curr.Name < prev.Name {
					return fmt.Errorf("results not ordered by Name: found %s after %s", curr.Name, prev.Name)
				}

				// If Name is the same, verify Price descending
				if curr.Name == prev.Name && curr.Price > prev.Price {
					return fmt.Errorf("results not ordered by Price desc within same Name: found %.2f after %.2f", curr.Price, prev.Price)
				}
			}

			return nil
		},
	)

	// Test 6: Equal primary keys make the secondary sort observable.
	suite.AddTestWithCapabilities(
		"test_orderby_secondary_key_with_duplicate_name",
		"$orderby uses Price desc to break ties in Name",
		insertSortCaps,
		func(ctx *framework.TestContext) error {
			for _, price := range []float64{12.34, 56.78} {
				resp, err := ctx.POST("/Products", map[string]interface{}{
					"Name": "Secondary Sort Fixture", "Price": price, "Status": 1,
				})
				if err != nil {
					return err
				}
				if resp.StatusCode < 200 || resp.StatusCode >= 300 {
					return fmt.Errorf("fixture creation failed with status %d", resp.StatusCode)
				}
			}
			items, err := collectUnfilteredProductQuery(ctx, "/Products?$orderby="+url.QueryEscape("Name,Price desc"))
			if err != nil {
				return err
			}
			var prices []float64
			for _, item := range items {
				if item["Name"] != "Secondary Sort Fixture" {
					continue
				}
				price, ok := productFloat(item, "Price")
				if !ok {
					return fmt.Errorf("fixture row has no numeric Price")
				}
				prices = append(prices, price)
			}
			if len(prices) != 2 || prices[0] != 56.78 || prices[1] != 12.34 {
				return fmt.Errorf("secondary sort returned fixture prices %v; want [56.78 12.34]", prices)
			}
			return nil
		},
	)

	// Test 7: Combining $select and $orderby
	suite.AddTestWithCapabilities(
		"test_select_orderby_combined",
		"Combining $select and $orderby",
		selectSortCaps,
		func(ctx *framework.TestContext) error {
			items, err := collectUnfilteredProductQuery(ctx, "/Products?$select="+url.QueryEscape("Name,Price")+"&$orderby="+url.QueryEscape("Price"))
			if err != nil {
				return err
			}
			if err := ctx.AssertMinCollectionSize(items, 2); err != nil {
				return err
			}

			for i, item := range items {
				if err := ctx.AssertEntityHasFields(item, "Name", "Price"); err != nil {
					return fmt.Errorf("selected entity %d: %w", i, err)
				}
			}
			return ctx.AssertEntitiesSortedByFloat(items, "Price", true)
		},
	)

	// Test 8: null sorts before non-null values in ascending order (§11.2.5.2).
	suite.AddTestWithCapabilities(
		"test_orderby_nullable_property",
		"$orderby ascending on a nullable property places nulls first and orders non-nulls",
		selectSortCaps,
		func(ctx *framework.TestContext) error {
			items, err := collectUnfilteredProductQuery(ctx, "/Products?$orderby="+url.QueryEscape("ReleaseDate asc")+"&$select=ReleaseDate")
			if err != nil {
				return err
			}
			if err := ctx.AssertMinCollectionSize(items, 2); err != nil {
				return err
			}

			// Classify each row as null (property absent or JSON null) or its value.
			isNull := make([]bool, len(items))
			values := make([]string, len(items))
			nullCount := 0
			for i, obj := range items {
				raw, present := obj["ReleaseDate"]
				if !present || raw == nil {
					isNull[i] = true
					nullCount++
					continue
				}
				s, ok := raw.(string)
				if !ok {
					return fmt.Errorf("item %d ReleaseDate is not a string, got %T", i, raw)
				}
				values[i] = s
			}

			// Need a mix of null and non-null for this to be meaningful.
			if nullCount == 0 || nullCount == len(items) {
				return ctx.Skip("ReleaseDate has no mix of null and non-null seed values to test null ordering")
			}

			for i := 0; i < nullCount; i++ {
				if !isNull[i] {
					return fmt.Errorf("ascending order must place all null ReleaseDate values first; item %d is non-null before the null boundary", i)
				}
			}
			for i := nullCount; i < len(items); i++ {
				if isNull[i] {
					return fmt.Errorf("ascending order returned null ReleaseDate at item %d after non-null values", i)
				}
			}

			// The non-null ReleaseDate values (Edm.Date, ISO-8601 YYYY-MM-DD) must
			// be ascending; lexicographic comparison is valid for that format.
			var prev string
			havePrev := false
			for i := range items {
				if isNull[i] {
					continue
				}
				if havePrev && values[i] < prev {
					return fmt.Errorf("non-null ReleaseDate values not ascending: %q after %q", values[i], prev)
				}
				prev = values[i]
				havePrev = true
			}

			return nil
		},
	)

	return suite
}
