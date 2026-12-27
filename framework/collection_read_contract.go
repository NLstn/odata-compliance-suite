package framework

import (
	"encoding/json"
	"fmt"
	"net/url"
	"reflect"
	"strings"
)

func CollectionReadContractTests(version, spec string) *TestSuite {
	suite := NewTestSuite("Collection and related read contract ("+version+")", "Verify stable order, null placement, page slices, counts and resource path boundaries with exact fixture identities.", spec)
	headers := []Header{{Key: "OData-MaxVersion", Value: version}, {Key: "Accept", Value: "application/json;odata.metadata=minimal"}}
	ordered := []string{"Node 1", "Node 5", "Node 2", "Node 3", "Node 4"}
	descending := []string{"Node 4", "Node 2", "Node 3", "Node 1", "Node 5"}
	complexAsc := []string{"Office Chair", "Gaming Mouse Ultra", "Coffee Mug", "Wireless Mouse", "Smartphone", "Laptop", "Premium Laptop Pro"}
	complexDesc := []string{"Premium Laptop Pro", "Laptop", "Smartphone", "Wireless Mouse", "Coffee Mug", "Gaming Mouse Ultra", "Office Chair"}
	read := func(ctx *TestContext, path string, params url.Values, extra ...Header) ([]string, map[string]interface{}, error) {
		allHeaders := append(append([]Header{}, headers...), extra...)
		if len(params) > 0 {
			path += "?" + params.Encode()
		}
		r, e := ctx.GET(path, allHeaders...)
		if e != nil {
			return nil, nil, e
		}
		names := []string{}
		seen := map[string]bool{}
		var initial map[string]interface{}
		for pages := 0; ; pages++ {
			if e = ctx.AssertStatusCode(r, 200); e != nil {
				return nil, nil, e
			}
			if e = ctx.AssertHeader(r, "OData-Version", version); e != nil {
				return nil, nil, e
			}
			var body map[string]interface{}
			if e = ctx.GetJSON(r, &body); e != nil {
				return nil, nil, e
			}
			if pages == 0 {
				initial = body
			}
			items, ok := body["value"].([]interface{})
			if !ok {
				return nil, nil, fmt.Errorf("missing collection")
			}
			for _, raw := range items {
				row, ok := raw.(map[string]interface{})
				if !ok {
					return nil, nil, fmt.Errorf("invalid row")
				}
				name, ok := row["Name"].(string)
				if !ok || seen[name] {
					return nil, nil, fmt.Errorf("missing or duplicate fixture name: %v", row)
				}
				names = append(names, name)
				seen[name] = true
			}
			next, _ := body["@odata.nextLink"].(string)
			if next == "" && version != "4.0" {
				next, _ = body["@nextLink"].(string)
			}
			if next == "" {
				break
			}
			if pages >= 20 {
				return nil, nil, fmt.Errorf("unexpected continuation chain")
			}
			r, e = ctx.GETNextLink(next, allHeaders...)
			if e != nil {
				return nil, nil, e
			}
		}
		return names, initial, nil
	}
	for _, tc := range []struct {
		id, path, order string
		want            []string
	}{
		{"default_ascending", "/HierarchyNodes", "ParentID,ID", ordered},
		{"nullable_ascending", "/HierarchyNodes", "ParentID asc,ID asc", ordered},
		{"nullable_descending", "/HierarchyNodes", "ParentID desc,ID asc", descending},
		{"navigation_ascending", "/HierarchyNodes", "Parent/ID asc,ID asc", ordered},
		{"navigation_descending", "/HierarchyNodes", "Parent/ID desc,ID asc", descending},
		{"complex_ascending", "/Products", "Dimensions/Length asc,Name asc", complexAsc},
		{"complex_descending", "/Products", "Dimensions/Length desc,Name asc", complexDesc},
	} {
		suite.AddTest(tc.id, "Exact order and null placement: "+tc.id, func(ctx *TestContext) error {
			got, _, e := read(ctx, tc.path, url.Values{"$orderby": {tc.order}, "$select": {"Name"}})
			if e != nil {
				return e
			}
			if !reflect.DeepEqual(got, tc.want) {
				return fmt.Errorf("got order %v, want %v", got, tc.want)
			}
			return nil
		})
	}
	count := func(body map[string]interface{}, want float64) error {
		raw, ok := body["@odata.count"]
		if !ok && version != "4.0" {
			raw, ok = body["@count"]
		}
		if !ok || raw != want {
			return fmt.Errorf("count %v; want %v", raw, want)
		}
		return nil
	}
	for _, tc := range []struct {
		id, filter, search, skip, top string
		want                          []string
		total                         float64
	}{
		{"skip_top_count", "", "", "1", "2", []string{"Node 5", "Node 2"}, 5},
		{"top_zero_count", "", "", "0", "0", []string{}, 5},
		{"skip_past_end", "", "", "10", "2", []string{}, 5},
		{"filtered_count_skips", "ParentID ne null", "", "1", "1", []string{"Node 3"}, 3},
	} {
		suite.AddTest(tc.id, "Exact page and pre-pagination count: "+tc.id, func(ctx *TestContext) error {
			q := url.Values{"$orderby": {"ParentID,ID"}, "$select": {"Name"}, "$skip": {tc.skip}, "$top": {tc.top}, "$count": {"true"}}
			if tc.filter != "" {
				q.Set("$filter", tc.filter)
			}
			got, b, e := read(ctx, "/HierarchyNodes", q, Header{Key: "Prefer", Value: "odata.maxpagesize=1"})
			if e != nil {
				return e
			}
			if !reflect.DeepEqual(got, tc.want) {
				return fmt.Errorf("got %v, want %v", got, tc.want)
			}
			return count(b, tc.total)
		})
	}
	suite.AddTest("skip_before_top_independent_of_option_order", "Skip precedes top in either URL option order", func(ctx *TestContext) error {
		for _, q := range []string{"$orderby=ID&$top=2&$skip=1", "$orderby=ID&$skip=1&$top=2"} {
			got, _, e := read(ctx, "/HierarchyNodes?"+q, nil)
			if e != nil {
				return e
			}
			if !reflect.DeepEqual(got, []string{"Node 2", "Node 3"}) {
				return fmt.Errorf("query %s returned %v", q, got)
			}
		}
		return nil
	})
	for _, p := range []string{"Photo", "Labels", "Dimensions", "Category"} {
		suite.AddTest("orderby_invalid_"+strings.ToLower(p), "Non-sortable property is rejected: "+p, func(ctx *TestContext) error {
			r, e := ctx.GET("/Products?"+url.Values{"$orderby": {p}}.Encode(), headers...)
			if e != nil {
				return e
			}
			return ctx.AssertStatusCode(r, 400)
		})
	}
	suite.AddTest("stable_ties_across_requests", "Nonunique ordering remains stable across top and skip requests", func(ctx *TestContext) error {
		all, _, e := read(ctx, "/HierarchyNodes", url.Values{"$orderby": {"ParentID"}, "$top": {"5"}, "$select": {"Name"}})
		if e != nil {
			return e
		}
		if len(all) != 5 {
			return fmt.Errorf("got %d entities, want five", len(all))
		}
		for i := 0; i < 5; i++ {
			q := url.Values{"$orderby": {"ParentID"}, "$skip": {fmt.Sprint(i)}, "$top": {"1"}, "$select": {"Name"}}
			got, _, e := read(ctx, "/HierarchyNodes", q)
			if e != nil {
				return e
			}
			if !reflect.DeepEqual(got, all[i:i+1]) {
				return fmt.Errorf("unstable page %d: %v vs %v", i, got, all[i:i+1])
			}
		}
		return nil
	})
	suite.AddTest("search_filter_count", "Search and filter intersect before count and paging", func(ctx *TestContext) error {
		got, b, e := read(ctx, "/Products", url.Values{"$search": {"Laptop"}, "$filter": {"Name eq 'Laptop'"}, "$count": {"true"}, "$top": {"1"}, "$select": {"Name"}})
		if e != nil {
			return e
		}
		if !reflect.DeepEqual(got, []string{"Laptop"}) {
			return fmt.Errorf("unexpected matched names %v", got)
		}
		return count(b, 1)
	})
	suite.AddTest("count_segment_ignores_page", "Count segment returns the exact filtered count as text", func(ctx *TestContext) error {
		q := url.Values{"$filter": {"ParentID ne null"}}
		// Only 4.0 defines the result of top/skip on a /$count resource.
		// Later editions say clients SHOULD NOT combine these options.
		if version == "4.0" {
			q.Set("$top", "0")
			q.Set("$skip", "10")
		}
		r, e := ctx.GET("/HierarchyNodes/$count?"+q.Encode(), Header{Key: "OData-MaxVersion", Value: version})
		if e != nil {
			return e
		}
		if e = ctx.AssertStatusCode(r, 200); e != nil {
			return e
		}
		if !strings.HasPrefix(strings.ToLower(r.Headers.Get("Content-Type")), "text/plain") || strings.TrimSpace(string(r.Body)) != "3" {
			return fmt.Errorf("count media type/body %q %q, want text/plain 3", r.Headers.Get("Content-Type"), string(r.Body))
		}
		return nil
	})

	suite.AddTest("duplicate_query_option", "A system query option may not be specified twice", func(ctx *TestContext) error {
		r, e := ctx.GET("/HierarchyNodes?$top=1&$top=2", headers...)
		if e != nil {
			return e
		}
		return ctx.AssertStatusCode(r, 400)
	})
	suite.AddTest("invalid_count", "Invalid $count value is rejected", func(ctx *TestContext) error {
		r, e := ctx.GET("/HierarchyNodes?$count=invalid", headers...)
		if e != nil {
			return e
		}
		return ctx.AssertStatusCode(r, 400)
	})
	suite.AddTest("single_navigation", "Existing parent is returned as a single entity", func(ctx *TestContext) error {
		r, e := ctx.GET("/HierarchyNodes(4)/Parent", headers...)
		if e != nil {
			return e
		}
		if e = ctx.AssertStatusCode(r, 200); e != nil {
			return e
		}
		var body map[string]interface{}
		if e = ctx.GetJSON(r, &body); e != nil {
			return e
		}
		if body["Name"] != "Node 2" || body["ID"] != float64(2) {
			return fmt.Errorf("unexpected parent %v", body)
		}
		return nil
	})
	suite.AddTest("single_navigation_null", "Absent single navigation returns no content", func(ctx *TestContext) error {
		r, e := ctx.GET("/HierarchyNodes(1)/Parent", headers...)
		if e != nil {
			return e
		}
		if e = ctx.AssertStatusCode(r, 204); e != nil {
			return e
		}
		if len(r.Body) != 0 {
			return fmt.Errorf("204 contains a body")
		}
		return nil
	})
	suite.AddTest("single_reference", "Existing parent reference points to the actual entity", func(ctx *TestContext) error {
		r, e := ctx.GET("/HierarchyNodes(4)/Parent/$ref", headers...)
		if e != nil {
			return e
		}
		if e = ctx.AssertStatusCode(r, 200); e != nil {
			return e
		}
		var body map[string]interface{}
		if e = ctx.GetJSON(r, &body); e != nil {
			return e
		}
		id, _ := body["@odata.id"].(string)
		if id == "" && version != "4.0" {
			id, _ = body["@id"].(string)
		}
		u, e := url.Parse(id)
		if e != nil || !strings.HasSuffix(u.Path, "/HierarchyNodes(2)") {
			return fmt.Errorf("wrong parent reference %q", id)
		}
		if _, ok := body["Name"]; ok {
			return fmt.Errorf("reference includes entity data")
		}
		return nil
	})
	suite.AddTest("null_reference", "Absent single reference returns 204 or 404", func(ctx *TestContext) error {
		r, e := ctx.GET("/HierarchyNodes(1)/Parent/$ref", headers...)
		if e != nil {
			return e
		}
		if r.StatusCode != 204 && r.StatusCode != 404 {
			return fmt.Errorf("status %d, want 204 or 404", r.StatusCode)
		}
		if r.StatusCode == 204 && len(r.Body) != 0 {
			return fmt.Errorf("204 contains a body")
		}
		return nil
	})
	suite.AddTest("related_collection", "Related collection has exactly the known products", func(ctx *TestContext) error {
		r, e := ctx.GET("/Categories?"+url.Values{"$filter": {"Name eq 'Electronics'"}, "$select": {"ID,Name"}}.Encode(), headers...)
		if e != nil {
			return e
		}
		if e = ctx.AssertStatusCode(r, 200); e != nil {
			return e
		}
		var b struct{ Value []struct{ ID string } }
		if e = json.Unmarshal(r.Body, &b); e != nil || len(b.Value) != 1 || b.Value[0].ID == "" {
			return fmt.Errorf("missing Electronics fixture")
		}
		got, _, e := read(ctx, "/Categories("+b.Value[0].ID+")/Products", url.Values{"$orderby": {"Name"}, "$select": {"Name"}})
		if e != nil {
			return e
		}
		want := []string{"Gaming Mouse Ultra", "Laptop", "Premium Laptop Pro", "Smartphone", "Wireless Mouse"}
		if !reflect.DeepEqual(got, want) {
			return fmt.Errorf("related names %v; want %v", got, want)
		}
		return nil
	})

	suite.AddTest("root_reference", "Root reference preserves the actual canonical entity ID", func(ctx *TestContext) error {
		r, e := ctx.GET("/HierarchyNodes(4)/$ref", headers...)
		if e != nil {
			return e
		}
		if e = ctx.AssertStatusCode(r, 200); e != nil {
			return e
		}
		var body map[string]interface{}
		if e = ctx.GetJSON(r, &body); e != nil {
			return e
		}
		id, _ := body["@odata.id"].(string)
		if id == "" && version != "4.0" {
			id, _ = body["@id"].(string)
		}
		u, e := url.Parse(id)
		if e != nil || !strings.HasSuffix(u.Path, "/HierarchyNodes(4)") {
			return fmt.Errorf("wrong canonical reference %q", id)
		}
		if _, ok := body["Name"]; ok {
			return fmt.Errorf("reference includes entity data")
		}
		return nil
	})
	suite.AddTest("collection_reference_page", "Collection references preserve exact identity, page order and count", func(ctx *TestContext) error {
		q := url.Values{"$orderby": {"ID"}, "$skip": {"1"}, "$top": {"2"}, "$count": {"true"}}
		allHeaders := append(append([]Header{}, headers...), Header{Key: "Prefer", Value: "odata.maxpagesize=1"})
		r, e := ctx.GET("/HierarchyNodes/$ref?"+q.Encode(), allHeaders...)
		if e != nil {
			return e
		}
		got := []string{}
		for pages := 0; ; pages++ {
			if e = ctx.AssertStatusCode(r, 200); e != nil {
				return e
			}
			var body map[string]interface{}
			if e = ctx.GetJSON(r, &body); e != nil {
				return e
			}
			if pages == 0 {
				if e = count(body, 5); e != nil {
					return e
				}
			}
			rows, ok := body["value"].([]interface{})
			if !ok {
				return fmt.Errorf("missing reference collection")
			}
			for _, raw := range rows {
				row, ok := raw.(map[string]interface{})
				if !ok {
					return fmt.Errorf("invalid reference")
				}
				id, _ := row["@odata.id"].(string)
				if id == "" && version != "4.0" {
					id, _ = row["@id"].(string)
				}
				u, e := url.Parse(id)
				if e != nil || id == "" {
					return fmt.Errorf("invalid reference %q", id)
				}
				got = append(got, strings.TrimPrefix(u.Path, "/"))
				if _, ok := row["Name"]; ok {
					return fmt.Errorf("reference includes entity data")
				}
			}
			next, _ := body["@odata.nextLink"].(string)
			if next == "" && version != "4.0" {
				next, _ = body["@nextLink"].(string)
			}
			if next == "" {
				break
			}
			if pages >= 20 {
				return fmt.Errorf("unexpected continuation chain")
			}
			r, e = ctx.GETNextLink(next, allHeaders...)
			if e != nil {
				return e
			}
		}
		if !reflect.DeepEqual(got, []string{"HierarchyNodes(2)", "HierarchyNodes(3)"}) {
			return fmt.Errorf("got references %v", got)
		}
		return nil
	})
	// Use a known product without descriptions to assert empty related results,
	// rather than accepting an empty result from a populated collection.
	suite.AddTest("empty_related_references", "An empty relationship returns an empty reference collection", func(ctx *TestContext) error {
		r, e := ctx.GET("/Products?"+url.Values{"$filter": {"Name eq 'Office Chair'"}, "$select": {"ID,Name"}}.Encode(), headers...)
		if e != nil {
			return e
		}
		if e = ctx.AssertStatusCode(r, 200); e != nil {
			return e
		}
		var b struct{ Value []struct{ ID string } }
		if e = json.Unmarshal(r.Body, &b); e != nil || len(b.Value) != 1 || b.Value[0].ID == "" {
			return fmt.Errorf("missing Office Chair fixture")
		}
		id := b.Value[0].ID
		r, e = ctx.GET("/Products("+id+")/Descriptions/$ref", headers...)
		if e != nil {
			return e
		}
		if e = ctx.AssertStatusCode(r, 200); e != nil {
			return e
		}
		var body map[string]interface{}
		if e = ctx.GetJSON(r, &body); e != nil {
			return e
		}
		rows, ok := body["value"].([]interface{})
		if !ok || len(rows) != 0 {
			return fmt.Errorf("expected empty reference collection, got %v", body)
		}
		if body["@odata.nextLink"] != nil || body["@nextLink"] != nil {
			return fmt.Errorf("empty references have continuation")
		}
		return nil
	})

	suite.AddTest("entity_id_resolve", "A reference entity-id resolves to the same entity", func(ctx *TestContext) error {
		r, e := ctx.GET("/HierarchyNodes(4)/$ref", headers...)
		if e != nil {
			return e
		}
		if e = ctx.AssertStatusCode(r, 200); e != nil {
			return e
		}
		var body map[string]interface{}
		if e = ctx.GetJSON(r, &body); e != nil {
			return e
		}
		id, _ := body["@odata.id"].(string)
		if id == "" && version != "4.0" {
			id, _ = body["@id"].(string)
		}
		if id == "" {
			return fmt.Errorf("missing entity-id")
		}
		r, e = ctx.GET("/$entity?"+url.Values{"$id": {id}}.Encode(), headers...)
		if e != nil {
			return e
		}
		if e = ctx.AssertStatusCode(r, 200); e != nil {
			return e
		}
		var entity map[string]interface{}
		if e = ctx.GetJSON(r, &entity); e != nil {
			return e
		}
		if entity["ID"] != float64(4) || entity["Name"] != "Node 4" {
			return fmt.Errorf("wrong resolved entity %v", entity)
		}
		return nil
	})
	suite.AddTest("entity_id_missing", "Entity-id resolution requires the $id query option", func(ctx *TestContext) error {
		r, e := ctx.GET("/$entity", headers...)
		if e != nil {
			return e
		}
		return ctx.AssertStatusCode(r, 400)
	})
	suite.AddTest("format_overrides_accept", "The explicit JSON format overrides a conflicting Accept value", func(ctx *TestContext) error {
		r, e := ctx.GET("/HierarchyNodes(4)?$format=json", Header{Key: "OData-MaxVersion", Value: version}, Header{Key: "Accept", Value: "application/xml"})
		if e != nil {
			return e
		}
		if e = ctx.AssertStatusCode(r, 200); e != nil {
			return e
		}
		if !strings.HasPrefix(strings.ToLower(r.Headers.Get("Content-Type")), "application/json") {
			return fmt.Errorf("unexpected media type %q", r.Headers.Get("Content-Type"))
		}
		var body map[string]interface{}
		if e = ctx.GetJSON(r, &body); e != nil {
			return e
		}
		if body["Name"] != "Node 4" {
			return fmt.Errorf("wrong formatted entity")
		}
		return nil
	})
	if version == "4.02" {
		suite.AddTest("schema_current", "Advertised schema version binds a data request", func(ctx *TestContext) error {
			r, e := ctx.GET("/$metadata?$schemaversion=*", Header{Key: "OData-MaxVersion", Value: version})
			if e != nil {
				return e
			}
			if e = ctx.AssertStatusCode(r, 200); e != nil {
				return e
			}
			if !strings.Contains(string(r.Body), "Core.SchemaVersion") || !strings.Contains(string(r.Body), "1.0") {
				return fmt.Errorf("reference schema version not advertised")
			}
			r, e = ctx.GET("/HierarchyNodes(4)?$schemaversion=1.0", headers...)
			if e != nil {
				return e
			}
			if e = ctx.AssertStatusCode(r, 200); e != nil {
				return e
			}
			var body map[string]interface{}
			if e = ctx.GetJSON(r, &body); e != nil {
				return e
			}
			if body["Name"] != "Node 4" {
				return fmt.Errorf("wrong version-bound entity")
			}
			return nil
		})
		suite.AddTest("schema_unknown", "Unknown schema version is not found", func(ctx *TestContext) error {
			r, e := ctx.GET("/HierarchyNodes(4)?$schemaversion=__missing_version__", headers...)
			if e != nil {
				return e
			}
			return ctx.AssertStatusCode(r, 404)
		})
	}
	suite.AddTest("singleton_reference", "A singleton reference identifies the singleton, not a collection", func(ctx *TestContext) error {
		r, e := ctx.GET("/Company/$ref", headers...)
		if e != nil {
			return e
		}
		if e = ctx.AssertStatusCode(r, 200); e != nil {
			return e
		}
		var body map[string]interface{}
		if e = ctx.GetJSON(r, &body); e != nil {
			return e
		}
		id, _ := body["@odata.id"].(string)
		if id == "" && version != "4.0" {
			id, _ = body["@id"].(string)
		}
		u, e := url.Parse(id)
		if e != nil || !strings.HasSuffix(u.Path, "/Company") {
			return fmt.Errorf("wrong singleton reference %q", id)
		}
		if _, ok := body["value"]; ok {
			return fmt.Errorf("singleton reference is a collection")
		}
		return nil
	})
	suite.AddTest("singleton_count_invalid", "Singleton itself is not a collection", func(ctx *TestContext) error {
		r, e := ctx.GET("/Company/$count", headers...)
		if e != nil {
			return e
		}
		if r.StatusCode != 400 && r.StatusCode != 404 {
			return fmt.Errorf("status %d, want 400 or 404", r.StatusCode)
		}
		return nil
	})
	suite.AddTest("chained_raw_property", "Terminal $value survives navigation through a related entity", func(ctx *TestContext) error {
		r, e := ctx.GET("/HierarchyNodes(4)/Parent/Name/$value", Header{Key: "OData-MaxVersion", Value: version}, Header{Key: "Accept", Value: "text/plain"})
		if e != nil {
			return e
		}
		if e = ctx.AssertStatusCode(r, 200); e != nil {
			return e
		}
		if string(r.Body) != "Node 2" {
			return fmt.Errorf("raw value %q, want Node 2", string(r.Body))
		}
		return nil
	})
	for _, tc := range []struct{ id, path string }{
		{"unknown_navigation", "/HierarchyNodes(4)/Unmapped"},
		{"structural_reference_invalid", "/HierarchyNodes(4)/Name/$ref"},
		{"singleton_structural_reference_invalid", "/Company/Name/$ref"},
		{"collection_structural_reference_invalid", "/Company/Labels/$ref"},
		{"scalar_suffix_invalid", "/Company/Name/unmapped"},
		{"chained_scalar_suffix_invalid", "/HierarchyNodes(4)/Parent/Name/unmapped"},
		{"unannotated_collection_ordinal", "/Company/Labels/0"},
	} {
		suite.AddTest(tc.id, "Unaddressable property or reference returns 404", func(ctx *TestContext) error {
			r, e := ctx.GET(tc.path, headers...)
			if e != nil {
				return e
			}
			return ctx.AssertStatusCode(r, 404)
		})
	}
	for _, tc := range []struct{ id, path string }{
		{"count_terminal", "/HierarchyNodes/$count/unmapped"},
		{"value_terminal", "/HierarchyNodes(4)/Name/$value/unmapped"},
		{"ref_terminal", "/HierarchyNodes(4)/Parent/$ref/unmapped"},
		{"multiple_terminals", "/HierarchyNodes(4)/Name/$value/$ref"},
	} {
		suite.AddTest(tc.id, "A terminal resource segment cannot have a suffix", func(ctx *TestContext) error {
			r, e := ctx.GET(tc.path, headers...)
			if e != nil {
				return e
			}
			if r.StatusCode != 400 && r.StatusCode != 404 {
				return fmt.Errorf("status %d, want 400 or 404", r.StatusCode)
			}
			return nil
		})
	}
	suite.AddTest("batch_invalid_scalar_suffix", "Batch GET also rejects an invalid scalar suffix", func(ctx *TestContext) error {
		body := strings.Join([]string{"--read_path_boundary", "Content-Type: application/http", "Content-Transfer-Encoding: binary", "", "GET Company/Name/unmapped HTTP/1.1", "Accept: application/json", "", "", "--read_path_boundary--", ""}, "\r\n")
		r, e := ctx.POSTRaw("/$batch", []byte(body), "multipart/mixed; boundary=read_path_boundary", Header{Key: "OData-MaxVersion", Value: version})
		if e != nil {
			return e
		}
		if e = ctx.AssertStatusCode(r, 200); e != nil {
			return e
		}
		if !strings.Contains(string(r.Body), "HTTP/1.1 404") {
			return fmt.Errorf("batch did not return 404: %s", r.Body)
		}
		return nil
	})
	return suite
}
