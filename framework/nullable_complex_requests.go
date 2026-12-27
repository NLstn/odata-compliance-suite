package framework

import (
	"fmt"
	"net/url"
)

// NullableComplexRequestTests distinguishes an absent complex instance from
// a present instance with zero-valued or nullable members. A service may
// include additional accurate properties, but must not fabricate a value.
func NullableComplexRequestTests(version, spec string) *TestSuite {
	suite := NewTestSuite("Nullable complex projections ("+version+")", "Distinguish null complex roots, null leaves and stored zero values.", spec)
	headers := func(level string) []Header {
		return []Header{{Key: "OData-Version", Value: version}, {Key: "OData-MaxVersion", Value: version}, {Key: "Accept", Value: "application/json;odata.metadata=" + level}}
	}
	readCollection := func(ctx *TestContext, path string, params url.Values, level string) ([]map[string]interface{}, error) {
		resp, err := ctx.GET(path+"?"+params.Encode(), headers(level)...)
		if err != nil {
			return nil, err
		}
		if err = ctx.AssertStatusCode(resp, 200); err != nil {
			return nil, err
		}
		if err = ctx.AssertHeader(resp, "OData-Version", version); err != nil {
			return nil, err
		}
		return ctx.ParseEntityCollection(resp)
	}
	fixture := func(ctx *TestContext, name string) (map[string]interface{}, error) {
		// Avoid using the complex representation as the fixture oracle.
		rows, err := readCollection(ctx, "/Products", url.Values{"$filter": {"Name eq '" + name + "'"}, "$select": {"ID,Name,CategoryID"}}, "minimal")
		if err != nil {
			return nil, err
		}
		if len(rows) != 1 || rows[0]["Name"] != name || rows[0]["ID"] == nil {
			return nil, fmt.Errorf("missing fixture %q", name)
		}
		return rows[0], nil
	}
	project := func(ctx *TestContext, name, selection, level string, single bool) (map[string]interface{}, error) {
		p, err := fixture(ctx, name)
		if err != nil {
			return nil, err
		}
		params := url.Values{"$select": {selection}}
		if !single {
			params.Set("$filter", "Name eq '"+name+"'")
			rows, err := readCollection(ctx, "/Products", params, level)
			if err != nil {
				return nil, err
			}
			if len(rows) != 1 {
				return nil, fmt.Errorf("expected exactly one selected fixture")
			}
			return rows[0], nil
		}
		resp, err := ctx.GET(fmt.Sprintf("/Products(%v)?%s", p["ID"], params.Encode()), headers(level)...)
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
	verifyNull := func(obj map[string]interface{}) error {
		v, ok := obj["Dimensions"]
		if !ok || v != nil {
			return fmt.Errorf("known absent Dimensions represented as %v (present=%t)", v, ok)
		}
		return nil
	}
	verifyMembers := func(obj map[string]interface{}, wanted map[string]interface{}) error {
		d, ok := obj["Dimensions"].(map[string]interface{})
		if !ok {
			return fmt.Errorf("stored non-null Dimensions not represented as a complex value")
		}
		for name, value := range wanted {
			if got, present := d[name]; !present || got != value {
				return fmt.Errorf("Dimensions/%s = %v (present=%t), want %v", name, got, present, value)
			}
		}
		return nil
	}
	for _, tc := range []struct{ id, selection, level string }{
		{"null_root", "Dimensions", "minimal"},
		{"null_root_full", "Dimensions", "full"},
		{"null_root_none", "Dimensions", "none"},
		{"null_leaf_path", "Dimensions/SampleCount", "minimal"},
		{"null_scalar_path", "Dimensions/Length", "minimal"},
		{"null_wildcard", "*", "minimal"},
	} {
		suite.AddTest(tc.id, "Absent complex root remains null: "+tc.id, func(ctx *TestContext) error {
			for _, single := range []bool{false, true} {
				obj, err := project(ctx, "Office Chair", tc.selection, tc.level, single)
				if err != nil {
					return err
				}
				if err = verifyNull(obj); err != nil {
					return err
				}
			}
			return nil
		})
	}
	for _, tc := range []struct {
		id, name, selection string
		wanted              map[string]interface{}
	}{
		{"present_root_with_null_leaf", "Coffee Mug", "Dimensions", map[string]interface{}{"Length": float64(8), "Width": float64(8), "Height": float64(10), "Unit": "cm", "SampleCount": nil}},
		{"present_null_leaf_path", "Coffee Mug", "Dimensions/SampleCount", map[string]interface{}{"SampleCount": nil}},
		{"present_zero_root", "Gaming Mouse Ultra", "Dimensions", map[string]interface{}{"Length": float64(0), "Width": float64(0), "Height": float64(0), "Unit": "", "SampleCount": nil}},
		{"present_zero_leaf", "Gaming Mouse Ultra", "Dimensions/Length", map[string]interface{}{"Length": float64(0)}},
		{"present_zero_other_leaf", "Gaming Mouse Ultra", "Dimensions/SampleCount", map[string]interface{}{"SampleCount": nil}},
	} {
		suite.AddTest(tc.id, "Preserve actual stored non-null complex values: "+tc.id, func(ctx *TestContext) error {
			for _, single := range []bool{false, true} {
				obj, err := project(ctx, tc.name, tc.selection, "minimal", single)
				if err != nil {
					return err
				}
				if err = verifyMembers(obj, tc.wanted); err != nil {
					return err
				}
			}
			return nil
		})
	}
	suite.AddTest("distinct_parent_values", "Nullness is tracked separately for each projected entity", func(ctx *TestContext) error {
		rows, err := readCollection(ctx, "/Products", url.Values{"$select": {"Name,Dimensions/SampleCount"}}, "minimal")
		if err != nil {
			return err
		}
		expected := map[string]bool{"Office Chair": false, "Coffee Mug": true, "Gaming Mouse Ultra": true}
		for _, row := range rows {
			name, _ := row["Name"].(string)
			if present, found := expected[name]; found {
				delete(expected, name)
				if present {
					err = verifyMembers(row, map[string]interface{}{"SampleCount": nil})
				} else {
					err = verifyNull(row)
				}
				if err != nil {
					return err
				}
			}
		}
		if len(expected) != 0 {
			return fmt.Errorf("missing distinct projected fixture(s): %v", expected)
		}
		return nil
	})
	suite.AddTest("related_collection", "Related collection projections distinguish null roots and null leaves", func(ctx *TestContext) error {
		for _, name := range []string{"Office Chair", "Coffee Mug"} {
			p, err := fixture(ctx, name)
			if err != nil {
				return err
			}
			if p["CategoryID"] == nil {
				return fmt.Errorf("missing category for %s", name)
			}
			rows, err := readCollection(ctx, fmt.Sprintf("/Categories(%v)/Products", p["CategoryID"]), url.Values{"$filter": {"Name eq '" + name + "'"}, "$select": {"Dimensions/SampleCount"}}, "minimal")
			if err != nil {
				return err
			}
			if len(rows) != 1 {
				return fmt.Errorf("missing related fixture %s", name)
			}
			if name == "Office Chair" {
				err = verifyNull(rows[0])
			} else {
				err = verifyMembers(rows[0], map[string]interface{}{"SampleCount": nil})
			}
			if err != nil {
				return err
			}
		}
		return nil
	})
	if version != "4.0" {
		for _, tc := range []struct{ id, selection string }{
			{"null_nested_select", "Dimensions($select=SampleCount)"},
			{"null_nested_compute", "Dimensions($compute=Length mul Width as Area;$select=Area)"},
		} {
			suite.AddTest(tc.id, "Nested select options preserve an absent complex root: "+tc.id, func(ctx *TestContext) error {
				for _, single := range []bool{false, true} {
					obj, err := project(ctx, "Office Chair", tc.selection, "minimal", single)
					if err != nil {
						return err
					}
					if err = verifyNull(obj); err != nil {
						return err
					}
				}
				return nil
			})
		}
		suite.AddTest("present_nested_null_leaf", "Nested select of a null leaf retains the actual complex instance", func(ctx *TestContext) error {
			for _, single := range []bool{false, true} {
				obj, err := project(ctx, "Coffee Mug", "Dimensions($select=SampleCount)", "minimal", single)
				if err != nil {
					return err
				}
				if err = verifyMembers(obj, map[string]interface{}{"SampleCount": nil}); err != nil {
					return err
				}
			}
			return nil
		})
	}
	return suite
}
