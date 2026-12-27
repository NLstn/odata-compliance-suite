package framework

func LambdaNullComparisonTests(version, spec string) *TestSuite {
	suite := NewTestSuite("Lambda null comparisons ("+version+")", "Verify quantifiers on actual nullable related properties, negations and empty collections.", spec)
	headers := []Header{{Key: "OData-MaxVersion", Value: version}, {Key: "Accept", Value: "application/json;odata.metadata=minimal"}}
	all := []string{"Electronics", "Furniture", "Kitchen"}
	none := []string{}
	cases := []struct {
		name, expr string
		want       []string
	}{
		{"any_ne_literal", "Products/any(p:p/Description ne 'No fixture')", all},
		{"any_eq_null", "Products/any(p:p/Description eq null)", all},
		{"any_ge_null", "Products/any(p:p/Description ge null)", all},
		{"any_le_null", "Products/any(p:p/Description le null)", all},
		{"any_gt_null", "Products/any(p:p/Description gt null)", none},
		{"any_not_eq", "Products/any(p:not (p/Description eq 'No fixture'))", all},
		{"any_not_gt", "Products/any(p:not (p/Description gt 'No fixture'))", all},
		{"any_not_eq_null", "Products/any(p:not (p/Description eq null))", none},
		{"any_unknown_function", "Products/any(p:contains(p/Description,'x'))", none},
		{"any_not_unknown_function", "Products/any(p:not contains(p/Description,'x'))", none},
		{"all_ne_literal", "Products/all(p:p/Description ne 'No fixture')", all},
		{"all_eq_null", "Products/all(p:p/Description eq null)", all},
		{"all_ge_null", "Products/all(p:p/Description ge null)", all},
		{"all_not_eq_null", "Products/all(p:not (p/Description eq null))", none},
		{"all_unknown_function", "Products/all(p:contains(p/Description,'x'))", none},
		{"all_not_unknown_function", "Products/all(p:not contains(p/Description,'x'))", none},
		{"negated_logical", "Products/any(p:not (p/Description eq null and p/Name ne 'No fixture'))", none},
	}
	if version != "4.0" {
		cases = append(cases, struct {
			name, expr string
			want       []string
		}{"any_in_null", "Products/any(p:p/Description in (null,'unknown'))", all},
			struct {
				name, expr string
				want       []string
			}{"all_in_null", "Products/all(p:p/Description in (null,'unknown'))", all})
	}
	if version == "4.02" {
		cases = append(cases, struct {
			name, expr string
			want       []string
		}{"any_in_empty", "Products/any(p:p/Name in ())", none},
			struct {
				name, expr string
				want       []string
			}{"all_in_empty", "Products/all(p:p/Name in ())", none},
			struct {
				name, expr string
				want       []string
			}{"any_not_in_empty", "Products/any(p:not (p/Name in ()))", all})
	}
	for _, tc := range cases {
		suite.AddTest(tc.name, "Lambda predicate truth value: "+tc.name, func(ctx *TestContext) error {
			return assertNullComparisonNames(ctx, "/Categories", tc.expr, headers, version, tc.want)
		})
	}
	emptyDescriptions := []string{"Gaming Mouse Ultra", "Office Chair", "Premium Laptop Pro"}
	suite.AddTest("all_empty_collection", "All is true for an empty collection", func(ctx *TestContext) error {
		return assertNullComparisonNames(ctx, "/Products", "Descriptions/all(d:d/LanguageKey eq 'ZZ')", headers, version, emptyDescriptions)
	})
	if version == "4.02" {
		suite.AddTest("all_empty_collection_empty_in", "An empty collection satisfies all even when the predicate is false", func(ctx *TestContext) error {
			return assertNullComparisonNames(ctx, "/Products", "Descriptions/all(d:d/LanguageKey in ())", headers, version, emptyDescriptions)
		})
		suite.AddTest("root_in_empty", "Empty literal list has no member", func(ctx *TestContext) error {
			return assertNullComparisonNames(ctx, "/Products", "Name in ()", headers, version, none)
		})
		suite.AddTest("root_not_in_empty", "Negated empty literal membership selects every entity", func(ctx *TestContext) error {
			return assertNullComparisonNames(ctx, "/Products", "not (Name in ())", headers, version, []string{"Coffee Mug", "Gaming Mouse Ultra", "Laptop", "Office Chair", "Premium Laptop Pro", "Smartphone", "Wireless Mouse"})
		})
	}
	return suite
}
