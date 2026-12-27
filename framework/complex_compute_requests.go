package framework

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/big"
	"net/url"
	"strings"
)

// ComplexComputeRequestTests verifies property-local compute projections in
// 4.01 and later. It deliberately does not require the service to omit all
// other accurately represented selected properties.
func ComplexComputeRequestTests(version, spec string) *TestSuite {
	suite := NewTestSuite("Complex property computation ("+version+")", "Compute selected dynamic members on a single complex property.", spec)
	read := func(ctx *TestContext, path string, params url.Values, accept string) (map[string]interface{}, error) {
		resp, err := ctx.GET(path+"?"+params.Encode(), Header{Key: "OData-Version", Value: version}, Header{Key: "OData-MaxVersion", Value: version}, Header{Key: "Accept", Value: accept})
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
		if err = d.Decode(&obj); err != nil {
			return nil, err
		}
		return obj, nil
	}
	readFixture := func(ctx *TestContext, name string) (map[string]interface{}, error) {
		obj, err := read(ctx, "/Products", url.Values{"$filter": {"Name eq '" + name + "'"}}, "application/json")
		if err != nil {
			return nil, err
		}
		rows, ok := obj["value"].([]interface{})
		if !ok || len(rows) != 1 {
			return nil, fmt.Errorf("expected exactly one %s fixture", name)
		}
		row, ok := rows[0].(map[string]interface{})
		if !ok || row["ID"] == nil || row["Name"] != name {
			return nil, fmt.Errorf("incorrect %s fixture", name)
		}
		return row, nil
	}
	project := func(ctx *TestContext, name, selectExpr, accept string, single bool) (map[string]interface{}, error) {
		p, err := readFixture(ctx, name)
		if err != nil {
			return nil, err
		}
		params := url.Values{"$select": {selectExpr}}
		path := fmt.Sprintf("/Products(%v)", p["ID"])
		if !single {
			path = "/Products"
			params.Set("$filter", "Name eq '"+name+"'")
		}
		obj, err := read(ctx, path, params, accept)
		if err != nil {
			return nil, err
		}
		if !single {
			rows, ok := obj["value"].([]interface{})
			if !ok || len(rows) != 1 {
				return nil, fmt.Errorf("expected one projected fixture")
			}
			row, ok := rows[0].(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("invalid projected fixture shape")
			}
			obj = row
		}
		return obj, nil
	}
	verify := func(obj map[string]interface{}, expected map[string]interface{}) error {
		d, ok := obj["Dimensions"].(map[string]interface{})
		if !ok {
			return fmt.Errorf("missing computed complex value")
		}
		for k, want := range expected {
			got, present := d[k]
			if n, numeric := want.(json.Number); numeric {
				actual, ok := got.(json.Number)
				a, aok := new(big.Rat).SetString(string(actual))
				b, bok := new(big.Rat).SetString(string(n))
				if present && ok && aok && bok && a.Cmp(b) == 0 {
					continue
				}
			} else if present && got == want {
				continue
			}
			return fmt.Errorf("computed member %s = %v, want %v", k, got, want)
		}
		return nil
	}
	for _, tc := range []struct {
		id, expression string
		expected       map[string]interface{}
	}{
		{"explicit_alias", "Dimensions($compute=Length mul Width as Area;$select=Area,Unit)", map[string]interface{}{"Area": json.Number("887.5"), "Unit": "cm"}},
		{"option_order", "Dimensions($select=Area;$compute=Length mul Width as Area)", map[string]interface{}{"Area": json.Number("887.5")}},
		{"case_insensitive", "Dimensions(CoMpUtE=Length mul Width AS Area;SeLeCt=Area)", map[string]interface{}{"Area": json.Number("887.5")}},
		{"wildcard", "Dimensions($compute=Length mul Width as Area;$select=*)", map[string]interface{}{"Area": json.Number("887.5"), "Length": json.Number("35.5"), "Unit": "cm"}},
		{"multiple", "Dimensions($compute=Length mul Width as Area,Length add Width as Sum;$select=Area,Sum)", map[string]interface{}{"Area": json.Number("887.5"), "Sum": json.Number("60.5")}},
		{"subtraction", "Dimensions($compute=Length sub Width as Difference;$select=Difference)", map[string]interface{}{"Difference": json.Number("10.5")}},
		{"grouping", "Dimensions($compute=(Length add Width) mul 2 as Perimeter;$select=Perimeter)", map[string]interface{}{"Perimeter": json.Number("121")}},
		{"string_member", "Dimensions($compute=Unit as Measurement;$select=Measurement)", map[string]interface{}{"Measurement": "cm"}},
		{"union_member", "Dimensions($compute=Length mul Width as Area;$select=Area),Dimensions/Width", map[string]interface{}{"Area": json.Number("887.5"), "Width": json.Number("25")}},
		{"union_alias", "Dimensions($compute=Length mul Width as Area;$select=Unit),Dimensions/Area", map[string]interface{}{"Area": json.Number("887.5"), "Unit": "cm"}},
		{"union_whole", "Dimensions($compute=Length mul Width as Area;$select=Area),Dimensions", map[string]interface{}{"Area": json.Number("887.5"), "Width": json.Number("25"), "Unit": "cm"}},
		{"union_wildcard", "*,Dimensions($compute=Length mul Width as Area;$select=Area)", map[string]interface{}{"Area": json.Number("887.5"), "Width": json.Number("25"), "Unit": "cm"}},
		{"int64_exact", "Dimensions($compute=SampleCount add 1 as Increased;$select=Increased)", map[string]interface{}{"Increased": json.Number("9007199254740994")}},
	} {
		suite.AddTest(tc.id, "Verify explicitly requested computed member values: "+tc.id, func(ctx *TestContext) error {
			for _, single := range []bool{false, true} {
				obj, err := project(ctx, "Laptop", tc.expression, "application/json;odata.metadata=minimal", single)
				if err != nil {
					return err
				}
				if err = verify(obj, tc.expected); err != nil {
					return err
				}
				if tc.id == "int64_exact" {
					d := obj["Dimensions"].(map[string]interface{})
					typ := d["Increased@odata.type"]
					if typ == nil {
						typ = d["Increased@type"]
					}
					switch typ {
					case "#Int64", "#Edm.Int64", "Int64", "Edm.Int64":
					default:
						return fmt.Errorf("missing or incorrect dynamic Int64 type")
					}
				}
			}
			return nil
		})
	}
	suite.AddTest("default_selection", "Compute without nested select returns the complex value; any returned computed alias is accurate", func(ctx *TestContext) error {
		for _, single := range []bool{false, true} {
			obj, err := project(ctx, "Laptop", "Dimensions($compute=Length mul Width as Area)", "application/json", single)
			if err != nil {
				return err
			}
			if err = verify(obj, map[string]interface{}{"Length": json.Number("35.5"), "Width": json.Number("25"), "Unit": "cm"}); err != nil {
				return err
			}
			d := obj["Dimensions"].(map[string]interface{})
			if _, present := d["Area"]; present {
				if err = verify(obj, map[string]interface{}{"Area": json.Number("887.5")}); err != nil {
					return err
				}
			}
		}
		return nil
	})
	suite.AddTest("ieee754", "IEEE754-compatible computed Int64 is an exact JSON string", func(ctx *TestContext) error {
		for _, single := range []bool{false, true} {
			obj, err := project(ctx, "Laptop", "Dimensions($compute=SampleCount add 1 as Increased;$select=Increased,SampleCount)", "application/json;odata.metadata=minimal;IEEE754Compatible=true", single)
			if err != nil {
				return err
			}
			if err = verify(obj, map[string]interface{}{"Increased": "9007199254740994", "SampleCount": "9007199254740993"}); err != nil {
				return err
			}
			d := obj["Dimensions"].(map[string]interface{})
			typ := d["Increased@odata.type"]
			if typ == nil {
				typ = d["Increased@type"]
			}
			switch typ {
			case "#Int64", "#Edm.Int64", "Int64", "Edm.Int64":
			default:
				return fmt.Errorf("missing or incorrect dynamic Int64 type")
			}
		}
		return nil
	})
	suite.AddTest("null_operand", "A nullable numeric operand propagates null rather than zero", func(ctx *TestContext) error {
		for _, single := range []bool{false, true} {
			obj, err := project(ctx, "Coffee Mug", "Dimensions($compute=SampleCount add 1 as Increased;$select=Increased)", "application/json", single)
			if err != nil {
				return err
			}
			if err = verify(obj, map[string]interface{}{"Increased": nil}); err != nil {
				return err
			}
		}
		return nil
	})
	suite.AddTest("null_complex", "A null single complex value remains null", func(ctx *TestContext) error {
		for _, single := range []bool{false, true} {
			obj, err := project(ctx, "Office Chair", "ShippingAddress($compute=City as Locality;$select=Locality)", "application/json", single)
			if err != nil {
				return err
			}
			if v, ok := obj["ShippingAddress"]; !ok || v != nil {
				return fmt.Errorf("null complex projection must remain null")
			}
		}
		return nil
	})
	suite.AddTest("related_collection", "Related entity collection computes the same value against its target type", func(ctx *TestContext) error {
		p, err := readFixture(ctx, "Laptop")
		if err != nil {
			return err
		}
		obj, err := read(ctx, fmt.Sprintf("/Categories(%v)/Products", p["CategoryID"]), url.Values{"$filter": {"Name eq 'Laptop'"}, "$select": {"Dimensions($compute=Length mul Width as Area;$select=Area)"}}, "application/json")
		if err != nil {
			return err
		}
		rows, ok := obj["value"].([]interface{})
		if !ok || len(rows) != 1 {
			return fmt.Errorf("wrong related fixture count")
		}
		row, ok := rows[0].(map[string]interface{})
		if !ok {
			return fmt.Errorf("wrong related representation")
		}
		return verify(row, map[string]interface{}{"Area": json.Number("887.5")})
	})
	suite.AddTest("related_keyed", "Keyed related member computes against the actual target", func(ctx *TestContext) error {
		p, err := readFixture(ctx, "Laptop")
		if err != nil {
			return err
		}
		obj, err := read(ctx, fmt.Sprintf("/Categories(%v)/Products(%v)", p["CategoryID"], p["ID"]), url.Values{"$select": {"Dimensions($compute=Length mul Width as Area;$select=Area)"}}, "application/json")
		if err != nil {
			return err
		}
		return verify(obj, map[string]interface{}{"Area": json.Number("887.5")})
	})
	suite.AddTest("metadata_none", "Computed alias is still selected with metadata=none", func(ctx *TestContext) error {
		for _, single := range []bool{false, true} {
			obj, err := project(ctx, "Laptop", "Dimensions($compute=Length mul Width as Area;$select=Area)", "application/json;odata.metadata=none", single)
			if err != nil {
				return err
			}
			if err = verify(obj, map[string]interface{}{"Area": json.Number("887.5")}); err != nil {
				return err
			}
		}
		return nil
	})
	suite.AddTest("context", "Projected context identifies requested nested members", func(ctx *TestContext) error {
		p, err := readFixture(ctx, "Laptop")
		if err != nil {
			return err
		}
		for _, single := range []bool{false, true} {
			path := "/Products"
			params := url.Values{"$select": {"Dimensions($compute=Length mul Width as Area;$select=Area,Unit)"}}
			if single {
				path = fmt.Sprintf("/Products(%v)", p["ID"])
			} else {
				params.Set("$filter", "Name eq 'Laptop'")
			}
			obj, err := read(ctx, path, params, "application/json;odata.metadata=minimal")
			if err != nil {
				return err
			}
			control := obj["@odata.context"]
			if control == nil {
				control = obj["@context"]
			}
			s, ok := control.(string)
			if !ok || !strings.Contains(s, "Dimensions/Area") || !strings.Contains(s, "Dimensions/Unit") || strings.HasSuffix(s, "/$entity") != single {
				return fmt.Errorf("context does not identify selected member paths: %v", control)
			}
		}
		return nil
	})
	for _, tc := range []struct{ id, expression string }{
		{"alias_collision", "Dimensions($compute=Length mul Width as Unit;$select=Unit)"},
		{"alias_duplicate", "Dimensions($compute=Length mul Width as Area,Length add Width as Area;$select=Area)"},
		{"parent_operand", "Dimensions($compute=Price mul Length as Area;$select=Area)"},
		{"invalid_operand", "Dimensions($compute=Unit mul Width as Area;$select=Area)"},
		{"unknown_member", "Dimensions($compute=Missing mul Width as Area;$select=Area)"},
		{"duplicate_compute", "Dimensions($compute=Length mul Width as Area;Compute=Width as W)"},
		{"duplicate_select", "Dimensions($compute=Length mul Width as Area;$select=Area;select=Unit)"},
		{"duplicate_path", "Dimensions($compute=Length mul Width as Area),Dimensions($select=Unit)"},
		{"empty_compute", "Dimensions($compute=;$select=Unit)"},
		{"unknown_alias", "Dimensions($compute=Length mul Width as Area;$select=Missing)"},
	} {
		suite.AddTest(tc.id, "Reject invalid complex computation: "+tc.id, func(ctx *TestContext) error {
			resp, err := ctx.GET("/Products?"+(url.Values{"$select": {tc.expression}}).Encode(), Header{Key: "OData-Version", Value: version}, Header{Key: "OData-MaxVersion", Value: version})
			if err != nil {
				return err
			}
			return ctx.AssertStatusCode(resp, 400)
		})
	}
	return suite
}
