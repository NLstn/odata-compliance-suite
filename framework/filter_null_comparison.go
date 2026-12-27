package framework

import (
	"fmt"
	"net/url"
	"reflect"
	"slices"
)

func FilterNullComparisonTests(version, spec string) *TestSuite {
	suite := NewTestSuite("Null comparisons ("+version+")", "Verify OData comparison truth values for null and non-null primitive operands.", spec)
	headers := []Header{{Key: "OData-MaxVersion", Value: version}, {Key: "Accept", Value: "application/json;odata.metadata=minimal"}}
	all := []string{"Node 1", "Node 2", "Node 3", "Node 4", "Node 5"}
	roots := []string{"Node 1", "Node 5"}
	children := []string{"Node 2", "Node 3", "Node 4"}
	one := []string{"Node 2", "Node 3"}
	none := []string{}
	cases := []struct {
		name, expr string
		want       []string
	}{
		{"eq_null", "ParentID eq null", roots},
		{"ne_null", "ParentID ne null", children},
		{"gt_null", "ParentID gt null", none},
		{"lt_null", "ParentID lt null", none},
		{"ge_null", "ParentID ge null", roots},
		{"le_null", "ParentID le null", roots},
		{"eq_literal", "ParentID eq 1", one},
		{"ne_literal", "ParentID ne 1", []string{"Node 1", "Node 4", "Node 5"}},
		{"gt_literal", "ParentID gt 1", []string{"Node 4"}},
		{"ge_literal", "ParentID ge 1", children},
		{"lt_literal", "ParentID lt 2", one},
		{"le_literal", "ParentID le 1", one},
		{"not_eq_literal", "not (ParentID eq 1)", []string{"Node 1", "Node 4", "Node 5"}},
		{"not_gt_literal", "not (ParentID gt 1)", []string{"Node 1", "Node 2", "Node 3", "Node 5"}},
		{"not_lt_literal", "not (ParentID lt 2)", []string{"Node 1", "Node 4", "Node 5"}},
		{"not_ge_literal", "not (ParentID ge 1)", roots},
		{"not_le_literal", "not (ParentID le 2)", roots},
		{"not_ne_literal", "not (ParentID ne 1)", one},
		{"not_gt_null", "not (ParentID gt null)", all},
		{"not_ge_null", "not (ParentID ge null)", children},
		{"eq_self", "ParentID eq ParentID", all},
		{"ne_self", "ParentID ne ParentID", none},
		{"ge_self", "ParentID ge ParentID", all},
		{"le_self", "ParentID le ParentID", all},
		{"gt_self", "ParentID gt ParentID", none},
		{"lt_self", "ParentID lt ParentID", none},
		{"eq_other", "ParentID eq ID", none},
		{"ne_other", "ParentID ne ID", all},
		{"lt_other", "ParentID lt ID", children},
		{"not_lt_other", "not (ParentID lt ID)", roots},
		{"not_eq_other", "not (ParentID eq ID)", all},
		{"or_complement", "ParentID eq 1 or ParentID ne 1", all},
		{"and_complement", "ParentID eq 1 and ParentID ne 1", none},
		{"navigation_ne_literal", "Parent/Name ne 'Node 2'", []string{"Node 1", "Node 2", "Node 3", "Node 5"}},
		{"navigation_ge_null", "Parent/ID ge null", roots},
		{"navigation_not_eq", "not (Parent/ID eq 1)", []string{"Node 1", "Node 4", "Node 5"}},
	}
	if version != "4.0" {
		cases = append(cases, struct {
			name, expr string
			want       []string
		}{"in_null", "ParentID in (null,1)", []string{"Node 1", "Node 2", "Node 3", "Node 5"}},
			struct {
				name, expr string
				want       []string
			}{"not_in_nonnull", "not (ParentID in (1,2))", roots},
			struct {
				name, expr string
				want       []string
			}{"not_in_null", "not (ParentID in (null,1))", []string{"Node 4"}})
		cases = append(cases, struct {
			name, expr string
			want       []string
		}{"in_only_null", "ParentID in (null)", roots})

	}
	for _, tc := range cases {
		suite.AddTest(tc.name, "Nullable numeric comparison: "+tc.name, func(ctx *TestContext) error {
			return assertNullComparisonNames(ctx, "/HierarchyNodes", tc.expr, headers, version, tc.want)
		})
	}
	products := []string{"Coffee Mug", "Gaming Mouse Ultra", "Laptop", "Office Chair", "Premium Laptop Pro", "Smartphone", "Wireless Mouse"}
	for _, tc := range []struct {
		name, expr string
		want       []string
	}{
		{"string_eq_null", "Description eq null", products},
		{"string_ne_null", "Description ne null", none},
		{"string_ne_literal", "Description ne 'No fixture'", products},
		{"string_not_gt_literal", "not (Description gt 'No fixture')", products},
		{"string_not_eq_literal", "not (Description eq 'No fixture')", products},
		{"string_ne_property", "Description ne Name", products},
		{"complex_ge_null", "Dimensions/Length ge null", []string{"Office Chair"}},
		{"complex_not_ge", "not (Dimensions/Length ge 0)", []string{"Office Chair"}},
	} {
		suite.AddTest(tc.name, "Nullable string comparison: "+tc.name, func(ctx *TestContext) error {
			return assertNullComparisonNames(ctx, "/Products", tc.expr, headers, version, tc.want)
		})
	}
	return suite
}

func assertNullComparisonNames(ctx *TestContext, path, expr string, headers []Header, version string, want []string) error {
	r, e := ctx.GET(path+"?"+url.Values{"$filter": {expr}, "$select": {"Name"}}.Encode(), headers...)
	if e != nil {
		return e
	}
	got := []string{}
	for pages := 0; ; pages++ {
		if e = ctx.AssertStatusCode(r, 200); e != nil {
			return e
		}
		if e = ctx.AssertHeader(r, "OData-Version", version); e != nil {
			return e
		}
		var body map[string]interface{}
		if e = ctx.GetJSON(r, &body); e != nil {
			return e
		}
		rows, ok := body["value"].([]interface{})
		if !ok {
			return fmt.Errorf("missing collection")
		}
		for _, raw := range rows {
			row, ok := raw.(map[string]interface{})
			if !ok {
				return fmt.Errorf("invalid row")
			}
			name, ok := row["Name"].(string)
			if !ok || slices.Contains(got, name) {
				return fmt.Errorf("missing or duplicate fixture name: %v", row)
			}
			got = append(got, name)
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
		r, e = ctx.GETNextLink(next, headers...)
		if e != nil {
			return e
		}
	}
	slices.Sort(got)
	if !reflect.DeepEqual(got, want) {
		return fmt.Errorf("got names %v, want %v", got, want)
	}
	return nil
}
