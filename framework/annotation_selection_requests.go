package framework

import (
	"fmt"
	"net/url"
	"strings"
)

func AnnotationSelectionRequestTests(version, spec string) *TestSuite {
	suite := NewTestSuite("Selected instance annotations ("+version+")", "Verify explicitly selected known annotation values irrespective of optional annotation preferences.", spec)
	const term = "Org.OData.Core.V1.Description"
	const longTerm = "Org.OData.Core.V1.LongDescription"
	get := func(ctx *TestContext, path string, params url.Values, level, prefer string) (map[string]interface{}, error) {
		headers := []Header{{Key: "OData-Version", Value: version}, {Key: "OData-MaxVersion", Value: version}, {Key: "Accept", Value: "application/json;odata.metadata=" + level}}
		if prefer != "" {
			headers = append(headers, Header{Key: "Prefer", Value: prefer})
		}
		if len(params) > 0 {
			path += "?" + params.Encode()
		}
		resp, err := ctx.GET(path, headers...)
		if err != nil {
			return nil, err
		}
		if err = ctx.AssertStatusCode(resp, 200); err != nil {
			return nil, err
		}
		if err = ctx.AssertHeader(resp, "OData-Version", version); err != nil {
			return nil, err
		}
		var body map[string]interface{}
		err = ctx.GetJSON(resp, &body)
		return body, err
	}
	one := func(obj map[string]interface{}) (map[string]interface{}, error) {
		rows, ok := obj["value"].([]interface{})
		if !ok || len(rows) != 1 {
			return nil, fmt.Errorf("expected exactly one fixture")
		}
		row, ok := rows[0].(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("invalid fixture")
		}
		return row, nil
	}
	fixture := func(ctx *TestContext) (string, error) {
		body, err := get(ctx, "/Products", url.Values{"$filter": {"Name eq 'Laptop'"}, "$select": {"ID,Name"}}, "full", "")
		if err != nil {
			return "", err
		}
		p, err := one(body)
		if err != nil {
			return "", err
		}
		if p["Name"] != "Laptop" || p["ID"] == nil {
			return "", fmt.Errorf("missing known Laptop fixture")
		}
		// The fixture declares these terms; ensure the reference representation
		// actually contains their specified values in full metadata.
		if p["@"+term] != "Product catalog fixture" || p["@"+term+"#Short"] != "Product fixture" {
			return "", fmt.Errorf("missing configured fixture annotations")
		}
		return fmt.Sprintf("/Products(%v)", p["ID"]), nil
	}
	project := func(ctx *TestContext, expr, level, prefer string, collection bool, alias bool) (map[string]interface{}, error) {
		path, err := fixture(ctx)
		if err != nil {
			return nil, err
		}
		params := url.Values{"$select": {expr}}
		if collection {
			path = "/Products"
			params.Set("$filter", "Name eq 'Laptop'")
		}
		if alias {
			path = "/Products"
			params.Set("$filter", "Name eq @p")
			params.Set("@p", "'Laptop'")
			collection = true
		}
		body, err := get(ctx, path, params, level, prefer)
		if err != nil {
			return nil, err
		}
		if !collection {
			return body, nil
		}
		return one(body)
	}
	verify := func(row map[string]interface{}, key string, want interface{}) error {
		value, present := row[key]
		// Standard vocabulary aliases may be used for a term declared in metadata.
		if !present && strings.Contains(key, "Org.OData.Core.V1.") {
			value, present = row[strings.Replace(key, "Org.OData.Core.V1.", "Core.", 1)]
		}
		if !present || value != want {
			return fmt.Errorf("selected annotation %s=%v (present=%t), want %v", key, value, present, want)
		}
		return nil
	}
	for _, tc := range []struct {
		id, selection, key, level, prefer string
		want                              string
	}{
		{"minimal", "Name,@" + term, "@" + term, "minimal", "", "Product catalog fixture"},
		{"full", "Name,@" + term, "@" + term, "full", "", "Product catalog fixture"},
		{"none", "Name,@" + term, "@" + term, "none", "", "Product catalog fixture"},
		{"excluded_preference", "Name,@" + term, "@" + term, "minimal", `odata.include-annotations="-*"`, "Product catalog fixture"},
		{"excluded_full", "Name,@" + term, "@" + term, "full", `odata.include-annotations="-*"`, "Product catalog fixture"},
		{"unrelated_preference", "Name,@" + term, "@" + term, "minimal", `odata.include-annotations="Org.OData.Validation.V1.*"`, "Product catalog fixture"},
		{"qualified", "Name,@" + term + "#Short", "@" + term + "#Short", "minimal", "", "Product fixture"},
		{"qualified_excluded", "Name,@" + term + "#Short", "@" + term + "#Short", "full", `odata.include-annotations="-*"`, "Product fixture"},
		{"namespace_alias", "Name,@Core.Description", "@" + term, "minimal", "", "Product catalog fixture"},
		{"annotation_only", "@" + term, "@" + term, "minimal", "", "Product catalog fixture"},
		{"wildcard_union", "*,@" + term, "@" + term, "minimal", "", "Product catalog fixture"},
	} {
		suite.AddTest(tc.id, "Explicit instance annotation preserves its actual value", func(ctx *TestContext) error {
			for _, collection := range []bool{false, true} {
				obj, err := project(ctx, tc.selection, tc.level, tc.prefer, collection, false)
				if err != nil {
					return err
				}
				if err = verify(obj, tc.key, tc.want); err != nil {
					return err
				}
				if tc.id != "annotation_only" && obj["Name"] != "Laptop" {
					return fmt.Errorf("selected structural Name lost")
				}
			}
			return nil
		})
	}
	suite.AddTest("qualified_alias_filter", "Qualified annotation and parameter alias coexist in the same query", func(ctx *TestContext) error {
		obj, err := project(ctx, "Name,@"+term, "minimal", "", true, true)
		if err != nil {
			return err
		}
		if obj["Name"] != "Laptop" {
			return fmt.Errorf("parameter filter did not select Laptop")
		}
		return verify(obj, "@"+term, "Product catalog fixture")
	})
	suite.AddTest("two_annotations", "Select qualified and unqualified annotation instances independently", func(ctx *TestContext) error {
		obj, err := project(ctx, "Name,@"+term+",@"+term+"#Short", "minimal", `odata.include-annotations="-*"`, false, false)
		if err != nil {
			return err
		}
		if err = verify(obj, "@"+term, "Product catalog fixture"); err != nil {
			return err
		}
		return verify(obj, "@"+term+"#Short", "Product fixture")
	})
	if version == "4.02" {
		const long = "The customer-facing product name used in catalog listings and search results."
		for _, tc := range []struct{ id, selection, level, prefer string }{
			{"property_minimal", "Name,Name/@" + longTerm, "minimal", ""},
			{"property_none", "Name,Name/@" + longTerm, "none", ""},
			{"property_excluded", "Name,Name/@" + longTerm, "full", `odata.include-annotations="-*"`},
			{"property_only", "Name/@" + longTerm, "minimal", ""},
			{"property_alias", "Name,Name/@Core.LongDescription", "minimal", ""},
		} {
			suite.AddTest(tc.id, "Select actual declared property annotation via 4.02 path", func(ctx *TestContext) error {
				for _, collection := range []bool{false, true} {
					obj, err := project(ctx, tc.selection, tc.level, tc.prefer, collection, false)
					if err != nil {
						return err
					}
					if err = verify(obj, "Name@"+longTerm, long); err != nil {
						return err
					}
					if tc.id != "property_only" && obj["Name"] != "Laptop" {
						return fmt.Errorf("selected property value lost")
					}
				}
				return nil
			})
		}
	}
	return suite
}
