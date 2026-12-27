package framework

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/big"
	"net/url"
	"reflect"
	"strings"
)

// ExpandedPropertyOptionTests checks that local options belong to the child
// property, not the parent's collection or a different expanded entity.
func ExpandedPropertyOptionTests(version, spec string) *TestSuite {
	suite := NewTestSuite("Property-local options inside expand ("+version+")", "Verify selected expanded structural collections and complex computations.", spec)
	headers := func(accept string) []Header {
		return []Header{{Key: "OData-Version", Value: version}, {Key: "OData-MaxVersion", Value: version}, {Key: "Accept", Value: accept}}
	}
	read := func(ctx *TestContext, path string, params url.Values, accept string) (map[string]interface{}, error) {
		resp, err := ctx.GET(path+"?"+params.Encode(), headers(accept)...)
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
		d := json.NewDecoder(bytes.NewReader(resp.Body))
		d.UseNumber()
		err = d.Decode(&obj)
		return obj, err
	}
	one := func(obj map[string]interface{}, key string) (map[string]interface{}, error) {
		rows, ok := obj[key].([]interface{})
		if !ok || len(rows) != 1 {
			return nil, fmt.Errorf("expected exactly one %s entity, got %v", key, obj[key])
		}
		row, ok := rows[0].(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("invalid %s entity", key)
		}
		return row, nil
	}
	fixture := func(ctx *TestContext, name string) (map[string]interface{}, error) {
		obj, err := read(ctx, "/Products", url.Values{"$filter": {"Name eq '" + name + "'"}, "$select": {"ID,Name,CategoryID"}}, "application/json")
		if err != nil {
			return nil, err
		}
		row, err := one(obj, "value")
		if err != nil {
			return nil, err
		}
		if row["Name"] != name || row["ID"] == nil || row["CategoryID"] == nil {
			return nil, fmt.Errorf("missing known %s fixture", name)
		}
		return row, nil
	}
	project := func(ctx *TestContext, child, selection, parentSelect, accept string, keyed bool, alias string) (map[string]interface{}, map[string]interface{}, error) {
		row, err := fixture(ctx, child)
		if err != nil {
			return nil, nil, err
		}
		params := url.Values{"$expand": {"Products($filter=Name eq '" + child + "';$select=" + selection + ")"}}
		path := "/Categories"
		if keyed {
			path += fmt.Sprintf("(%v)", row["CategoryID"])
		} else {
			params.Set("$filter", fmt.Sprintf("ID eq %v", row["CategoryID"]))
		}
		if parentSelect != "" {
			params.Set("$select", parentSelect)
		}
		if alias != "" {
			params.Set("@term", alias)
		}
		parent, err := read(ctx, path, params, accept)
		if err != nil {
			return nil, nil, err
		}
		if !keyed {
			parent, err = one(parent, "value")
			if err != nil {
				return nil, nil, err
			}
		}
		expanded, err := one(parent, "Products")
		if err != nil {
			return nil, nil, err
		}
		if id, ok := expanded["ID"]; ok && id != row["ID"] {
			return nil, nil, fmt.Errorf("wrong expanded fixture")
		}
		return parent, expanded, nil
	}
	labels := func(obj map[string]interface{}, want []string, count interface{}, countOnly bool) error {
		raw, present := obj["Labels"]
		if countOnly {
			if present {
				return fmt.Errorf("count-only select unexpectedly returned collection")
			}
		} else {
			actual, ok := raw.([]interface{})
			if !ok {
				return fmt.Errorf("missing selected Labels")
			}
			got := make([]string, len(actual))
			for i, x := range actual {
				v, ok := x.(string)
				if !ok {
					return fmt.Errorf("non-string Labels member")
				}
				got[i] = v
			}
			if !reflect.DeepEqual(got, want) {
				return fmt.Errorf("Labels=%v, want %v", got, want)
			}
		}
		if count != nil {
			got, ok := obj["Labels@odata.count"]
			if !ok {
				got, ok = obj["Labels@count"]
			}
			if !ok || got != count {
				return fmt.Errorf("Labels count=%v (%T), want %v (%T)", got, got, count, count)
			}
		}
		return nil
	}
	type collectionCase struct {
		id, child, selection, accept, alias string
		want                                []string
		count                               interface{}
		countOnly                           bool
	}
	cases := []collectionCase{
		{"ordered_page", "Laptop", "Labels($orderby=$it;$top=1;$count=true)", "application/json", "", []string{"featured"}, json.Number("2"), false},
		{"skip", "Laptop", "Labels($skip=1;$count=true)", "application/json", "", []string{"featured"}, json.Number("2"), false},
		{"zero", "Laptop", "Labels($top=0;$count=true)", "application/json", "", []string{}, json.Number("2"), false},
		{"mixed_case", "Laptop", "Labels(OrDeRbY=$it DESC;ToP=1;CoUnT=true)", "application/json", "", []string{"portable"}, json.Number("2"), false},
		{"filter", "Laptop", "Labels($filter=contains($it,'port');$count=true)", "application/json", "", []string{"portable"}, json.Number("1"), false},
		{"filter_alias", "Laptop", "Labels($filter=$it eq @term;$count=true)", "application/json", "'featured'", []string{"featured"}, json.Number("1"), false},
		{"search", "Office Chair", "Labels($search=alpha AND beta;$count=true)", "application/json", "", []string{"alpha beta"}, json.Number("1"), false},
		{"filter_search_page", "Office Chair", "Labels($filter=contains(tolower($it),'alpha');$search=alpha;$orderby=$it;$skip=1;$top=1;$count=true)", "application/json", "", []string{"ALPHA"}, json.Number("4"), false},
		{"filtered_none", "Laptop", "Labels($filter=$it eq 'not present';$count=true)", "application/json", "", []string{}, json.Number("0"), false},
		{"ieee754_count", "Laptop", "Labels($count=true;$top=1)", "application/json;odata.metadata=none;IEEE754Compatible=true", "", []string{"portable"}, "2", false},
	}
	if version == "4.02" {
		cases = append(cases,
			collectionCase{"count_only", "Laptop", "Labels/$count", "application/json", "", nil, json.Number("2"), true},
			collectionCase{"count_only_filter", "Laptop", "Labels/$count($filter=$it eq 'featured')", "application/json", "", nil, json.Number("1"), true},
			collectionCase{"count_only_union", "Laptop", "Labels,Labels/$count($filter=$it eq 'featured')", "application/json", "", []string{"portable", "featured"}, json.Number("1"), false})
	}
	for _, tc := range cases {
		suite.AddTest(tc.id, "Expanded collection projection: "+tc.selection, func(ctx *TestContext) error {
			for _, keyed := range []bool{false, true} {
				for _, parentSelect := range []string{"", "Name"} {
					_, child, err := project(ctx, tc.child, tc.selection, parentSelect, tc.accept, keyed, tc.alias)
					if err != nil {
						return err
					}
					if err = labels(child, tc.want, tc.count, tc.countOnly); err != nil {
						return err
					}
				}
			}
			return nil
		})
	}
	suite.AddTest("independent_root_child", "Parent and child collection options operate separately", func(ctx *TestContext) error {
		for _, keyed := range []bool{false, true} {
			parent, child, err := project(ctx, "Laptop", "Labels($orderby=$it;$top=1;$count=true)", "Name,Labels($filter=$it eq 'alpha';$count=true;$top=1)", "application/json", keyed, "")
			if err != nil {
				return err
			}
			if err = labels(parent, []string{"alpha"}, json.Number("2"), false); err != nil {
				return err
			}
			if err = labels(child, []string{"featured"}, json.Number("2"), false); err != nil {
				return err
			}
		}
		return nil
	})
	suite.AddTest("single_navigation", "Apply selected options to a single-valued expanded entity", func(ctx *TestContext) error {
		for _, keyed := range []bool{false, true} {
			row, err := fixture(ctx, "Laptop")
			if err != nil {
				return err
			}
			path := "/ProductDescriptions"
			params := url.Values{"$select": {"Description"}, "$expand": {"Product($select=Labels($top=1;$count=true))"}}
			if keyed {
				path += fmt.Sprintf("(ProductID=%v,LanguageKey='EN')", row["ID"])
			} else {
				params.Set("$filter", fmt.Sprintf("ProductID eq %v and LanguageKey eq 'EN'", row["ID"]))
			}
			parent, err := read(ctx, path, params, "application/json")
			if err != nil {
				return err
			}
			if !keyed {
				parent, err = one(parent, "value")
				if err != nil {
					return err
				}
			}
			product, ok := parent["Product"].(map[string]interface{})
			if !ok {
				return fmt.Errorf("missing expanded Product")
			}
			if err = labels(product, []string{"portable"}, json.Number("2"), false); err != nil {
				return err
			}
		}
		return nil
	})
	suite.AddTest("deep_expansion", "Nested expanded child options work through an unprojected ancestor", func(ctx *TestContext) error {
		row, err := fixture(ctx, "Laptop")
		if err != nil {
			return err
		}
		params := url.Values{"$expand": {"Products($filter=Name eq 'Laptop';$expand=Category($select=Labels($filter=$it eq 'alpha';$top=1;$count=true)))"}}
		parent, err := read(ctx, fmt.Sprintf("/Categories(%v)", row["CategoryID"]), params, "application/json")
		if err != nil {
			return err
		}
		product, err := one(parent, "Products")
		if err != nil {
			return err
		}
		category, ok := product["Category"].(map[string]interface{})
		if !ok {
			return fmt.Errorf("missing nested Category")
		}
		return labels(category, []string{"alpha"}, json.Number("2"), false)
	})
	suite.AddTest("related_collection_expansion", "Related collection reads also apply options on their expanded entities", func(ctx *TestContext) error {
		row, err := fixture(ctx, "Laptop")
		if err != nil {
			return err
		}
		params := url.Values{"$filter": {"Name eq 'Laptop'"}, "$select": {"Name"}, "$expand": {"Category($select=Labels($filter=$it eq 'alpha';$top=1;$count=true))"}}
		obj, err := read(ctx, fmt.Sprintf("/Categories(%v)/Products", row["CategoryID"]), params, "application/json")
		if err != nil {
			return err
		}
		product, err := one(obj, "value")
		if err != nil {
			return err
		}
		category, ok := product["Category"].(map[string]interface{})
		if !ok {
			return fmt.Errorf("missing expanded Category")
		}
		return labels(category, []string{"alpha"}, json.Number("2"), false)
	})
	suite.AddTest("distinct_parent_counts", "Property-local counts are evaluated independently for distinct expanded categories", func(ctx *TestContext) error {
		obj, err := read(ctx, "/Products", url.Values{"$filter": {"Name eq 'Laptop' or Name eq 'Coffee Mug'"}, "$select": {"Name"}, "$expand": {"Category($select=Labels($top=1;$count=true))"}}, "application/json")
		if err != nil {
			return err
		}
		rows, ok := obj["value"].([]interface{})
		if !ok || len(rows) != 2 {
			return fmt.Errorf("expected two distinct parent fixtures")
		}
		seen := map[string]bool{}
		for _, raw := range rows {
			row, ok := raw.(map[string]interface{})
			if !ok {
				return fmt.Errorf("invalid parent")
			}
			name, ok := row["Name"].(string)
			if !ok || seen[name] {
				return fmt.Errorf("missing or duplicate parent name")
			}
			seen[name] = true
			category, ok := row["Category"].(map[string]interface{})
			if !ok {
				return fmt.Errorf("missing expanded Category")
			}
			switch name {
			case "Laptop":
				err = labels(category, []string{"zeta"}, json.Number("4"), false)
			case "Coffee Mug":
				err = labels(category, []string{"only"}, json.Number("1"), false)
			default:
				return fmt.Errorf("unexpected parent %s", name)
			}
			if err != nil {
				return err
			}
		}
		return nil
	})
	// Exact numeric comparison does not round Int64 through floating point.
	verify := func(obj map[string]interface{}, want map[string]interface{}) error {
		raw, present := obj["Dimensions"]
		if want == nil {
			if !present || raw != nil {
				return fmt.Errorf("absent complex root must stay null")
			}
			return nil
		}
		d, ok := raw.(map[string]interface{})
		if !ok {
			return fmt.Errorf("missing computed complex value")
		}
		for k, w := range want {
			got, exists := d[k]
			if n, ok := w.(json.Number); ok {
				g, ok := got.(json.Number)
				a, aok := new(big.Rat).SetString(string(g))
				b, bok := new(big.Rat).SetString(string(n))
				if exists && ok && aok && bok && a.Cmp(b) == 0 {
					continue
				}
			} else if exists && got == w {
				continue
			}
			return fmt.Errorf("computed %s=%v, want %v", k, got, w)
		}
		return nil
	}
	for _, tc := range []struct {
		id, child, selection, accept string
		want                         map[string]interface{}
	}{
		{"compute_area", "Laptop", "Dimensions($compute=Length mul Width as Area;$select=Area,Unit)", "application/json", map[string]interface{}{"Area": json.Number("887.5"), "Unit": "cm"}},
		{"compute_union", "Laptop", "Dimensions($compute=Length mul Width as Area;$select=Area),Dimensions/Width", "application/json", map[string]interface{}{"Area": json.Number("887.5"), "Width": json.Number("25")}},
		{"compute_case", "Laptop", "Dimensions(CoMpUtE=Length mul Width AS Area;SeLeCt=Area)", "application/json", map[string]interface{}{"Area": json.Number("887.5")}},
		{"compute_int64", "Laptop", "Dimensions($compute=SampleCount add 1 as Increased;$select=Increased)", "application/json", map[string]interface{}{"Increased": json.Number("9007199254740994")}},
		{"compute_ieee754", "Laptop", "Dimensions($compute=SampleCount add 1 as Increased;$select=Increased,SampleCount)", "application/json;odata.metadata=none;IEEE754Compatible=true", map[string]interface{}{"Increased": "9007199254740994", "SampleCount": "9007199254740993"}},
		{"compute_null_leaf", "Coffee Mug", "Dimensions($compute=SampleCount add 1 as Increased;$select=Increased,Unit)", "application/json", map[string]interface{}{"Increased": nil, "Unit": "cm"}},
		{"compute_null_root", "Office Chair", "Dimensions($compute=Length mul Width as Area;$select=Area)", "application/json", nil},
	} {
		suite.AddTest(tc.id, "Verify child complex computation: "+tc.id, func(ctx *TestContext) error {
			for _, keyed := range []bool{false, true} {
				for _, parentSelect := range []string{"", "Name"} {
					_, child, err := project(ctx, tc.child, tc.selection, parentSelect, tc.accept, keyed, "")
					if err != nil {
						return err
					}
					if err = verify(child, tc.want); err != nil {
						return err
					}
				}
			}
			return nil
		})
	}
	suite.AddTest("compute_and_collection", "Both property-local transformations survive one child select", func(ctx *TestContext) error {
		_, child, err := project(ctx, "Laptop", "Labels($top=1;$count=true),Dimensions($compute=Length mul Width as Area;$select=Area)", "Name", "application/json", true, "")
		if err != nil {
			return err
		}
		if err = labels(child, []string{"portable"}, json.Number("2"), false); err != nil {
			return err
		}
		return verify(child, map[string]interface{}{"Area": json.Number("887.5")})
	})
	for _, tc := range []struct{ id, selection string }{
		{"invalid_duplicate", "Labels($top=1;top=2)"},
		{"invalid_filter", "Labels($filter=Name eq 'Laptop')"},
		{"invalid_order", "Labels($orderby=Name)"},
		{"invalid_compute_alias", "Dimensions($compute=Length as Width;$select=Width)"},
		{"invalid_compute_scope", "Dimensions($compute=Price mul Length as Area;$select=Area)"},
	} {
		suite.AddTest(tc.id, "Invalid property-local child option must be rejected", func(ctx *TestContext) error {
			resp, err := ctx.GET("/Categories?"+url.Values{"$expand": {"Products($select=" + tc.selection + ")"}}.Encode(), headers("application/json")...)
			if err != nil {
				return err
			}
			return ctx.AssertStatusCode(resp, 400)
		})
	}
	suite.AddTest("wildcard_explicit_override", "An explicit expansion takes precedence over the expansion wildcard", func(ctx *TestContext) error {
		row, err := fixture(ctx, "Laptop")
		if err != nil {
			return err
		}
		for _, expr := range []string{"*,Products($filter=Name eq 'Laptop';$select=Labels($top=1;$count=true))", "Products($filter=Name eq 'Laptop';$select=Labels($top=1;$count=true)),*"} {
			obj, err := read(ctx, fmt.Sprintf("/Categories(%v)", row["CategoryID"]), url.Values{"$expand": {expr}}, "application/json")
			if err != nil {
				return err
			}
			child, err := one(obj, "Products")
			if err != nil {
				return err
			}
			if err = labels(child, []string{"portable"}, json.Number("2"), false); err != nil {
				return err
			}
		}
		return nil
	})
	suite.AddTest("duplicate_expand_path", "Reject repeated explicit expansion path with property-local options", func(ctx *TestContext) error {
		resp, err := ctx.GET("/Categories?"+url.Values{"$expand": {"Products($select=Labels($top=1)),Products($select=Labels($count=true))"}}.Encode(), headers("application/json")...)
		if err != nil {
			return err
		}
		return ctx.AssertStatusCode(resp, 400)
	})
	suite.AddTest("computed_context", "Context URL identifies requested computed child member", func(ctx *TestContext) error {
		row, err := fixture(ctx, "Laptop")
		if err != nil {
			return err
		}
		obj, err := read(ctx, fmt.Sprintf("/Categories(%v)", row["CategoryID"]), url.Values{"$expand": {"Products($filter=Name eq 'Laptop';$select=Dimensions($compute=Length mul Width as Area;$select=Area,Unit))"}}, "application/json;odata.metadata=minimal")
		if err != nil {
			return err
		}
		context, ok := obj["@odata.context"].(string)
		if !ok {
			context, ok = obj["@context"].(string)
		}
		if !ok || !strings.Contains(context, "Products(") || !strings.Contains(context, "Dimensions/Area") || !strings.Contains(context, "Dimensions/Unit") {
			return fmt.Errorf("context does not describe the selected expanded complex members: %v", context)
		}
		return nil
	})
	return suite
}
