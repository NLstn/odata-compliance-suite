package framework

import (
	"fmt"
	"net/url"
	"reflect"
)

// CollectionSelectRequestTests exercises select options against ordinary
// declared string collections. The data is seeded independently of the query.
func CollectionSelectRequestTests(version, spec string) *TestSuite {
	suite := NewTestSuite("Structural collection select options ("+version+")", "Verify per-entity paging, ordering and counts of declared primitive collections.", spec)
	headers := func(accept string) []Header {
		return []Header{{Key: "OData-Version", Value: version}, {Key: "OData-MaxVersion", Value: version}, {Key: "Accept", Value: accept}}
	}
	get := func(ctx *TestContext, path string, params url.Values, accept string) (*HTTPResponse, error) {
		if len(params) > 0 {
			path += "?" + params.Encode()
		}
		return ctx.GET(path, headers(accept)...)
	}
	labels := func(obj map[string]interface{}, want []string) error {
		raw, ok := obj["Labels"].([]interface{})
		if !ok {
			return fmt.Errorf("Labels must be an array, got %v", obj["Labels"])
		}
		got := make([]string, len(raw))
		for i, v := range raw {
			s, ok := v.(string)
			if !ok {
				return fmt.Errorf("non-string Labels member %v", v)
			}
			got[i] = s
		}
		if !reflect.DeepEqual(got, want) {
			return fmt.Errorf("Labels=%v, want %v", got, want)
		}
		return nil
	}
	nestedCount := func(obj map[string]interface{}, want interface{}) error {
		count, ok := obj["Labels@odata.count"]
		if !ok && version != "4.0" {
			count, ok = obj["Labels@count"]
		}
		if !ok || count != want {
			return fmt.Errorf("Labels count=%v (%T), want %v (%T)", count, count, want, want)
		}
		return nil
	}
	read := func(ctx *TestContext, path string, params url.Values, accept string) (map[string]interface{}, error) {
		resp, err := get(ctx, path, params, accept)
		if err != nil {
			return nil, err
		}
		if err = ctx.AssertStatusCode(resp, 200); err != nil {
			return nil, err
		}
		if err = ctx.AssertHeader(resp, "OData-Version", version); err != nil {
			return nil, err
		}
		var obj map[string]interface{}
		err = ctx.GetJSON(resp, &obj)
		return obj, err
	}
	categoryPath := func(ctx *TestContext) (string, error) {
		resp, err := get(ctx, "/Categories", url.Values{"$filter": {"Name eq 'Electronics'"}, "$select": {"ID,Name"}}, "application/json")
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
		if len(rows) != 1 || rows[0]["Name"] != "Electronics" || rows[0]["ID"] == nil {
			return "", fmt.Errorf("missing known category")
		}
		return fmt.Sprintf("/Categories(%v)", rows[0]["ID"]), nil
	}
	suite.AddTest("plain_category_collections", "Declared string collections retain their actual members in the entity set", func(ctx *TestContext) error {
		resp, err := get(ctx, "/Categories", url.Values{"$select": {"Name,Labels"}}, "application/json")
		if err != nil {
			return err
		}
		if err = ctx.AssertStatusCode(resp, 200); err != nil {
			return err
		}
		rows, err := ctx.ParseEntityCollection(resp)
		if err != nil {
			return err
		}
		expected := map[string][]string{"Electronics": {"zeta", "alpha", "beta", "alpha"}, "Kitchen": {"only"}, "Furniture": {}}
		if len(rows) != len(expected) {
			return fmt.Errorf("expected three seeded categories, got %d", len(rows))
		}
		for _, obj := range rows {
			n, ok := obj["Name"].(string)
			want, found := expected[n]
			if !ok || !found {
				return fmt.Errorf("unexpected category %v", obj["Name"])
			}
			if err := labels(obj, want); err != nil {
				return fmt.Errorf("%s: %w", n, err)
			}
			delete(expected, n)
		}
		return nil
	})
	if version == "4.0" {
		return suite
	}
	for _, tc := range []struct {
		id, option string
		want       []string
		count      bool
	}{
		{"singleton_top", "$top=1", []string{"one"}, false},
		{"singleton_skip", "$skip=1", []string{"two"}, false},
		{"singleton_skip_top", "$skip=1;$top=1", []string{"two"}, false},
		{"singleton_zero", "$top=0;$count=true", []string{}, true},
		{"singleton_skip_past_end", "$skip=100;$count=true", []string{}, true},
		{"singleton_count", "$count=true", []string{"one", "two"}, true},
		{"singleton_case_insensitive", "ToP=1;sKiP=1;CoUnT=true", []string{"two"}, true},
		{"singleton_descending", "$orderby=$it desc;$top=1", []string{"two"}, false},
	} {
		suite.AddTest(tc.id, "Singleton Labels("+tc.option+") returns requested members", func(ctx *TestContext) error {
			obj, err := read(ctx, "/Company", url.Values{"$select": {"Name,Labels(" + tc.option + ")"}}, "application/json")
			if err != nil {
				return err
			}
			if obj["Name"] != "TechStore Inc." {
				return fmt.Errorf("parent Name changed")
			}
			if err = labels(obj, tc.want); err != nil {
				return err
			}
			if tc.count {
				return nestedCount(obj, float64(2))
			}
			return nil
		})
	}
	suite.AddTest("keyed_entity_order_count", "Sort and page one category's labels, without mutating its collection", func(ctx *TestContext) error {
		path, err := categoryPath(ctx)
		if err != nil {
			return err
		}
		obj, err := read(ctx, path, url.Values{"$select": {"Name,Labels($orderby=$it;$skip=1;$top=2;$count=true)"}}, "application/json")
		if err != nil {
			return err
		}
		if obj["Name"] != "Electronics" {
			return fmt.Errorf("wrong category")
		}
		if err = labels(obj, []string{"alpha", "beta"}); err != nil {
			return err
		}
		if err = nestedCount(obj, float64(4)); err != nil {
			return err
		}
		baseline, err := read(ctx, path, url.Values{"$select": {"Labels"}}, "application/json")
		if err != nil {
			return err
		}
		return labels(baseline, []string{"zeta", "alpha", "beta", "alpha"})
	})
	suite.AddTest("collection_per_parent", "Each category has its own nested page and pre-pagination count; parent count stays independent", func(ctx *TestContext) error {
		resp, err := get(ctx, "/Categories", url.Values{"$select": {"Name,Labels($orderby=$it asc;$top=1;$count=true)"}, "$orderby": {"Name"}, "$count": {"true"}}, "application/json")
		if err != nil {
			return err
		}
		if err = ctx.AssertStatusCode(resp, 200); err != nil {
			return err
		}
		var body map[string]interface{}
		if err = ctx.GetJSON(resp, &body); err != nil {
			return err
		}
		rootCount, ok := body["@odata.count"]
		if !ok {
			rootCount = body["@count"]
		}
		if rootCount != float64(3) {
			return fmt.Errorf("parent count=%v, want 3", rootCount)
		}
		rows, err := ctx.ParseEntityCollection(resp)
		if err != nil {
			return err
		}
		if len(rows) != 3 {
			return fmt.Errorf("parent membership changed")
		}
		want := []struct {
			name   string
			values []string
			count  float64
		}{{"Electronics", []string{"alpha"}, 4}, {"Furniture", []string{}, 0}, {"Kitchen", []string{"only"}, 1}}
		for i, row := range rows {
			if row["Name"] != want[i].name {
				return fmt.Errorf("parent ordering changed")
			}
			if err = labels(row, want[i].values); err != nil {
				return err
			}
			if err = nestedCount(row, want[i].count); err != nil {
				return err
			}
		}
		return nil
	})
	suite.AddTest("single_navigation_collection_select", "A directly addressed related category has its own selected collection", func(ctx *TestContext) error {
		resp, err := get(ctx, "/Products", url.Values{"$filter": {"Name eq 'Laptop'"}, "$select": {"ID,Name"}}, "application/json")
		if err != nil {
			return err
		}
		if err = ctx.AssertStatusCode(resp, 200); err != nil {
			return err
		}
		rows, err := ctx.ParseEntityCollection(resp)
		if err != nil {
			return err
		}
		if len(rows) != 1 || rows[0]["ID"] == nil {
			return fmt.Errorf("missing Laptop fixture")
		}
		obj, err := read(ctx, fmt.Sprintf("/Products(%v)/Category", rows[0]["ID"]), url.Values{"$select": {"Name,Labels($orderby=$it asc;$top=1;$count=true)"}}, "application/json")
		if err != nil {
			return err
		}
		if obj["Name"] != "Electronics" {
			return fmt.Errorf("wrong related category")
		}
		if err = labels(obj, []string{"alpha"}); err != nil {
			return err
		}
		return nestedCount(obj, float64(4))
	})
	suite.AddTest("navigation_collection_per_parent", "A related entity collection uses property-local options, not parent paging", func(ctx *TestContext) error {
		path, err := categoryPath(ctx)
		if err != nil {
			return err
		}
		resp, err := get(ctx, path+"/Products", url.Values{"$filter": {"Name eq 'Laptop'"}, "$select": {"Name,Labels($orderby=$it asc;$top=1;$count=true)"}}, "application/json")
		if err != nil {
			return err
		}
		if err = ctx.AssertStatusCode(resp, 200); err != nil {
			return err
		}
		rows, err := ctx.ParseEntityCollection(resp)
		if err != nil {
			return err
		}
		if len(rows) != 1 || rows[0]["Name"] != "Laptop" {
			return fmt.Errorf("wrong related product")
		}
		if err = labels(rows[0], []string{"featured"}); err != nil {
			return err
		}
		return nestedCount(rows[0], float64(2))
	})
	suite.AddTest("keyed_navigation_collection_select", "A keyed member of a related collection uses the same property-local projection", func(ctx *TestContext) error {
		path, err := categoryPath(ctx)
		if err != nil {
			return err
		}
		resp, err := get(ctx, path+"/Products", url.Values{"$filter": {"Name eq 'Laptop'"}, "$select": {"ID,Name"}}, "application/json")
		if err != nil {
			return err
		}
		if err = ctx.AssertStatusCode(resp, 200); err != nil {
			return err
		}
		rows, err := ctx.ParseEntityCollection(resp)
		if err != nil {
			return err
		}
		if len(rows) != 1 || rows[0]["ID"] == nil {
			return fmt.Errorf("missing related Laptop fixture")
		}
		obj, err := read(ctx, fmt.Sprintf("%s/Products(%v)", path, rows[0]["ID"]), url.Values{"$select": {"Name,Labels($orderby=$it asc;$skip=1;$count=true)"}}, "application/json")
		if err != nil {
			return err
		}
		if obj["Name"] != "Laptop" {
			return fmt.Errorf("wrong related product")
		}
		if err = labels(obj, []string{"portable"}); err != nil {
			return err
		}
		return nestedCount(obj, float64(2))
	})
	suite.AddTest("duplicate_collection_property", "A property cannot carry select options at two positions", func(ctx *TestContext) error {
		resp, err := get(ctx, "/Company", url.Values{"$select": {"Labels($top=1),Labels($skip=1)"}}, "application/json")
		if err != nil {
			return err
		}
		return ctx.AssertStatusCode(resp, 400)
	})
	suite.AddTest("count_metadata_none_ieee754", "Requested property count is present without metadata and is IEEE754-compatible", func(ctx *TestContext) error {
		obj, err := read(ctx, "/Company", url.Values{"$select": {"Labels($top=1;$count=true)"}}, "application/json;odata.metadata=none;IEEE754Compatible=true")
		if err != nil {
			return err
		}
		if err = labels(obj, []string{"one"}); err != nil {
			return err
		}
		return nestedCount(obj, "2")
	})
	for _, tc := range []struct{ id, option string }{
		{"negative_top", "$top=-1"}, {"negative_skip", "$skip=-1"}, {"invalid_count", "$count=maybe"},
		{"duplicate_top", "$top=1;TOP=0"}, {"invalid_orderby", "$orderby=Name"}, {"invalid_select", "$select=Name"},
	} {
		suite.AddTest(tc.id, "Reject invalid structural collection option "+tc.option, func(ctx *TestContext) error {
			resp, err := get(ctx, "/Company", url.Values{"$select": {"Labels(" + tc.option + ")"}}, "application/json")
			if err != nil {
				return err
			}
			return ctx.AssertStatusCode(resp, 400)
		})
	}
	return suite
}
