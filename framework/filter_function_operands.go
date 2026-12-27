package framework

func FilterFunctionOperandTests(version, spec string) *TestSuite {
	suite := NewTestSuite("Function operand comparisons ("+version+")", "Verify actual function results, literal arguments, null operands and negation.", spec)
	headers := []Header{{Key: "OData-MaxVersion", Value: version}, {Key: "Accept", Value: "application/json;odata.metadata=minimal"}}
	all := []string{"Coffee Mug", "Gaming Mouse Ultra", "Laptop", "Office Chair", "Premium Laptop Pro", "Smartphone", "Wireless Mouse"}
	laptop := []string{"Laptop", "Premium Laptop Pro"}
	others := []string{"Coffee Mug", "Gaming Mouse Ultra", "Office Chair", "Smartphone", "Wireless Mouse"}
	none := []string{}
	for _, tc := range []struct {
		name, expr string
		want       []string
	}{
		{"contains_eq_true", "contains(Name,'Laptop') eq true", laptop},
		{"contains_eq_false", "contains(Name,'Laptop') eq false", others},
		{"contains_ne_false", "contains(Name,'Laptop') ne false", laptop},
		{"contains_ne_true", "contains(Name,'Laptop') ne true", others},
		{"contains_eq_null", "contains(Name,'Laptop') eq null", none},
		{"contains_ne_null", "contains(Name,'Laptop') ne null", all},
		{"contains_negated_comparison", "not (contains(Name,'Laptop') eq true)", others},
		{"startswith_eq_true", "startswith(Name,'Premium') eq true", []string{"Premium Laptop Pro"}},
		{"endswith_eq_true", "endswith(Name,'Laptop') eq true", []string{"Laptop"}},
		{"contains_null_eq_false", "contains(Description,'x') eq false", none},
		{"contains_null_eq_null", "contains(Description,'x') eq null", all},
		{"contains_null_ne_false", "contains(Description,'x') ne false", all},
		{"contains_null_not", "not contains(Description,'x')", none},
		{"contains_null_argument_eq_null", "contains(Name,null) eq null", all},
		{"contains_null_argument_not", "not contains(Name,null)", none},
		{"length_null_eq_null", "length(Description) eq null", all},
		{"length_null_ne_literal", "length(Description) ne 1", all},
		{"length_null_not_gt", "not (length(Description) gt 1)", all},
		{"tolower_null_eq_null", "tolower(Description) eq null", all},
		{"concat_null_first", "concat(Description,'x') eq null", all},
		{"concat_uppercase_literal", "concat(Name,'X') eq 'LaptopX'", []string{"Laptop"}},
		{"concat_underscore_literal", "concat(Name,'_x') eq 'Laptop_x'", []string{"Laptop"}},
		{"concat_propertylike_literal", "concat(Name,'Price') eq 'LaptopPrice'", []string{"Laptop"}},
		{"concat_property_identifier", "concat(Name,Name) eq 'LaptopLaptop'", []string{"Laptop"}},
		{"concat_literal_first", "concat('X',Name) eq 'XLaptop'", []string{"Laptop"}},
		{"concat_null_second", "concat(Name,null) eq null", all},
		{"concat_null_literal_first", "concat(null,Name) eq null", all},
		{"concat_both_functions_equal", "concat(Name,'x') eq concat(Name,'x')", all},
		{"concat_function_ne_literal", "concat(Description,'x') ne 'No fixture'", all},
		{"function_rhs_null_equal", "Description eq tolower(Description)", all},
		{"function_rhs_ne_nonnull", "Description ne tolower(Name)", all},
		{"boolean_functions_equal", "contains(Name,'Laptop') eq contains(Name,'Laptop')", all},
		{"boolean_functions_unequal_null", "contains(Description,'x') ne contains(Name,'Laptop')", all},
	} {
		suite.AddTest(tc.name, "Function operand comparison: "+tc.name, func(ctx *TestContext) error {
			return assertNullComparisonNames(ctx, "/Products", tc.expr, headers, version, tc.want)
		})
	}
	for _, tc := range []struct {
		name, expr string
		want       []string
	}{
		{"arithmetic_null_eq_null", "ParentID add 1 eq null", []string{"Node 1", "Node 5"}},
		{"arithmetic_null_ne_literal", "ParentID add 1 ne 2", []string{"Node 1", "Node 4", "Node 5"}},
		{"arithmetic_null_not_gt", "not (ParentID add 1 gt 2)", []string{"Node 1", "Node 2", "Node 3", "Node 5"}},
	} {
		suite.AddTest(tc.name, "Arithmetic comparison: "+tc.name, func(ctx *TestContext) error {
			return assertNullComparisonNames(ctx, "/HierarchyNodes", tc.expr, headers, version, tc.want)
		})
	}
	return suite
}
