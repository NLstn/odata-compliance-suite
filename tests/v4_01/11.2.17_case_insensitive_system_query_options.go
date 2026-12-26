package v4_01

import (
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"

	"github.com/nlstn/odata-compliance-suite/framework"
)

// CaseInsensitiveSystemQueryOptions creates the 11.2.17 case-insensitive system query options test suite.
func CaseInsensitiveSystemQueryOptions() *framework.TestSuite {
	suite := framework.NewTestSuite(
		"11.2.17 Case-Insensitive System Query Options",
		"Validates OData 4.01 requirement that system query option names are case-insensitive and may be specified without the $ prefix.",
		"https://docs.oasis-open.org/odata/odata/v4.01/os/part2-url-conventions/odata-v4.01-os-part2-url-conventions.html#sec_SystemQueryOptions",
	)

	suite.AddTest(
		"test_filter_case_and_dollar_prefix",
		"$filter accepts mixed case and no-$ forms equivalently",
		func(ctx *framework.TestContext) error {
			canonical := "/Products?$filter=Price%20gt%2010"
			return assertEquivalentResponses(ctx, canonical, []string{
				"/Products?$FILTER=Price%20gt%2010",
				"/Products?$Filter=Price%20gt%2010",
				"/Products?filter=Price%20gt%2010",
			})
		},
	)

	suite.AddTest(
		"test_select_case_and_dollar_prefix",
		"$select accepts mixed case and no-$ forms equivalently",
		func(ctx *framework.TestContext) error {
			canonical := "/Products?$select=ID,Name"
			return assertEquivalentResponses(ctx, canonical, []string{
				"/Products?$SELECT=ID,Name",
				"/Products?$Select=ID,Name",
				"/Products?select=ID,Name",
			})
		},
	)

	suite.AddTest(
		"test_orderby_case_and_dollar_prefix",
		"$orderby accepts mixed case and no-$ forms equivalently",
		func(ctx *framework.TestContext) error {
			canonical := "/Products?$orderby=Price%20desc"
			return assertEquivalentResponses(ctx, canonical, []string{
				"/Products?$ORDERBY=Price%20desc",
				"/Products?$OrderBy=Price%20desc",
				"/Products?orderby=Price%20desc",
			})
		},
	)

	suite.AddTest(
		"test_top_case_and_dollar_prefix",
		"$top accepts mixed case and no-$ forms equivalently",
		func(ctx *framework.TestContext) error {
			canonical := "/Products?$top=3"
			return assertEquivalentResponses(ctx, canonical, []string{
				"/Products?$TOP=3",
				"/Products?$Top=3",
				"/Products?top=3",
			})
		},
	)

	suite.AddTest(
		"test_skip_case_and_dollar_prefix",
		"$skip accepts mixed case and no-$ forms equivalently",
		func(ctx *framework.TestContext) error {
			canonical := "/Products?$skip=1"
			return assertEquivalentResponses(ctx, canonical, []string{
				"/Products?$SKIP=1",
				"/Products?$Skip=1",
				"/Products?skip=1",
			})
		},
	)

	suite.AddTest(
		"test_count_case_and_dollar_prefix",
		"$count accepts mixed case and no-$ forms equivalently",
		func(ctx *framework.TestContext) error {
			canonical := "/Products?$count=true&$top=3"
			return assertEquivalentResponses(ctx, canonical, []string{
				"/Products?$COUNT=true&$top=3",
				"/Products?$Count=true&$top=3",
				"/Products?count=true&$top=3",
			})
		},
	)

	suite.AddTest(
		"test_expand_case_and_dollar_prefix",
		"$expand accepts mixed case and no-$ forms equivalently",
		func(ctx *framework.TestContext) error {
			canonical := "/Products?$expand=Category&$top=2"
			return assertEquivalentResponses(ctx, canonical, []string{
				"/Products?$EXPAND=Category&$top=2",
				"/Products?$Expand=Category&$top=2",
				"/Products?expand=Category&$top=2",
			})
		},
	)

	suite.AddTest(
		"test_search_case_and_dollar_prefix",
		"$search accepts mixed case and no-$ forms equivalently",
		func(ctx *framework.TestContext) error {
			canonical := "/Products?$search=Laptop"
			return assertEquivalentResponses(ctx, canonical, []string{
				"/Products?$SEARCH=Laptop",
				"/Products?$Search=Laptop",
				"/Products?search=Laptop",
			})
		},
	)

	suite.AddTest(
		"test_compute_case_and_dollar_prefix",
		"$compute accepts mixed case and no-$ forms equivalently",
		func(ctx *framework.TestContext) error {
			canonical := "/Products?$compute=Price%20mul%202%20as%20DoublePrice&$select=ID,DoublePrice&$top=2"
			return assertEquivalentResponses(ctx, canonical, []string{
				"/Products?$COMPUTE=Price%20mul%202%20as%20DoublePrice&$select=ID,DoublePrice&$top=2",
				"/Products?$Compute=Price%20mul%202%20as%20DoublePrice&$select=ID,DoublePrice&$top=2",
				"/Products?compute=Price%20mul%202%20as%20DoublePrice&$select=ID,DoublePrice&$top=2",
			})
		},
	)

	suite.AddTest(
		"test_apply_case_and_dollar_prefix",
		"$apply accepts mixed case and no-$ forms equivalently",
		func(ctx *framework.TestContext) error {
			canonical := "/Products?$apply=filter(Price%20gt%2010)"
			return assertEquivalentResponses(ctx, canonical, []string{
				"/Products?$APPLY=filter(Price%20gt%2010)",
				"/Products?$Apply=filter(Price%20gt%2010)",
				"/Products?apply=filter(Price%20gt%2010)",
			})
		},
	)

	suite.AddTest(
		"test_apply_transformation_keywords_case_insensitive",
		"4.01 parses mixed-case $apply transformation names",
		func(ctx *framework.TestContext) error {
			canonical := "/Products?$apply=filter(Price%20gt%2010)/orderby(Price%20desc)/top(1)"
			return assertEquivalentResponses(ctx, canonical, []string{
				"/Products?$apply=FILTER(Price%20gt%2010)/ORDERBY(Price%20desc)/TOP(1)",
				"/Products?$apply=FiLtEr(Price%20gt%2010)/OrDeRbY(Price%20desc)/ToP(1)",
			})
		},
	)

	suite.AddTest(
		"test_apply_hierarchy_empty_invocation_rejected_in_4_01",
		"4.01 still requires valid hierarchy transformation arguments and rejects empty invocations",
		func(ctx *framework.TestContext) error {
			headers := []framework.Header{{Key: "OData-MaxVersion", Value: "4.01"}}
			cases := []string{
				"/Products?$apply=ancestors()",
				"/Products?$apply=descendants()",
				"/Products?$apply=traverse()",
				"/Products?$apply=ANCESTORS()",
				"/Products?$apply=DeScEnDaNtS()",
				"/Products?$apply=TrAvErSe()",
			}

			for _, path := range cases {
				resp, err := ctx.GET(path, headers...)
				if err != nil {
					return err
				}
				if err := ctx.AssertODataError(resp, http.StatusBadRequest, ""); err != nil {
					return framework.NewError(fmt.Sprintf("expected %s to be rejected in 4.01 with strict error payload: %v", path, err))
				}
			}

			return nil
		},
	)

	suite.AddTest(
		"test_apply_unknown_service_defined_function_rejected_in_4_01",
		"4.01 rejects unknown service-defined set transformations in $apply",
		func(ctx *framework.TestContext) error {
			headers := []framework.Header{{Key: "OData-MaxVersion", Value: "4.01"}}
			cases := []string{
				"/Products?$apply=Default.CustomSetTransform()",
				"/Products?$apply=default.customsettransform()",
			}

			for _, path := range cases {
				resp, err := ctx.GET(path, headers...)
				if err != nil {
					return err
				}
				if err := ctx.AssertODataError(resp, http.StatusBadRequest, ""); err != nil {
					return framework.NewError(fmt.Sprintf("expected %s to be rejected in 4.01 with strict error payload: %v", path, err))
				}
			}

			return nil
		},
	)

	suite.AddTest(
		"test_filter_operator_names_case_insensitive",
		"4.01 logical/arithmetic operator names are case-insensitive",
		func(ctx *framework.TestContext) error {
			canonical := "/Products?$filter=Price%20gt%2010%20and%20Price%20lt%201000"
			return assertEquivalentResponses(ctx, canonical, []string{
				"/Products?$filter=Price%20GT%2010%20AnD%20Price%20Lt%201000",
				"/Products?$filter=Price%20gT%2010%20aNd%20Price%20lT%201000",
			})
		},
	)

	suite.AddTest(
		"test_filter_function_names_case_insensitive",
		"4.01 canonical function names are case-insensitive",
		func(ctx *framework.TestContext) error {
			canonical := "/Products?$filter=contains(Name,'Laptop')"
			return assertEquivalentResponses(ctx, canonical, []string{
				"/Products?$filter=CONTAINS(Name,'Laptop')",
				"/Products?$filter=ConTaIns(Name,'Laptop')",
			})
		},
	)

	suite.AddTest(
		"test_duplicate_system_query_option_rejected_across_forms",
		"same system query option must not appear multiple times across case/$ variants",
		func(ctx *framework.TestContext) error {
			resp, err := ctx.GET("/Products?$filter=Price%20gt%2010&FILTER=Price%20gt%2010")
			if err != nil {
				return err
			}

			return ctx.AssertODataError(resp, http.StatusBadRequest, "must not appear more than once")
		},
	)

	suite.AddTest(
		"test_unknown_option_rejected_with_dollar",
		"unknown query options with $ are rejected",
		func(ctx *framework.TestContext) error {
			resp, err := ctx.GET("/Products?$filtre=Price%20gt%2010")
			if err != nil {
				return err
			}

			if err := ctx.AssertODataError(resp, http.StatusBadRequest, "unknown query option"); err != nil {
				return framework.NewError(fmt.Sprintf("expected unknown option to be rejected with strict 400 payload: %v", err))
			}

			return nil
		},
	)

	suite.AddTest(
		"test_unknown_option_without_dollar",
		"An unrecognized custom option can be rejected or handled without altering the result",
		func(ctx *framework.TestContext) error {
			headers := []framework.Header{{Key: "OData-MaxVersion", Value: "4.01"}}
			baseline, err := ctx.GET("/Products?$filter=Name%20eq%20'Laptop'", headers...)
			if err != nil {
				return err
			}
			if err := ctx.AssertStatusCode(baseline, http.StatusOK); err != nil {
				return err
			}
			var expected map[string]interface{}
			if err := ctx.GetJSON(baseline, &expected); err != nil {
				return err
			}
			rows, ok := expected["value"].([]interface{})
			if !ok || len(rows) != 1 {
				return fmt.Errorf("expected one Laptop fixture")
			}
			resp, err := ctx.GET("/Products?$filter=Name%20eq%20'Laptop'&filtre=Price%20gt%2010", headers...)
			if err != nil {
				return err
			}
			// Protocol §6.1 recommends rejection of unknown custom options.
			if resp.StatusCode >= 400 && resp.StatusCode < 500 {
				return nil
			}
			if err := ctx.AssertStatusCode(resp, http.StatusOK); err != nil {
				return err
			}
			var actual map[string]interface{}
			if err := ctx.GetJSON(resp, &actual); err != nil {
				return err
			}
			if !reflect.DeepEqual(expected["value"], actual["value"]) {
				return fmt.Errorf("custom query option altered filtered results")
			}
			return nil
		},
	)

	suite.AddTest(
		"test_4_01_url_compatibility_regardless_of_maxversion",
		"mixed-case and no-$ 4.01 URL syntax remains accepted with OData-MaxVersion: 4.0",
		func(ctx *framework.TestContext) error {
			headers := []framework.Header{{Key: "OData-MaxVersion", Value: "4.0"}}
			for _, path := range []string{
				"/Products?$FILTER=Price%20gt%2010&$top=1",
				"/Products?filter=Price%20gt%2010&$top=1",
				"/Products?$filter=Price%20GT%2010&$top=1",
				"/Products?$filter=CONTAINS(Name,'Laptop')&$top=1",
				"/Products?$APPLY=filter(Price%20gt%2010)&$top=1",
				"/Products?apply=filter(Price%20gt%2010)&$top=1",
				"/Products?$apply=FILTER(Price%20gt%2010)&$top=1",
			} {
				resp, err := ctx.GET(path, headers...)
				if err != nil {
					return err
				}
				if err := ctx.AssertStatusCode(resp, http.StatusOK); err != nil {
					return framework.NewError(fmt.Sprintf("4.01 URL syntax must be accepted regardless of OData-MaxVersion for %s: %v", path, err))
				}
			}

			return nil
		},
	)

	return suite
}

func assertEquivalentResponses(ctx *framework.TestContext, canonical string, variants []string) error {
	canonicalResp, err := ctx.GET(canonical)
	if err != nil {
		return err
	}
	if err := ctx.AssertStatusCode(canonicalResp, http.StatusOK); err != nil {
		return framework.NewError(fmt.Sprintf("canonical request failed: %v", err))
	}

	var canonicalPayload interface{}
	if err := json.Unmarshal(canonicalResp.Body, &canonicalPayload); err != nil {
		return framework.NewError(fmt.Sprintf("canonical response is not valid JSON: %v", err))
	}

	for _, variant := range variants {
		resp, err := ctx.GET(variant)
		if err != nil {
			return err
		}
		if err := ctx.AssertStatusCode(resp, http.StatusOK); err != nil {
			return framework.NewError(fmt.Sprintf("variant request failed (%s): %v", variant, err))
		}

		var payload interface{}
		if err := json.Unmarshal(resp.Body, &payload); err != nil {
			return framework.NewError(fmt.Sprintf("variant response is not valid JSON (%s): %v", variant, err))
		}

		if !reflect.DeepEqual(canonicalPayload, payload) {
			return framework.NewError(fmt.Sprintf("response for %s differs from canonical request %s", variant, canonical))
		}
	}

	return nil
}
