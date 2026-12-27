package framework

import (
	"fmt"
	"net/url"
	"reflect"
	"strings"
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
	for _, tc := range []struct {
		id, option string
		want       []string
		count      int
	}{
		{"filter_eq", "$filter=$it eq 'two'", []string{"two"}, 1},
		{"filter_reverse", "$filter='one' eq $it", []string{"one"}, 1},
		{"filter_ne", "$filter=$it ne 'two'", []string{"one"}, 1},
		{"filter_ordered_comparison", "$filter=$it gt 'one'", []string{"two"}, 1},
		{"filter_ge", "$filter=$it ge 'two'", []string{"two"}, 1},
		{"filter_lt", "$filter=$it lt 'two'", []string{"one"}, 1},
		{"filter_le", "$filter=$it le 'one'", []string{"one"}, 1},
		{"filter_null_order", "$filter=$it gt null", []string{}, 0},
		{"filter_null", "$filter=$it eq null", []string{}, 0},
		{"filter_not_null", "$filter=$it ne null", []string{"one", "two"}, 2},
		{"filter_null_function", "$filter=not contains($it,null)", []string{}, 0},
		{"filter_logic", "$filter=not ($it eq 'one' or $it eq null) and $it ne 'three'", []string{"two"}, 1},
		{"filter_in", "$filter=$it in ('one','absent',null)", []string{"one"}, 1},
		{"filter_case_insensitive", "FiLtEr=$IT EQ 'two';CoUnT=true", []string{"two"}, 1},
		{"filter_functions", "$filter=startswith($it,'t') and endswith($it,'o')", []string{"two"}, 1},
		{"filter_constant_false", "$filter=false or null", []string{}, 0},
		{"filter_constant_true", "$filter=true or null", []string{"one", "two"}, 2},
		{"search_single", "$search=two", []string{"two"}, 1},
		{"search_case_insensitive", "SeArCh=TWO", []string{"two"}, 1},
		{"search_boolean", "$search=(one OR two) AND NOT one", []string{"two"}, 1},
		{"search_no_match", "$search=missing", []string{}, 0},
	} {
		suite.AddTest(tc.id, "Property-local filter/search returns the matching string members", func(ctx *TestContext) error {
			option := tc.option
			if tc.id != "filter_case_insensitive" {
				option += ";$count=true"
			}
			obj, err := read(ctx, "/Company", url.Values{"$select": {"Name,Labels(" + option + ")"}}, "application/json")
			if err != nil {
				return err
			}
			if obj["Name"] != "TechStore Inc." {
				return fmt.Errorf("parent entity changed")
			}
			if err = labels(obj, tc.want); err != nil {
				return err
			}
			return nestedCount(obj, float64(tc.count))
		})
	}
	if version == "4.02" {
		for _, tc := range []struct {
			id, expression string
			want           []string
			count          int
		}{
			{"filter_empty_in", "$it in ()", []string{}, 0},
			{"filter_not_empty_in", "not ($it in ())", []string{"one", "two"}, 2},
		} {
			suite.AddTest(tc.id, "Empty list membership in OData 4.02", func(ctx *TestContext) error {
				obj, err := read(ctx, "/Company", url.Values{"$select": {"Labels($filter=" + tc.expression + ";$count=true)"}}, "application/json")
				if err != nil {
					return err
				}
				if err = labels(obj, tc.want); err != nil {
					return err
				}
				return nestedCount(obj, float64(tc.count))
			})
		}
	}
	suite.AddTest("filter_alias", "A parameter alias supplies a string literal within a nested filter", func(ctx *TestContext) error {
		obj, err := read(ctx, "/Company", url.Values{"$select": {"Labels($filter=$it eq @p;$count=true)"}, "@p": {"'two'"}}, "application/json")
		if err != nil {
			return err
		}
		if err = labels(obj, []string{"two"}); err != nil {
			return err
		}
		return nestedCount(obj, float64(1))
	})
	suite.AddTest("filter_count_per_parent", "Filter precedes local count and pagination without removing parent entities", func(ctx *TestContext) error {
		resp, err := get(ctx, "/Categories", url.Values{"$select": {"Name,Labels($filter=$it eq 'alpha';$top=1;$count=true)"}, "$orderby": {"Name"}, "$count": {"true"}}, "application/json")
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
		}{{"Electronics", []string{"alpha"}, 2}, {"Furniture", []string{}, 0}, {"Kitchen", []string{}, 0}}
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
	officePath := func(ctx *TestContext) (string, error) {
		resp, err := get(ctx, "/Products", url.Values{"$filter": {"Name eq 'Office Chair'"}, "$select": {"ID,Name"}}, "application/json")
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
		if len(rows) != 1 || rows[0]["ID"] == nil {
			return "", fmt.Errorf("missing Office Chair")
		}
		return fmt.Sprintf("/Products(%v)", rows[0]["ID"]), nil
	}
	for _, tc := range []struct {
		id, option string
		want       []string
		count      int
	}{
		{"filter_escaped_quote", "$filter=$it eq 'O''Reilly'", []string{"O'Reilly"}, 1},
		{"filter_literal_delimiters", "$filter=$it eq 'phase (one; ready'", []string{"phase (one; ready"}, 1},
		{"filter_unicode_length", "$filter=length($it) eq 8 and contains($it,'世界')", []string{"Grüße 世界"}, 1},
		{"filter_unicode_index", "$filter=indexof($it,'世界') eq 6", []string{"Grüße 世界"}, 1},
		{"filter_nested_function", "$filter=ToLoWeR(TrIm($it)) eq 'alpha'", []string{"  Alpha  ", "ALPHA"}, 2},
		{"filter_upper", "$filter=toupper($it) eq 'ALPHA'", []string{"ALPHA"}, 1},
		{"filter_contains_case", "$filter=contains($it,'ALPHA')", []string{"ALPHA"}, 1},
		{"filter_concat", "$filter=concat($it,'!') eq 'ALPHA!'", []string{"ALPHA"}, 1},
		{"search_quoted_delimiters", `$search="phase (one; ready"`, []string{"phase (one; ready"}, 1},
		{"search_incomplete_literal", "$search='O''Reilly'", []string{"O'Reilly"}, 1},
		{"search_unquoted_apostrophe", "$search=O'Reilly", []string{"O'Reilly"}, 1},
		{"search_quoted_apostrophe", `$search="O'Reilly"`, []string{"O'Reilly"}, 1},
		{"search_implicit_and", "$search=alpha beta", []string{"alpha beta"}, 1},
		{"search_precedence", "$search=alpha AND beta OR quoted", []string{"alpha beta", "quoted text"}, 2},
		{"combined_filter_search_page", "$filter=startswith(tolower(trim($it)),'alpha');$search=alpha NOT gamma;$orderby=$it asc;$skip=1;$top=1", []string{"ALPHA"}, 3},
	} {
		suite.AddTest(tc.id, "String collection filtering/search with fixture-specific values and syntax", func(ctx *TestContext) error {
			path, err := officePath(ctx)
			if err != nil {
				return err
			}
			obj, err := read(ctx, path, url.Values{"$select": {"Labels(" + tc.option + ";$count=true)"}}, "application/json")
			if err != nil {
				return err
			}
			if err = labels(obj, tc.want); err != nil {
				return err
			}
			return nestedCount(obj, float64(tc.count))
		})
	}
	for _, tc := range []struct{ id, option string }{
		{"filter_parent_identifier", "$filter=Name eq 'Electronics'"},
		{"filter_wrong_type", "$filter=$it eq 2"},
		{"filter_non_boolean", "$filter=$it"},
		{"filter_invalid_function_arity", "$filter=contains($it)"},
		{"filter_invalid_function", "$filter=unknownFunction($it)"},
		{"filter_invalid_in", "$filter=$it in ('one',2)"},
		{"filter_nonliteral_in", "$filter=$it in ($it)"},
		{"filter_duplicate", "$filter=$it eq 'one';FILTER=$it eq 'two'"},
		{"search_empty_group", "$search=()"},
		{"search_empty_phrase", `$search=""`},
		{"search_duplicate", "$search=one;SEARCH=two"},
	} {
		suite.AddTest(tc.id, "Reject malformed property-local filter/search: "+tc.option, func(ctx *TestContext) error {
			resp, err := get(ctx, "/Company", url.Values{"$select": {"Labels(" + tc.option + ")"}}, "application/json")
			if err != nil {
				return err
			}
			return ctx.AssertStatusCode(resp, 400)
		})
	}
	if version == "4.02" {
		for _, tc := range []struct {
			id, expr string
			count    int
		}{
			{"count_only_singleton", "Labels/$count", 2},
			{"count_only_filtered", "Labels/$count($filter=$it eq 'two')", 1},
			{"count_only_search", "Labels/$count($search=two)", 1},
			{"count_only_filter_search", "Labels/$count($filter=$it eq 'one';$search=two)", 0},
			{"count_only_case_insensitive", "Labels/$count(FiLtEr=$it ne 'two')", 1},
			{"count_only_alias", "Labels/$count($filter=$it eq @p)", 1},
			{"count_only_duplicate_plain", "Labels/$count,Labels/$count", 2},
		} {
			suite.AddTest(tc.id, "Count-only selection returns the requested property count", func(ctx *TestContext) error {
				params := url.Values{"$select": {"Name," + tc.expr}}
				if tc.id == "count_only_alias" {
					params.Set("@p", "'two'")
				}
				obj, err := read(ctx, "/Company", params, "application/json")
				if err != nil {
					return err
				}
				if obj["Name"] != "TechStore Inc." {
					return fmt.Errorf("wrong singleton")
				}
				if err = nestedCount(obj, float64(tc.count)); err != nil {
					return err
				}
				if _, ok := obj["Labels"]; ok {
					return fmt.Errorf("count-only selection included collection values")
				}
				ctxURL, ok := obj["@odata.context"].(string)
				if !ok {
					ctxURL, _ = obj["@context"].(string)
				}
				// Context select-list grammar accepts the property name, not a count path.
				if !strings.Contains(ctxURL, "Labels") || strings.Contains(ctxURL, "/$count") {
					return fmt.Errorf("unexpected context URL %q", ctxURL)
				}
				return nil
			})
		}
		for _, selection := range []string{"Labels,Labels/$count($filter=$it eq 'two')", "Labels/$count($filter=$it eq 'two'),Labels", "*,Labels/$count($filter=$it eq 'two')"} {
			id := "count_only_union_plain"
			if strings.HasPrefix(selection, "Labels/$count") {
				id = "count_only_union_reverse"
			}
			if strings.HasPrefix(selection, "*") {
				id = "count_only_union_wildcard"
			}
			suite.AddTest(id, "Count-only path and full collection selection form a union", func(ctx *TestContext) error {
				obj, err := read(ctx, "/Company", url.Values{"$select": {selection}}, "application/json")
				if err != nil {
					return err
				}
				if err = labels(obj, []string{"one", "two"}); err != nil {
					return err
				}
				return nestedCount(obj, float64(1))
			})
		}
		suite.AddTest("count_only_ieee754_none", "Count-only selection retains IEEE754 count with metadata=none", func(ctx *TestContext) error {
			obj, err := read(ctx, "/Company", url.Values{"$select": {"Labels/$count($filter=$it eq 'two')"}}, "application/json;odata.metadata=none;IEEE754Compatible=true")
			if err != nil {
				return err
			}
			if _, ok := obj["Labels"]; ok {
				return fmt.Errorf("unexpected Labels payload")
			}
			return nestedCount(obj, "1")
		})
		suite.AddTest("count_only_keyed_entity", "Count-only path uses the keyed entity's filtered values", func(ctx *TestContext) error {
			path, err := categoryPath(ctx)
			if err != nil {
				return err
			}
			obj, err := read(ctx, path, url.Values{"$select": {"Name,Labels/$count($filter=$it eq 'alpha')"}}, "application/json")
			if err != nil {
				return err
			}
			if obj["Name"] != "Electronics" {
				return fmt.Errorf("wrong category")
			}
			if _, ok := obj["Labels"]; ok {
				return fmt.Errorf("unexpected Labels payload")
			}
			contextURL, ok := obj["@odata.context"].(string)
			if !ok {
				contextURL, _ = obj["@context"].(string)
			}
			if !strings.Contains(contextURL, "#Categories(") || !strings.Contains(contextURL, "Labels") || strings.Contains(contextURL, "/$count") || !strings.HasSuffix(contextURL, "/$entity") {
				return fmt.Errorf("unexpected keyed context URL %q", contextURL)
			}
			return nestedCount(obj, float64(2))
		})
		suite.AddTest("count_only_key_union", "Count-only selection composes with the 4.02 $key shortcut", func(ctx *TestContext) error {
			path, err := categoryPath(ctx)
			if err != nil {
				return err
			}
			obj, err := read(ctx, path, url.Values{"$select": {"$key,Labels/$count"}}, "application/json")
			if err != nil {
				return err
			}
			if obj["ID"] == nil || fmt.Sprintf("/Categories(%v)", obj["ID"]) != path {
				return fmt.Errorf("wrong selected key")
			}
			if _, ok := obj["Labels"]; ok {
				return fmt.Errorf("unexpected Labels payload")
			}
			return nestedCount(obj, float64(4))
		})
		suite.AddTest("count_only_collection_parents", "Count-only selection yields distinct counts while retaining all parents", func(ctx *TestContext) error {
			resp, err := get(ctx, "/Categories", url.Values{"$select": {"Name,Labels/$count($filter=$it ne 'zeta')"}, "$orderby": {"Name"}, "$count": {"true"}}, "application/json")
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
			contextURL, ok := body["@odata.context"].(string)
			if !ok {
				contextURL, _ = body["@context"].(string)
			}
			if !strings.Contains(contextURL, "#Categories(") || !strings.Contains(contextURL, "Labels") || strings.Contains(contextURL, "/$count") || strings.HasSuffix(contextURL, "/$entity") {
				return fmt.Errorf("unexpected collection context URL %q", contextURL)
			}
			rootCount, ok := body["@odata.count"]
			if !ok {
				rootCount = body["@count"]
			}
			if rootCount != float64(3) {
				return fmt.Errorf("parent count=%v", rootCount)
			}
			rows, err := ctx.ParseEntityCollection(resp)
			if err != nil {
				return err
			}
			if len(rows) != 3 {
				return fmt.Errorf("parent membership changed")
			}
			want := []struct {
				name  string
				count float64
			}{{"Electronics", 3}, {"Furniture", 0}, {"Kitchen", 1}}
			for i, row := range rows {
				if row["Name"] != want[i].name {
					return fmt.Errorf("unexpected parent")
				}
				if _, ok := row["Labels"]; ok {
					return fmt.Errorf("unexpected Labels payload")
				}
				if err = nestedCount(row, want[i].count); err != nil {
					return err
				}
			}
			return nil
		})
		suite.AddTest("count_only_navigation_single", "A related entity exposes a count-only selected structural collection", func(ctx *TestContext) error {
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
				return fmt.Errorf("missing Laptop")
			}
			obj, err := read(ctx, fmt.Sprintf("/Products(%v)/Category", rows[0]["ID"]), url.Values{"$select": {"Name,Labels/$count"}}, "application/json")
			if err != nil {
				return err
			}
			if obj["Name"] != "Electronics" {
				return fmt.Errorf("wrong category")
			}
			if _, ok := obj["Labels"]; ok {
				return fmt.Errorf("unexpected Labels payload")
			}
			return nestedCount(obj, float64(4))
		})
		suite.AddTest("count_only_navigation_collection", "A related entity collection supports count-only structural selection", func(ctx *TestContext) error {
			path, err := categoryPath(ctx)
			if err != nil {
				return err
			}
			resp, err := get(ctx, path+"/Products", url.Values{"$filter": {"Name eq 'Laptop'"}, "$select": {"Name,Labels/$count($search=featured)"}}, "application/json")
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
				return fmt.Errorf("missing related product")
			}
			if _, ok := rows[0]["Labels"]; ok {
				return fmt.Errorf("unexpected Labels payload")
			}
			return nestedCount(rows[0], float64(1))
		})
		suite.AddTest("count_only_keyed_navigation", "A keyed related entity supports count-only selection without a nested option list", func(ctx *TestContext) error {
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
				return fmt.Errorf("missing related Laptop")
			}
			obj, err := read(ctx, fmt.Sprintf("%s/Products(%v)", path, rows[0]["ID"]), url.Values{"$select": {"Name,Labels/$count"}}, "application/json")
			if err != nil {
				return err
			}
			if obj["Name"] != "Laptop" {
				return fmt.Errorf("wrong related product")
			}
			if _, ok := obj["Labels"]; ok {
				return fmt.Errorf("unexpected Labels payload")
			}
			return nestedCount(obj, float64(2))
		})
		for _, tc := range []struct{ id, expr string }{
			{"count_only_invalid_scalar", "Name/$count"},
			{"count_only_invalid_top", "Labels/$count($top=1)"},
			{"count_only_invalid_skip", "Labels/$count($skip=1)"},
			{"count_only_invalid_order", "Labels/$count($orderby=$it)"},
			{"count_only_invalid_count", "Labels/$count($count=false)"},
			{"count_only_invalid_empty", "Labels/$count()"},
			{"count_only_duplicate_options", "Labels/$count($filter=$it eq 'two'),Labels/$count($search=one)"},
		} {
			suite.AddTest(tc.id, "Reject invalid count-only select path: "+tc.expr, func(ctx *TestContext) error {
				resp, err := get(ctx, "/Company", url.Values{"$select": {tc.expr}}, "application/json")
				if err != nil {
					return err
				}
				return ctx.AssertStatusCode(resp, 400)
			})
		}
	}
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
