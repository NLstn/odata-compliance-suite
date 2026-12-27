package main

import (
	"github.com/nlstn/odata-compliance-suite/framework"
	v4_0 "github.com/nlstn/odata-compliance-suite/tests/v4_0"
	v4_01 "github.com/nlstn/odata-compliance-suite/tests/v4_01"
	v4_02 "github.com/nlstn/odata-compliance-suite/tests/v4_02"
	"github.com/nlstn/odata-compliance-suite/tests/vocabularies/aggregation"
	"github.com/nlstn/odata-compliance-suite/tests/vocabularies/capabilities"
	"github.com/nlstn/odata-compliance-suite/tests/vocabularies/core"
	"github.com/nlstn/odata-compliance-suite/tests/vocabularies/validation"
)

func registeredTestSuites(selectedVersion string) []TestSuiteInfo {
	// Gather test suites
	testSuites := []TestSuiteInfo{}

	// Register v4.0 tests
	if selectedVersion == "all" || selectedVersion == "4.0" {
		testSuites = append(testSuites, TestSuiteInfo{Name: "csdl_wire_contract_4_0", Version: "4.0", Suite: func() *framework.TestSuite {
			return framework.CSDLWireContractTests("4.0", "https://docs.oasis-open.org/odata/odata/v4.0/errata03/os/complete/part3-csdl/odata-v4.0-errata03-os-part3-csdl-complete.html#_Element_edm:ReferentialConstraint")
		}, ConformanceLevel: framework.LevelAdvanced, Feature: "Metadata"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.7_multipart_contract_4_0", Version: "4.0", Suite: func() *framework.TestSuite {
			return framework.MultipartBatchContractTests("4.0", "https://docs.oasis-open.org/odata/odata/v4.0/errata03/os/complete/part1-protocol/odata-v4.0-errata03-os-part1-protocol-complete.html#_Toc453752313")
		}, ConformanceLevel: framework.LevelAdvanced, Feature: "Batch"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.5_operation_invocation_4_0", Version: "4.0", Suite: func() *framework.TestSuite {
			return framework.OperationInvocationContractTests("4.0", "https://docs.oasis-open.org/odata/odata/v4.0/errata03/os/complete/part1-protocol/odata-v4.0-errata03-os-part1-protocol-complete.html#_Toc453752307")
		}, ConformanceLevel: framework.LevelAdvanced, Feature: "Operations"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.7_batch_action_contract_4_0", Version: "4.0", Suite: func() *framework.TestSuite {
			return framework.BatchActionContractTests("4.0", "https://docs.oasis-open.org/odata/odata/v4.0/errata03/os/complete/part1-protocol/odata-v4.0-errata03-os-part1-protocol-complete.html#_Toc453752313")
		}, ConformanceLevel: framework.LevelAdvanced, Feature: "Batch"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.6_async_contract_4_0", Version: "4.0", Suite: func() *framework.TestSuite {
			return framework.AsyncContractTests("4.0", "https://docs.oasis-open.org/odata/odata/v4.0/errata03/os/complete/part1-protocol/odata-v4.0-errata03-os-part1-protocol-complete.html#_Asynchronous_Requests")
		}, ConformanceLevel: framework.LevelAdvanced, Feature: "Async"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.4_mutation_preconditions_4_0", Version: "4.0", Suite: func() *framework.TestSuite {
			return framework.MutationPreconditionTests("4.0", "https://docs.oasis-open.org/odata/odata/v4.0/errata03/os/complete/part1-protocol/odata-v4.0-errata03-os-part1-protocol-complete.html#_Toc445374645")
		}, ConformanceLevel: framework.LevelAdvanced, Feature: "Concurrency"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.2.5.1_filter_operand_identity_4_0", Version: "4.0", Suite: func() *framework.TestSuite {
			return framework.FilterOperandTests("4.0", "https://docs.oasis-open.org/odata/odata/v4.0/errata03/os/complete/part1-protocol/odata-v4.0-errata03-os-part1-protocol-complete.html#_Toc445374625")
		}, ConformanceLevel: framework.LevelIntermediate, Feature: "Filtering"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.2.5.1_filter_null_comparison_4_0", Version: "4.0", Suite: func() *framework.TestSuite {
			return framework.FilterNullComparisonTests("4.0", "https://docs.oasis-open.org/odata/odata/v4.0/errata03/os/complete/part1-protocol/odata-v4.0-errata03-os-part1-protocol-complete.html#_Toc445374625")
		}, ConformanceLevel: framework.LevelIntermediate, Feature: "Filtering"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.2.5.1_filter_function_operands_4_0", Version: "4.0", Suite: func() *framework.TestSuite {
			return framework.FilterFunctionOperandTests("4.0", "https://docs.oasis-open.org/odata/odata/v4.0/errata03/os/complete/part1-protocol/odata-v4.0-errata03-os-part1-protocol-complete.html#_Toc445374625")
		}, ConformanceLevel: framework.LevelIntermediate, Feature: "Filtering"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.2.5.1_filter_lambda_null_comparison_4_0", Version: "4.0", Suite: func() *framework.TestSuite {
			return framework.LambdaNullComparisonTests("4.0", "https://docs.oasis-open.org/odata/odata/v4.0/errata03/os/complete/part1-protocol/odata-v4.0-errata03-os-part1-protocol-complete.html#_Toc445374625")
		}, ConformanceLevel: framework.LevelIntermediate, Feature: "Filtering"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.2.5.1_collection_read_contract_4_0", Version: "4.0", Suite: func() *framework.TestSuite {
			return framework.CollectionReadContractTests("4.0", "https://docs.oasis-open.org/odata/odata/v4.0/errata03/os/complete/part1-protocol/odata-v4.0-errata03-os-part1-protocol-complete.html#_Toc453752288")
		}, ConformanceLevel: framework.LevelIntermediate, Feature: "Requesting Data"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.2.5.1_delta_contract_4_0", Version: "4.0", Suite: func() *framework.TestSuite {
			return framework.DeltaContractTests("4.0", "https://docs.oasis-open.org/odata/odata/v4.0/errata03/os/complete/part1-protocol/odata-v4.0-errata03-os-part1-protocol-complete.html#_Toc453752296")
		}, ConformanceLevel: framework.LevelAdvanced, Feature: "Change Tracking"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.2_stream_property_requests_4_0", Version: "4.0", Suite: func() *framework.TestSuite {
			return framework.StreamPropertyRequestTests("4.0", "https://docs.oasis-open.org/odata/odata/v4.0/errata03/os/complete/part2-url-conventions/odata-v4.0-errata03-os-part2-url-conventions-complete.html#_Toc453752350")
		}, ConformanceLevel: framework.LevelAdvanced, Feature: "Named Stream Properties"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.2_nullable_complex_4_0", Version: "4.0", Suite: func() *framework.TestSuite {
			return framework.NullableComplexRequestTests("4.0", "https://docs.oasis-open.org/odata/odata/v4.0/errata03/os/complete/part1-protocol/odata-v4.0-errata03-os-part1-protocol-complete.html#_Toc445374620")
		}, ConformanceLevel: framework.LevelIntermediate, Feature: "Selection"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.2_select_collection_4_0", Version: "4.0", Suite: func() *framework.TestSuite {
			return framework.CollectionSelectRequestTests("4.0", "https://docs.oasis-open.org/odata/odata/v4.0/errata03/os/complete/part2-url-conventions/odata-v4.0-errata03-os-part2-url-conventions-complete.html#_Toc453752360")
		}, ConformanceLevel: framework.LevelIntermediate, Feature: "Selection"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.2_select_requests_4_0", Version: "4.0", Suite: func() *framework.TestSuite {
			return framework.SelectRequestTests("4.0", "https://docs.oasis-open.org/odata/odata/v4.0/errata03/os/complete/part1-protocol/odata-v4.0-errata03-os-part1-protocol-complete.html#_Toc445374620")
		}, ConformanceLevel: framework.LevelIntermediate, Feature: "Selection"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.2_expanded_select_4_0", Version: "4.0", Suite: func() *framework.TestSuite {
			return framework.ExpandedSelectRequestTests("4.0", "https://docs.oasis-open.org/odata/odata/v4.0/errata03/os/complete/part1-protocol/odata-v4.0-errata03-os-part1-protocol-complete.html#_Toc445374620")
		}, ConformanceLevel: framework.LevelIntermediate, Feature: "Selection"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.2_operation_selection_4_0", Version: "4.0", Suite: func() *framework.TestSuite {
			return framework.OperationSelectionRequestTests("4.0", "https://docs.oasis-open.org/odata/odata/v4.0/errata03/os/complete/part1-protocol/odata-v4.0-errata03-os-part1-protocol-complete.html#_Toc445374620")
		}, ConformanceLevel: framework.LevelIntermediate, Feature: "Selection"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.2_property_requests_4_0", Version: "4.0", Suite: func() *framework.TestSuite {
			return framework.PropertyRequestTests("4.0", "https://docs.oasis-open.org/odata/odata/v4.0/errata03/os/complete/part1-protocol/odata-v4.0-errata03-os-part1-protocol-complete.html#_Toc453752286")
		}, ConformanceLevel: framework.LevelMinimal, Feature: "Individual Properties"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.2_media_requests_4_0", Version: "4.0", Suite: func() *framework.TestSuite {
			return framework.MediaRequestTests("4.0", "https://docs.oasis-open.org/odata/odata/v4.0/errata03/os/complete/part1-protocol/odata-v4.0-errata03-os-part1-protocol-complete.html#_Toc370374871")
		}, ConformanceLevel: framework.LevelAdvanced, Feature: "Media Streams"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.2_requesting_data_4_0_entity", Version: "4.0", Suite: func() *framework.TestSuite {
			return framework.RequestingDataTests("4.0", "https://docs.oasis-open.org/odata/odata/v4.0/errata03/os/complete/part1-protocol/odata-v4.0-errata03-os-part1-protocol-complete.html#_Toc453752283", "entity")
		}, ConformanceLevel: framework.LevelMinimal, Feature: "Requesting Data"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.2_requesting_data_4_0_query", Version: "4.0", Suite: func() *framework.TestSuite {
			return framework.RequestingDataTests("4.0", "https://docs.oasis-open.org/odata/odata/v4.0/errata03/os/complete/part1-protocol/odata-v4.0-errata03-os-part1-protocol-complete.html#_Toc453752283", "query")
		}, ConformanceLevel: framework.LevelAdvanced, Feature: "Requesting Data"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.1_metadata_requests_4_0", Version: "4.0", Suite: func() *framework.TestSuite {
			return framework.MetadataRequestTests("4.0", "https://docs.oasis-open.org/odata/odata/v4.0/errata03/os/complete/part1-protocol/odata-v4.0-errata03-os-part1-protocol-complete.html#_Toc453752279")
		}, ConformanceLevel: framework.LevelMinimal, Feature: "Metadata Requests"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "10_context_url_4_0", Version: "4.0", Suite: func() *framework.TestSuite {
			return framework.ContextURLTests("4.0", "https://docs.oasis-open.org/odata/odata/v4.0/errata03/os/complete/part1-protocol/odata-v4.0-errata03-os-part1-protocol-complete.html#_Toc453752257", "core")
		}, ConformanceLevel: framework.LevelMinimal, Feature: "Context URL"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "10_context_url_4_0_delta", Version: "4.0", Suite: func() *framework.TestSuite {
			return framework.ContextURLTests("4.0", "https://docs.oasis-open.org/odata/odata/v4.0/errata03/os/complete/part1-protocol/odata-v4.0-errata03-os-part1-protocol-complete.html#_Toc453752257", "delta")
		}, ConformanceLevel: framework.LevelIntermediate, Feature: "Delta"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "10_context_url_4_0_virtual", Version: "4.0", Suite: func() *framework.TestSuite {
			return framework.ContextURLTests("4.0", "https://docs.oasis-open.org/odata/odata/v4.0/errata03/os/complete/part1-protocol/odata-v4.0-errata03-os-part1-protocol-complete.html#_Toc453752257", "virtual")
		}, ConformanceLevel: framework.LevelAdvanced, Feature: "Virtual Collections"})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "1.1_introduction",
			Version: "4.0",
			Suite:   v4_0.Introduction,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "2.1_conformance",
			Version: "4.0",
			Suite:   v4_0.Conformance,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "3.1_edmx_element",
			Version: "4.0",
			Suite:   v4_0.EDMXElement,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "3.2_dataservices_element",
			Version: "4.0",
			Suite:   v4_0.DataServicesElement,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "3.3_reference_element",
			Version: "4.0",
			Suite:   v4_0.ReferenceElement,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "3.4_include_element",
			Version: "4.0",
			Suite:   v4_0.IncludeElement,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "3.5_includeannotations_element",
			Version: "4.0",
			Suite:   v4_0.IncludeAnnotationsElement,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "4.1_nominal_types",
			Version: "4.0",
			Suite:   v4_0.NominalTypes,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "4.2_structured_types",
			Version: "4.0",
			Suite:   v4_0.StructuredTypes,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "4.3_navigation_properties",
			Version: "4.0",
			Suite:   v4_0.NavigationProperties,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "4.4_primitive_types",
			Version: "4.0",
			Suite:   v4_0.PrimitiveTypes,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "4.5_builtin_abstract_types",
			Version: "4.0",
			Suite:   v4_0.BuiltInAbstractTypes,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "4.6_annotations",
			Version: "4.0",
			Suite:   v4_0.MetadataAnnotations,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "5.1.1_primitive_data_types",
			Version: "4.0",
			Suite:   v4_0.PrimitiveDataTypes,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "5.1.1.1_numeric_edge_cases",
			Version: "4.0",
			Suite:   v4_0.NumericEdgeCases,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "5.1.1.2_byte_types",
			Version: "4.0",
			Suite:   v4_0.ByteTypes,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "5.1.1.3_int16_type",
			Version: "4.0",
			Suite:   v4_0.Int16Type,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "5.1.1.4_single_type",
			Version: "4.0",
			Suite:   v4_0.SingleType,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "5.1.1.5_numeric_boundary_tests",
			Version: "4.0",
			Suite:   v4_0.NumericBoundaryTests,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "5.1.2_nullable_properties",
			Version: "4.0",
			Suite:   v4_0.NullableProperties,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "5.1.3_collection_properties",
			Version: "4.0",
			Suite:   v4_0.CollectionProperties,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "5.1.4_temporal_data_types",
			Version: "4.0",
			Suite:   v4_0.TemporalDataTypes,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "5.1.5_guid_type",
			Version: "4.0",
			Suite:   v4_0.GuidType,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "5.1.6_binary_type",
			Version: "4.0",
			Suite:   v4_0.BinaryType,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "5.1.7_date_timeofday_types",
			Version: "4.0",
			Suite:   v4_0.DateTimeOfDayTypes,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "5.1.8_duration_type",
			Version: "4.0",
			Suite:   v4_0.DurationType,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "5.2_complex_types",
			Version: "4.0",
			Suite:   v4_0.ComplexTypes,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "5.2.1_complex_filter",
			Version: "4.0",
			Suite:   v4_0.ComplexFilter,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "5.2_custom_query_options",
			Version: "4.0",
			Suite:   v4_0.CustomQueryOptions,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "5.3_enum_types",
			Version: "4.0",
			Suite:   v4_0.EnumTypes,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "5.3_enum_metadata_members",
			Version: "4.0",
			Suite:   v4_0.EnumMetadataMembers,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "5.4_type_definitions",
			Version: "4.0",
			Suite:   v4_0.TypeDefinitions,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "6.1_extensibility",
			Version: "4.0",
			Suite:   v4_0.Extensibility,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "7.1.1_unicode_strings",
			Version: "4.0",
			Suite:   v4_0.UnicodeStrings,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "8.1.1_header_content_type",
			Version: "4.0",
			Suite:   v4_0.HeaderContentType,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "8.1.2_request_headers",
			Version: "4.0",
			Suite:   v4_0.RequestHeaders,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "8.1.3_response_headers",
			Version: "4.0",
			Suite:   v4_0.ResponseHeaders,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "8.1-8.3_header_preference_surface",
			Version: "4.0",
			Suite:   v4_0.HeaderPreferenceSurface,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "8.1.5_response_status_codes",
			Version: "4.0",
			Suite:   v4_0.ResponseStatusCodes,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "8.1.6_invalid_query_parameters",
			Version: "4.0",
			Suite:   v4_0.InvalidQueryParameters,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "8.1.7_method_not_allowed",
			Version: "4.0",
			Suite:   v4_0.MethodNotAllowed,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "8.2.1_cache_control_header",
			Version: "4.0",
			Suite:   v4_0.CacheControlHeader,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "8.2.2_header_if_match",
			Version: "4.0",
			Suite:   v4_0.HeaderIfMatch,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "8.2.3_header_odata_entityid",
			Version: "4.0",
			Suite:   v4_0.HeaderODataEntityId,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "8.2.4_header_content_id",
			Version: "4.0",
			Suite:   v4_0.HeaderContentId,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "8.2.5_header_location",
			Version: "4.0",
			Suite:   v4_0.HeaderLocation,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "8.2.6_header_odata_version",
			Version: "4.0",
			Suite:   v4_0.HeaderODataVersion,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "8.2.6_header_isolation",
			Version: "4.0",
			Suite:   v4_0.HeaderIsolation,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "8.2.7_header_accept",
			Version: "4.0",
			Suite:   v4_0.HeaderAccept,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "8.2.8_header_prefer",
			Version: "4.0",
			Suite:   v4_0.HeaderPrefer,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "8.2.8.1_preference_allow_entityreferences",
			Version: "4.0",
			Suite:   v4_0.PreferenceAllowEntityReferences,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "8.2.8.4_preference_include_annotations",
			Version: "4.0",
			Suite:   v4_0.PreferenceIncludeAnnotations,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "8.2.9_header_maxversion",
			Version: "4.0",
			Suite:   v4_0.HeaderMaxVersion,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "8.3_error_responses",
			Version: "4.0",
			Suite:   v4_0.ErrorResponses,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "8.4_error_response_consistency",
			Version: "4.0",
			Suite:   v4_0.ErrorResponseConsistency,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "9.2_metadata_document",
			Version: "4.0",
			Suite:   v4_0.MetadataDocument,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "9.2.1_metadata_reference_integrity",
			Version: "4.0",
			Suite:   v4_0.MetadataReferenceIntegrity,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "9.3_annotations_metadata",
			Version: "4.0",
			Suite:   v4_0.AnnotationsMetadata,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "10.1_json_format",
			Version: "4.0",
			Suite:   v4_0.JSONFormat,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "10.2_odata_annotations",
			Version: "4.0",
			Suite:   v4_0.ODataAnnotations,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.1_resource_path",
			Version: "4.0",
			Suite:   v4_0.ResourcePath,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.2.1_addressing_entities",
			Version: "4.0",
			Suite:   v4_0.AddressingEntities,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.2.1_crossjoin",
			Version: "4.0",
			Suite:   v4_0.CrossJoin,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "4.1_entity_identity",
			Version: "4.0",
			Suite:   v4_0.EntityIdentity,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.2.2_canonical_url",
			Version: "4.0",
			Suite:   v4_0.CanonicalURL,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.2.3_property_access",
			Version: "4.0",
			Suite:   v4_0.PropertyAccess,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.2.4_collection_operations",
			Version: "4.0",
			Suite:   v4_0.CollectionOperations,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.2.4.1_query_search",
			Version: "4.0",
			Suite:   v4_0.QuerySearch,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.2.4.2_count_segment",
			Version: "4.0",
			Suite:   v4_0.CountSegment,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.2.5.1_query_filter",
			Version: "4.0",
			Suite:   v4_0.QueryFilter,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.2.5.2_query_select_orderby",
			Version: "4.0",
			Suite:   v4_0.QuerySelectOrderby,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.2.5.3_query_top_skip",
			Version: "4.0",
			Suite:   v4_0.QueryTopSkip,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.2.5.4_query_apply",
			Version: "4.0",
			Suite:   v4_0.QueryApply,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.2.5.4.1_advanced_apply",
			Version: "4.0",
			Suite:   v4_0.AdvancedApply,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.2.5.4.2_apply_transformation_catalog",
			Version: "4.0",
			Suite:   v4_0.ApplyTransformationCatalog,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.2.5.4.3_apply_rollup",
			Version: "4.0",
			Suite:   v4_0.QueryApplyRollup,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name: "11.2.5.4.4_apply_pipeline", Version: "4.0", Suite: v4_0.QueryApplyPipeline,
		})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.2.5.4.5_apply_hierarchy", Version: "4.0", Suite: v4_0.QueryApplyHierarchy})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.2.5.4.6_apply_nested", Version: "4.0", Suite: v4_0.ApplyNested})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.2.5.5_query_count",
			Version: "4.0",
			Suite:   v4_0.QueryCount,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.2.5.6_query_expand",
			Version: "4.0",
			Suite:   v4_0.QueryExpand,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.2.5.7_query_skiptoken",
			Version: "4.0",
			Suite:   v4_0.QuerySkiptoken,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.2.5.8_parameter_aliases",
			Version: "4.0",
			Suite:   v4_0.ParameterAliases,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.2.5.9_nested_expand_options",
			Version: "4.0",
			Suite:   v4_0.NestedExpandOptions,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.2.5.9_nested_expand_advanced",
			Version: "4.0",
			Suite:   v4_0.NestedExpandAdvanced,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.2.5.10_query_option_combinations",
			Version: "4.0",
			Suite:   v4_0.QueryOptionCombinations,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.2.5.11_query_select_with_navigation_filter",
			Version: "4.0",
			Suite:   v4_0.QuerySelectWithNavigationFilter,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.2.5.12_pagination_edge_cases",
			Version: "4.0",
			Suite:   v4_0.PaginationEdgeCases,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.2.6_query_format",
			Version: "4.0",
			Suite:   v4_0.QueryFormat,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.2.7_metadata_levels",
			Version: "4.0",
			Suite:   v4_0.MetadataLevels,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.2.9_lambda_operators",
			Version: "4.0",
			Suite:   v4_0.LambdaOperators,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.2.10_addressing_operations",
			Version: "4.0",
			Suite:   v4_0.AddressingOperations,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.2.12_stream_properties",
			Version: "4.0",
			Suite:   v4_0.StreamProperties,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.2.13_type_casting",
			Version: "4.0",
			Suite:   v4_0.TypeCasting,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.2.14_url_encoding",
			Version: "4.0",
			Suite:   v4_0.URLEncoding,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.2.15_entity_references",
			Version: "4.0",
			Suite:   v4_0.EntityReferences,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.2.16_singleton_operations",
			Version: "4.0",
			Suite:   v4_0.SingletonOperations,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.2.17_case_sensitivity",
			Version: "4.0",
			Suite:   v4_0.CaseSensitivity,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.3.1_filter_string_functions",
			Version: "4.0",
			Suite:   v4_0.FilterStringFunctions,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.3.2_filter_date_functions",
			Version: "4.0",
			Suite:   v4_0.FilterDateFunctions,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.3.3_filter_arithmetic_functions",
			Version: "4.0",
			Suite:   v4_0.FilterArithmeticFunctions,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.3.4_filter_type_functions",
			Version: "4.0",
			Suite:   v4_0.FilterTypeFunctions,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.3.5_filter_logical_operators",
			Version: "4.0",
			Suite:   v4_0.FilterLogicalOperators,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.3.6_filter_comparison_operators",
			Version: "4.0",
			Suite:   v4_0.FilterComparisonOperators,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.3.7_filter_geo_functions",
			Version: "4.0",
			Suite:   v4_0.FilterGeoFunctions,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.3.8_filter_expanded_properties",
			Version: "4.0",
			Suite:   v4_0.FilterExpandedProperties,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.3.9_string_function_edge_cases",
			Version: "4.0",
			Suite:   v4_0.StringFunctionEdgeCases,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.3.10_filter_single_entity_navigation",
			Version: "4.0",
			Suite:   v4_0.FilterOnSingleEntityNavigationProperties,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.3.11_orderby_navigation_property",
			Version: "4.0",
			Suite:   v4_0.OrderByNavigationProperty,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.4.2_create_entity",
			Version: "4.0",
			Suite:   v4_0.CreateEntity,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.4.2.1_odata_bind",
			Version: "4.0",
			Suite:   v4_0.ODataBind,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.4.3_update_entity",
			Version: "4.0",
			Suite:   v4_0.UpdateEntity,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.4.4_delete_entity",
			Version: "4.0",
			Suite:   v4_0.DeleteEntity,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.4.5_upsert",
			Version: "4.0",
			Suite:   v4_0.Upsert,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.4.6_relationships",
			Version: "4.0",
			Suite:   v4_0.Relationships,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.4.6.1_navigation_property_operations",
			Version: "4.0",
			Suite:   v4_0.NavigationPropertyOperations,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.4.7_deep_insert",
			Version: "4.0",
			Suite:   v4_0.DeepInsert,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.4.8_modify_relationships",
			Version: "4.0",
			Suite:   v4_0.ModifyRelationships,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.4.9_batch_requests",
			Version: "4.0",
			Suite:   v4_0.BatchRequests,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.4.9.1_batch_error_handling",
			Version: "4.0",
			Suite:   v4_0.BatchErrorHandling,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.4.9.3_batch_content_id_referencing",
			Version: "4.0",
			Suite:   v4_0.BatchContentIDReferencing,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.4.10_asynchronous_requests",
			Version: "4.0",
			Suite:   v4_0.AsynchronousRequests,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.4.11_head_requests",
			Version: "4.0",
			Suite:   v4_0.HEADRequests,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.4.12_returning_results",
			Version: "4.0",
			Suite:   v4_0.ReturningResults,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.4.13_action_function_parameters",
			Version: "4.0",
			Suite:   v4_0.ActionFunctionParameters,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.4.14_null_value_handling",
			Version: "4.0",
			Suite:   v4_0.NullValueHandling,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.4.15_data_validation",
			Version: "4.0",
			Suite:   v4_0.DataValidation,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.5.1_conditional_requests",
			Version: "4.0",
			Suite:   v4_0.ConditionalRequests,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.6_annotations",
			Version: "4.0",
			Suite:   v4_0.InstanceAnnotations,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "12.1_operations",
			Version: "4.0",
			Suite:   v4_0.Operations,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "14.1_vocabulary_annotations",
			Version: "4.0",
			Suite:   v4_0.VocabularyAnnotations,
		})
	}

	// Register vocabulary tests (separate from protocol versions)
	if selectedVersion == "all" || selectedVersion == "vocabularies" || selectedVersion == "vocab" {
		// Core vocabulary tests
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "vocab_core_computed",
			Version: "vocabularies",
			Suite:   core.ComputedAnnotation,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "vocab_core_immutable",
			Version: "vocabularies",
			Suite:   core.ImmutableAnnotation,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "vocab_core_description",
			Version: "vocabularies",
			Suite:   core.DescriptionAnnotation,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "vocab_core_permissions",
			Version: "vocabularies",
			Suite:   core.PermissionsAnnotation,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "vocab_core_operation_available",
			Version: "vocabularies",
			Suite:   core.OperationAvailableAnnotation,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "vocab_core_long_description",
			Version: "vocabularies",
			Suite:   core.LongDescriptionAnnotation,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "vocab_core_optimistic_concurrency",
			Version: "vocabularies",
			Suite:   core.OptimisticConcurrencyAnnotation,
		})

		// Capabilities vocabulary tests
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "vocab_capabilities_insert",
			Version: "vocabularies",
			Suite:   capabilities.InsertRestrictions,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "vocab_capabilities_update",
			Version: "vocabularies",
			Suite:   capabilities.UpdateRestrictions,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "vocab_capabilities_delete",
			Version: "vocabularies",
			Suite:   capabilities.DeleteRestrictions,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "vocab_capabilities_filter",
			Version: "vocabularies",
			Suite:   capabilities.FilterRestrictions,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "vocab_capabilities_sort",
			Version: "vocabularies",
			Suite:   capabilities.SortRestrictions,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "vocab_capabilities_expand",
			Version: "vocabularies",
			Suite:   capabilities.ExpandRestrictions,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "vocab_capabilities_count",
			Version: "vocabularies",
			Suite:   capabilities.CountRestrictions,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "vocab_capabilities_select_support",
			Version: "vocabularies",
			Suite:   capabilities.SelectSupport,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "vocab_capabilities_read",
			Version: "vocabularies",
			Suite:   capabilities.ReadRestrictions,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "vocab_capabilities_change_tracking",
			Version: "vocabularies",
			Suite:   capabilities.ChangeTracking,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "vocab_capabilities_reference_query_restrictions",
			Version: "vocabularies",
			Suite:   capabilities.ReferenceQueryRestrictions,
		})

		// Aggregation vocabulary tests
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "vocab_aggregation_recursive_hierarchy",
			Version: "vocabularies",
			Suite:   aggregation.RecursiveHierarchyAnnotation,
		})

		// Validation vocabulary tests
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "vocab_validation_pattern",
			Version: "vocabularies",
			Suite:   validation.PatternAnnotation,
		})
	}

	// Register v4.01 tests
	if selectedVersion == "all" || selectedVersion == "4.01" {
		testSuites = append(testSuites, TestSuiteInfo{Name: "csdl_reference_integrity_4_01", Version: "4.01", Suite: func() *framework.TestSuite {
			return selectEditionCases(v4_0.MetadataReferenceIntegrity(), "4.01", "https://docs.oasis-open.org/odata/odata-csdl-xml/v4.01/os/odata-csdl-xml-v4.01-os.html#sec_EntityContainer", nil, "test_entity_set_entity_types_resolve", "test_singleton_types_resolve", "test_container_resource_names_are_unique", "test_structural_properties_are_unambiguous", "test_navigation_properties_are_unambiguous", "test_enum_members_are_unique")
		}, ConformanceLevel: framework.LevelIntermediate, Feature: "Metadata"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "csdl_wire_contract_4_01", Version: "4.01", Suite: func() *framework.TestSuite {
			return framework.CSDLWireContractTests("4.01", "https://docs.oasis-open.org/odata/odata-csdl-xml/v4.01/os/odata-csdl-xml-v4.01-os.html#sec_ReferentialConstraint")
		}, ConformanceLevel: framework.LevelAdvanced, Feature: "Metadata"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "5.1.1_date_functions_4_01", Version: "4.01", Suite: func() *framework.TestSuite {
			return selectEditionCases(v4_0.FilterDateFunctions(), "4.01", "https://docs.oasis-open.org/odata/odata/v4.01/os/part2-url-conventions/odata-v4.01-os-part2-url-conventions.html#sec_DateandTimeFunctions", []framework.RequiredCapability{framework.Require(framework.CapFilter, "Products")}, "test_year_function", "test_month_function", "test_day_function", "test_hour_function", "test_minute_function", "test_second_function", "test_fractionalseconds_function", "test_date_function", "test_time_function", "test_totaloffsetminutes_function", "test_now_function", "test_mindatetime_function", "test_maxdatetime_function", "test_totalseconds_function", "test_combined_date_functions")
		}, ConformanceLevel: framework.LevelIntermediate, Feature: "Filtering"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "5.1.1_arithmetic_functions_4_01", Version: "4.01", Suite: func() *framework.TestSuite {
			return selectEditionCases(v4_0.FilterArithmeticFunctions(), "4.01", "https://docs.oasis-open.org/odata/odata/v4.01/os/part2-url-conventions/odata-v4.01-os-part2-url-conventions.html#sec_ArithmeticFunctions", []framework.RequiredCapability{framework.Require(framework.CapFilter, "Products")}, "test_div_operator", "test_mod_operator", "test_ceiling_function", "test_floor_function", "test_round_function", "test_combined_arithmetic")
		}, ConformanceLevel: framework.LevelIntermediate, Feature: "Filtering"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "5.1.1_string_functions_4_01", Version: "4.01", Suite: func() *framework.TestSuite {
			return selectEditionCases(v4_0.FilterStringFunctions(), "4.01", "https://docs.oasis-open.org/odata/odata/v4.01/os/part2-url-conventions/odata-v4.01-os-part2-url-conventions.html#sec_StringandCollectionFunctions", []framework.RequiredCapability{framework.Require(framework.CapFilter, "Products")}, "test_substring_function")
		}, ConformanceLevel: framework.LevelIntermediate, Feature: "Filtering"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "5.1.1_numeric_type_functions_4_01", Version: "4.01", Suite: func() *framework.TestSuite {
			return selectEditionCases(v4_0.FilterTypeFunctions(), "4.01", "https://docs.oasis-open.org/odata/odata/v4.01/os/part2-url-conventions/odata-v4.01-os-part2-url-conventions.html#sec_TypeFunctions", []framework.RequiredCapability{framework.Require(framework.CapFilter, "Products")}, "test_isof_primitive_type", "test_cast_to_numeric", "test_cast_to_string")
		}, ConformanceLevel: framework.LevelIntermediate, Feature: "Filtering"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.7_multipart_contract_4_01", Version: "4.01", Suite: func() *framework.TestSuite {
			return framework.MultipartBatchContractTests("4.01", "https://docs.oasis-open.org/odata/odata/v4.01/os/part1-protocol/odata-v4.01-os-part1-protocol.html#sec_BatchRequests")
		}, ConformanceLevel: framework.LevelAdvanced, Feature: "Batch"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.5_operation_invocation_4_01", Version: "4.01", Suite: func() *framework.TestSuite {
			return framework.OperationInvocationContractTests("4.01", "https://docs.oasis-open.org/odata/odata/v4.01/os/part1-protocol/odata-v4.01-os-part1-protocol.html#sec_Operations")
		}, ConformanceLevel: framework.LevelAdvanced, Feature: "Operations"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.7_batch_action_contract_4_01", Version: "4.01", Suite: func() *framework.TestSuite {
			return framework.BatchActionContractTests("4.01", "https://docs.oasis-open.org/odata/odata/v4.01/os/part1-protocol/odata-v4.01-os-part1-protocol.html#sec_BatchRequests")
		}, ConformanceLevel: framework.LevelAdvanced, Feature: "Batch"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.6_async_contract_4_01", Version: "4.01", Suite: func() *framework.TestSuite {
			return framework.AsyncContractTests("4.01", "https://docs.oasis-open.org/odata/odata/v4.01/os/part1-protocol/odata-v4.01-os-part1-protocol.html#sec_AsynchronousRequests")
		}, ConformanceLevel: framework.LevelAdvanced, Feature: "Async"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.4_create_entity_4_01", Version: "4.01", Suite: func() *framework.TestSuite {
			return selectEditionCases(v4_0.CreateEntity(), "4.01", "https://docs.oasis-open.org/odata/odata/v4.01/os/part1-protocol/odata-v4.01-os-part1-protocol.html#sec_CreateanEntity", []framework.RequiredCapability{framework.Require(framework.CapInsert, "Products")}, "test_entity_in_response", "test_post_missing_required_field", "test_post_wrong_type_rejected", "test_post_client_supplied_key_ignored")
		}, ConformanceLevel: framework.LevelIntermediate, Feature: "Data Modification"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.4_update_entity_4_01", Version: "4.01", Suite: func() *framework.TestSuite {
			return selectEditionCases(v4_0.UpdateEntity(), "4.01", "https://docs.oasis-open.org/odata/odata/v4.01/os/part1-protocol/odata-v4.01-os-part1-protocol.html#sec_UpdateanEntity", []framework.RequiredCapability{framework.Require(framework.CapInsert, "Products"), framework.Require(framework.CapUpdate, "Products")}, "test_patch_update", "test_patch_conflicting_key_rejected", "test_put_conflicting_key_ignored", "test_put_response_body_validation")
		}, ConformanceLevel: framework.LevelIntermediate, Feature: "Data Modification"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.4_delete_entity_4_01", Version: "4.01", Suite: func() *framework.TestSuite {
			return selectEditionCases(v4_0.DeleteEntity(), "4.01", "https://docs.oasis-open.org/odata/odata/v4.01/os/part1-protocol/odata-v4.01-os-part1-protocol.html#sec_DeleteanEntity", []framework.RequiredCapability{framework.Require(framework.CapInsert, "Products"), framework.Require(framework.CapDelete, "Products")}, "test_delete_success")
		}, ConformanceLevel: framework.LevelIntermediate, Feature: "Data Modification"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.4_deep_insert_4_01", Version: "4.01", Suite: func() *framework.TestSuite {
			return selectEditionCases(v4_0.DeepInsert(), "4.01", "https://docs.oasis-open.org/odata/odata/v4.01/os/part1-protocol/odata-v4.01-os-part1-protocol.html#_Toc477876680", []framework.RequiredCapability{framework.Require(framework.CapInsert, "Products"), framework.Require(framework.CapExpand, "Products"), framework.Require(framework.CapFilter, "Products")}, "test_deep_insert_creates_related_entities", "test_deep_insert_invalid_nested_is_atomic")
		}, ConformanceLevel: framework.LevelAdvanced, Feature: "Data Modification"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.4_null_mutation_4_01", Version: "4.01", Suite: func() *framework.TestSuite {
			return selectEditionCases(v4_0.NullValueHandling(), "4.01", "https://docs.oasis-open.org/odata/odata/v4.01/os/part1-protocol/odata-v4.01-os-part1-protocol.html#sec_UpdateanEntity", []framework.RequiredCapability{framework.Require(framework.CapInsert, "Products"), framework.Require(framework.CapUpdate, "Products")}, "test_patch_to_null", "test_patch_omit_is_noop", "test_put_omitted_nullable_resets_to_null")
		}, ConformanceLevel: framework.LevelIntermediate, Feature: "Data Modification"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.4_conditional_write_4_01", Version: "4.01", Suite: func() *framework.TestSuite {
			return selectEditionCases(v4_0.ConditionalRequests(), "4.01", "https://docs.oasis-open.org/odata/odata/v4.01/os/part1-protocol/odata-v4.01-os-part1-protocol.html#sec_UseofETagsforAvoidingUpdateConflicts", []framework.RequiredCapability{framework.Require(framework.CapUpdate, "Products"), framework.Require(framework.CapDelete, "Products")}, "test_if_match_non_matching", "test_if_match_delete_matching", "test_if_match_delete_non_matching", "test_if_match_stale_etag_412")
		}, ConformanceLevel: framework.LevelAdvanced, Feature: "Concurrency"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.4_mutation_preconditions_4_01", Version: "4.01", Suite: func() *framework.TestSuite {
			return framework.MutationPreconditionTests("4.01", "https://docs.oasis-open.org/odata/odata/v4.01/os/part1-protocol/odata-v4.01-os-part1-protocol.html#sec_UseofETagsforAvoidingUpdateConflicts")
		}, ConformanceLevel: framework.LevelAdvanced, Feature: "Concurrency"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.2.6.1_filter_operand_identity_4_01", Version: "4.01", Suite: func() *framework.TestSuite {
			return framework.FilterOperandTests("4.01", "https://docs.oasis-open.org/odata/odata/v4.01/os/part1-protocol/odata-v4.01-os-part1-protocol.html#sec_SystemQueryOptionfilter")
		}, ConformanceLevel: framework.LevelIntermediate, Feature: "Filtering"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.2.6.1_filter_null_comparison_4_01", Version: "4.01", Suite: func() *framework.TestSuite {
			return framework.FilterNullComparisonTests("4.01", "https://docs.oasis-open.org/odata/odata/v4.01/os/part1-protocol/odata-v4.01-os-part1-protocol.html#sec_SystemQueryOptionfilter")
		}, ConformanceLevel: framework.LevelIntermediate, Feature: "Filtering"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.2.6.1_filter_function_operands_4_01", Version: "4.01", Suite: func() *framework.TestSuite {
			return framework.FilterFunctionOperandTests("4.01", "https://docs.oasis-open.org/odata/odata/v4.01/os/part1-protocol/odata-v4.01-os-part1-protocol.html#sec_SystemQueryOptionfilter")
		}, ConformanceLevel: framework.LevelIntermediate, Feature: "Filtering"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.2.6.1_filter_lambda_null_comparison_4_01", Version: "4.01", Suite: func() *framework.TestSuite {
			return framework.LambdaNullComparisonTests("4.01", "https://docs.oasis-open.org/odata/odata/v4.01/os/part1-protocol/odata-v4.01-os-part1-protocol.html#sec_SystemQueryOptionfilter")
		}, ConformanceLevel: framework.LevelIntermediate, Feature: "Filtering"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.2.6.1_collection_read_contract_4_01", Version: "4.01", Suite: func() *framework.TestSuite {
			return framework.CollectionReadContractTests("4.01", "https://docs.oasis-open.org/odata/odata/v4.01/os/part1-protocol/odata-v4.01-os-part1-protocol.html#sec_QueryingCollections")
		}, ConformanceLevel: framework.LevelIntermediate, Feature: "Requesting Data"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.2.6.1_delta_contract_4_01", Version: "4.01", Suite: func() *framework.TestSuite {
			return framework.DeltaContractTests("4.01", "https://docs.oasis-open.org/odata/odata/v4.01/os/part1-protocol/odata-v4.01-os-part1-protocol.html#sec_UsingDeltaLinks")
		}, ConformanceLevel: framework.LevelAdvanced, Feature: "Change Tracking"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.2_stream_property_requests_4_01", Version: "4.01", Suite: func() *framework.TestSuite {
			return framework.StreamPropertyRequestTests("4.01", "https://docs.oasis-open.org/odata/odata/v4.01/os/part2-url-conventions/odata-v4.01-os-part2-url-conventions.html#sec_AddressingaPropertyValue")
		}, ConformanceLevel: framework.LevelAdvanced, Feature: "Named Stream Properties"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.2_complex_compute_4_01", Version: "4.01", Suite: func() *framework.TestSuite {
			return framework.ComplexComputeRequestTests("4.01", "https://docs.oasis-open.org/odata/odata/v4.01/os/part1-protocol/odata-v4.01-os-part1-protocol.html#sec_SystemQueryOptionselect")
		}, ConformanceLevel: framework.LevelIntermediate, Feature: "Selection"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.2_nullable_complex_4_01", Version: "4.01", Suite: func() *framework.TestSuite {
			return framework.NullableComplexRequestTests("4.01", "https://docs.oasis-open.org/odata/odata/v4.01/os/part1-protocol/odata-v4.01-os-part1-protocol.html#sec_SystemQueryOptionselect")
		}, ConformanceLevel: framework.LevelIntermediate, Feature: "Selection"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.2_select_collection_4_01", Version: "4.01", Suite: func() *framework.TestSuite {
			return framework.CollectionSelectRequestTests("4.01", "https://docs.oasis-open.org/odata/odata/v4.01/os/part2-url-conventions/odata-v4.01-os-part2-url-conventions.html#sec_SystemQueryOptionselect")
		}, ConformanceLevel: framework.LevelIntermediate, Feature: "Selection"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.2_select_requests_4_01", Version: "4.01", Suite: func() *framework.TestSuite {
			return framework.SelectRequestTests("4.01", "https://docs.oasis-open.org/odata/odata/v4.01/os/part1-protocol/odata-v4.01-os-part1-protocol.html#sec_SystemQueryOptionselect")
		}, ConformanceLevel: framework.LevelIntermediate, Feature: "Selection"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.2_expanded_select_4_01", Version: "4.01", Suite: func() *framework.TestSuite {
			return framework.ExpandedSelectRequestTests("4.01", "https://docs.oasis-open.org/odata/odata/v4.01/os/part1-protocol/odata-v4.01-os-part1-protocol.html#sec_SystemQueryOptionselect")
		}, ConformanceLevel: framework.LevelIntermediate, Feature: "Selection"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.2_operation_selection_4_01", Version: "4.01", Suite: func() *framework.TestSuite {
			return framework.OperationSelectionRequestTests("4.01", "https://docs.oasis-open.org/odata/odata/v4.01/os/part1-protocol/odata-v4.01-os-part1-protocol.html#sec_SystemQueryOptionselect")
		}, ConformanceLevel: framework.LevelIntermediate, Feature: "Selection"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.2_annotation_selection_4_01", Version: "4.01", Suite: func() *framework.TestSuite {
			return framework.AnnotationSelectionRequestTests("4.01", "https://docs.oasis-open.org/odata/odata/v4.01/os/part1-protocol/odata-v4.01-os-part1-protocol.html#sec_SystemQueryOptionselect")
		}, ConformanceLevel: framework.LevelIntermediate, Feature: "Selection"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.2_expanded_property_options_4_01", Version: "4.01", Suite: func() *framework.TestSuite {
			return framework.ExpandedPropertyOptionTests("4.01", "https://docs.oasis-open.org/odata/odata/v4.01/os/part1-protocol/odata-v4.01-os-part1-protocol.html#sec_SystemQueryOptionselect")
		}, ConformanceLevel: framework.LevelIntermediate, Feature: "Selection"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.2_property_requests_4_01", Version: "4.01", Suite: func() *framework.TestSuite {
			return framework.PropertyRequestTests("4.01", "https://docs.oasis-open.org/odata/odata/v4.01/os/part1-protocol/odata-v4.01-os-part1-protocol.html#sec_RequestingIndividualProperties")
		}, ConformanceLevel: framework.LevelMinimal, Feature: "Individual Properties"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.2_media_requests_4_01", Version: "4.01", Suite: func() *framework.TestSuite {
			return framework.MediaRequestTests("4.01", "https://docs.oasis-open.org/odata/odata/v4.01/os/part1-protocol/odata-v4.01-os-part1-protocol.html#_Toc370374871")
		}, ConformanceLevel: framework.LevelAdvanced, Feature: "Media Streams"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.2_requesting_data_4_01_entity", Version: "4.01", Suite: func() *framework.TestSuite {
			return framework.RequestingDataTests("4.01", "https://docs.oasis-open.org/odata/odata/v4.01/os/part1-protocol/odata-v4.01-os-part1-protocol.html#sec_RequestingData", "entity")
		}, ConformanceLevel: framework.LevelMinimal, Feature: "Requesting Data"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.2_requesting_data_4_01_query", Version: "4.01", Suite: func() *framework.TestSuite {
			return framework.RequestingDataTests("4.01", "https://docs.oasis-open.org/odata/odata/v4.01/os/part1-protocol/odata-v4.01-os-part1-protocol.html#sec_RequestingData", "query")
		}, ConformanceLevel: framework.LevelAdvanced, Feature: "Requesting Data"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.1_metadata_requests_4_01", Version: "4.01", Suite: func() *framework.TestSuite {
			return framework.MetadataRequestTests("4.01", "https://docs.oasis-open.org/odata/odata/v4.01/os/part1-protocol/odata-v4.01-os-part1-protocol.html#sec_MetadataRequests")
		}, ConformanceLevel: framework.LevelMinimal, Feature: "Metadata Requests"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "10_context_url_4_01", Version: "4.01", Suite: func() *framework.TestSuite {
			return framework.ContextURLTests("4.01", "https://docs.oasis-open.org/odata/odata/v4.01/os/part1-protocol/odata-v4.01-os-part1-protocol.html#sec_ContextURL", "core")
		}, ConformanceLevel: framework.LevelMinimal, Feature: "Context URL"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "10_context_url_4_01_delta", Version: "4.01", Suite: func() *framework.TestSuite {
			return framework.ContextURLTests("4.01", "https://docs.oasis-open.org/odata/odata/v4.01/os/part1-protocol/odata-v4.01-os-part1-protocol.html#sec_ContextURL", "delta")
		}, ConformanceLevel: framework.LevelIntermediate, Feature: "Delta"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "10_context_url_4_01_virtual", Version: "4.01", Suite: func() *framework.TestSuite {
			return framework.ContextURLTests("4.01", "https://docs.oasis-open.org/odata/odata/v4.01/os/part1-protocol/odata-v4.01-os-part1-protocol.html#sec_ContextURL", "virtual")
		}, ConformanceLevel: framework.LevelAdvanced, Feature: "Virtual Collections"})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:             "8.2.1_header_accept_4_01",
			Version:          "4.01",
			Suite:            v4_01.HeaderAccept,
			ConformanceLevel: framework.LevelMinimal,
			Feature:          "HTTP Protocol",
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name: "9.1.2_create_response_4_01", Version: "4.01", Suite: v4_01.CreateResponse,
			ConformanceLevel: framework.LevelMinimal, Feature: "HTTP Protocol",
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "8.2.6_header_odata_version",
			Version: "4.01",
			Suite:   v4_01.HeaderODataVersion,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "8.2.6_header_isolation",
			Version: "4.01",
			Suite:   v4_01.HeaderIsolation,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "8.2.9_header_maxversion",
			Version: "4.01",
			Suite:   v4_01.HeaderMaxVersion,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "8.3.8_header_vary",
			Version: "4.01",
			Suite:   v4_01.HeaderVary,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "9.2_metadata_documents_4_01",
			Version: "4.01",
			Suite:   v4_01.MetadataDocuments,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "10.2_json_control_4_01",
			Version: "4.01",
			Suite:   v4_01.JSONControlInformation,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.2.1_key_as_segments",
			Version: "4.01",
			Suite:   v4_01.KeyAsSegments,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.2.1_additional_paths_4_01",
			Version: "4.01",
			Suite:   v4_01.AdditionalResourcePaths,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.2.5.9_nested_expand_options",
			Version: "4.01",
			Suite:   v4_01.NestedExpandOptions,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "8.2.8.6_preference_omit_values",
			Version: "4.01",
			Suite:   v4_01.PreferenceOmitValues,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "8.2.8.10_preference_wait",
			Version: "4.01",
			Suite:   v4_01.PreferenceWait,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.2.5.1_filter_in_operator",
			Version: "4.01",
			Suite:   v4_01.InOperator,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.5.1.1_filter_divby_operator",
			Version: "4.01",
			Suite:   v4_01.FilterDivByOperator,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.2.5.8_query_compute",
			Version: "4.01",
			Suite:   v4_01.QueryCompute,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.2.5.11_orderby_computed_properties",
			Version: "4.01",
			Suite:   v4_01.OrderByComputedProperties,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.2.5.13_query_index",
			Version: "4.01",
			Suite:   v4_01.QueryIndex,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.2.12_query_schemaversion",
			Version: "4.01",
			Suite:   v4_01.QuerySchemaVersion,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.2.17_case_insensitive_system_query_options",
			Version: "4.01",
			Suite:   v4_01.CaseInsensitiveSystemQueryOptions,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "12.2_function_action_overloading",
			Version: "4.01",
			Suite:   v4_01.FunctionActionOverloading,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "19_json_batch",
			Version: "4.01",
			Suite:   v4_01.JSONBatch,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.2.5.14_wildcard_select_expand",
			Version: "4.01",
			Suite:   v4_01.WildcardSelectExpand,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "11.5.3.3_filter_matches_pattern",
			Version: "4.01",
			Suite:   v4_01.MatchesPatternFilter,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "5.1.1.13_primitive_literals_4_01",
			Version: "4.01",
			Suite:   v4_01.PrimitiveLiterals,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "13.2_intermediate_deltas_4_01",
			Version: "4.01",
			Suite:   v4_01.IntermediateDeltas,
		})
		testSuites = append(testSuites, TestSuiteInfo{
			Name:    "13.2_advanced_deltas_4_01",
			Version: "4.01",
			Suite:   v4_01.AdvancedDeltas,
		})
	}

	if selectedVersion == "all" || selectedVersion == "4.02" {
		testSuites = append(testSuites, TestSuiteInfo{Name: "csdl_reference_integrity_4_02", Version: "4.02", Suite: func() *framework.TestSuite {
			return selectEditionCases(v4_0.MetadataReferenceIntegrity(), "4.02", "https://docs.oasis-open.org/odata/odata-csdl-xml/v4.02/cs01/odata-csdl-xml-v4.02-cs01.html#EntityContainer", nil, "test_entity_set_entity_types_resolve", "test_singleton_types_resolve", "test_container_resource_names_are_unique", "test_structural_properties_are_unambiguous", "test_navigation_properties_are_unambiguous", "test_enum_members_are_unique")
		}, ConformanceLevel: framework.LevelIntermediate, Feature: "Metadata"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "csdl_wire_contract_4_02", Version: "4.02", Suite: func() *framework.TestSuite {
			return framework.CSDLWireContractTests("4.02", "https://docs.oasis-open.org/odata/odata-csdl-xml/v4.02/cs01/odata-csdl-xml-v4.02-cs01.html#ReferentialConstraint")
		}, ConformanceLevel: framework.LevelAdvanced, Feature: "Metadata"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "5.1.1_date_functions_4_02", Version: "4.02", Suite: func() *framework.TestSuite {
			return selectEditionCases(v4_0.FilterDateFunctions(), "4.02", "https://docs.oasis-open.org/odata/odata/v4.02/cs01/part2-url-conventions/odata-v4.02-cs01-part2-url-conventions.html#DateandTimeFunctions", []framework.RequiredCapability{framework.Require(framework.CapFilter, "Products")}, "test_year_function", "test_month_function", "test_day_function", "test_hour_function", "test_minute_function", "test_second_function", "test_fractionalseconds_function", "test_date_function", "test_time_function", "test_totaloffsetminutes_function", "test_now_function", "test_mindatetime_function", "test_maxdatetime_function", "test_totalseconds_function", "test_combined_date_functions")
		}, ConformanceLevel: framework.LevelIntermediate, Feature: "Filtering"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "5.1.1_arithmetic_functions_4_02", Version: "4.02", Suite: func() *framework.TestSuite {
			return selectEditionCases(v4_0.FilterArithmeticFunctions(), "4.02", "https://docs.oasis-open.org/odata/odata/v4.02/cs01/part2-url-conventions/odata-v4.02-cs01-part2-url-conventions.html#ArithmeticFunctions", []framework.RequiredCapability{framework.Require(framework.CapFilter, "Products")}, "test_div_operator", "test_mod_operator", "test_ceiling_function", "test_floor_function", "test_round_function", "test_combined_arithmetic")
		}, ConformanceLevel: framework.LevelIntermediate, Feature: "Filtering"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "5.1.1_string_functions_4_02", Version: "4.02", Suite: func() *framework.TestSuite {
			return selectEditionCases(v4_0.FilterStringFunctions(), "4.02", "https://docs.oasis-open.org/odata/odata/v4.02/cs01/part2-url-conventions/odata-v4.02-cs01-part2-url-conventions.html#StringandCollectionFunctions", []framework.RequiredCapability{framework.Require(framework.CapFilter, "Products")}, "test_substring_function")
		}, ConformanceLevel: framework.LevelIntermediate, Feature: "Filtering"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "5.1.1_numeric_type_functions_4_02", Version: "4.02", Suite: func() *framework.TestSuite {
			return selectEditionCases(v4_0.FilterTypeFunctions(), "4.02", "https://docs.oasis-open.org/odata/odata/v4.02/cs01/part2-url-conventions/odata-v4.02-cs01-part2-url-conventions.html#TypeFunctions", []framework.RequiredCapability{framework.Require(framework.CapFilter, "Products")}, "test_isof_primitive_type", "test_cast_to_numeric", "test_cast_to_string")
		}, ConformanceLevel: framework.LevelIntermediate, Feature: "Filtering"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.7_multipart_contract_4_02", Version: "4.02", Suite: func() *framework.TestSuite {
			return framework.MultipartBatchContractTests("4.02", "https://docs.oasis-open.org/odata/odata/v4.02/cs01/part1-protocol/odata-v4.02-cs01-part1-protocol.html#BatchRequests")
		}, ConformanceLevel: framework.LevelAdvanced, Feature: "Batch"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.5_operation_invocation_4_02", Version: "4.02", Suite: func() *framework.TestSuite {
			return framework.OperationInvocationContractTests("4.02", "https://docs.oasis-open.org/odata/odata/v4.02/cs01/part1-protocol/odata-v4.02-cs01-part1-protocol.html#Operations")
		}, ConformanceLevel: framework.LevelAdvanced, Feature: "Operations"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.7_batch_action_contract_4_02", Version: "4.02", Suite: func() *framework.TestSuite {
			return framework.BatchActionContractTests("4.02", "https://docs.oasis-open.org/odata/odata/v4.02/cs01/part1-protocol/odata-v4.02-cs01-part1-protocol.html#BatchRequests")
		}, ConformanceLevel: framework.LevelAdvanced, Feature: "Batch"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.6_async_contract_4_02", Version: "4.02", Suite: func() *framework.TestSuite {
			return framework.AsyncContractTests("4.02", "https://docs.oasis-open.org/odata/odata/v4.02/cs01/part1-protocol/odata-v4.02-cs01-part1-protocol.html#AsynchronousRequests")
		}, ConformanceLevel: framework.LevelAdvanced, Feature: "Async"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.4_create_entity_4_02", Version: "4.02", Suite: func() *framework.TestSuite {
			return selectEditionCases(v4_0.CreateEntity(), "4.02", "https://docs.oasis-open.org/odata/odata/v4.02/cs01/part1-protocol/odata-v4.02-cs01-part1-protocol.html#CreateanEntity", []framework.RequiredCapability{framework.Require(framework.CapInsert, "Products")}, "test_entity_in_response", "test_post_missing_required_field", "test_post_wrong_type_rejected", "test_post_client_supplied_key_ignored")
		}, ConformanceLevel: framework.LevelIntermediate, Feature: "Data Modification"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.4_update_entity_4_02", Version: "4.02", Suite: func() *framework.TestSuite {
			return selectEditionCases(v4_0.UpdateEntity(), "4.02", "https://docs.oasis-open.org/odata/odata/v4.02/cs01/part1-protocol/odata-v4.02-cs01-part1-protocol.html#UpdateanEntity", []framework.RequiredCapability{framework.Require(framework.CapInsert, "Products"), framework.Require(framework.CapUpdate, "Products")}, "test_patch_update", "test_patch_conflicting_key_rejected", "test_put_conflicting_key_ignored", "test_put_response_body_validation")
		}, ConformanceLevel: framework.LevelIntermediate, Feature: "Data Modification"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.4_delete_entity_4_02", Version: "4.02", Suite: func() *framework.TestSuite {
			return selectEditionCases(v4_0.DeleteEntity(), "4.02", "https://docs.oasis-open.org/odata/odata/v4.02/cs01/part1-protocol/odata-v4.02-cs01-part1-protocol.html#DeleteanEntity", []framework.RequiredCapability{framework.Require(framework.CapInsert, "Products"), framework.Require(framework.CapDelete, "Products")}, "test_delete_success")
		}, ConformanceLevel: framework.LevelIntermediate, Feature: "Data Modification"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.4_deep_insert_4_02", Version: "4.02", Suite: func() *framework.TestSuite {
			return selectEditionCases(v4_0.DeepInsert(), "4.02", "https://docs.oasis-open.org/odata/odata/v4.02/cs01/part1-protocol/odata-v4.02-cs01-part1-protocol.html#CreateRelatedEntitiesWhenCreatinganEntity", []framework.RequiredCapability{framework.Require(framework.CapInsert, "Products"), framework.Require(framework.CapExpand, "Products"), framework.Require(framework.CapFilter, "Products")}, "test_deep_insert_creates_related_entities", "test_deep_insert_invalid_nested_is_atomic")
		}, ConformanceLevel: framework.LevelAdvanced, Feature: "Data Modification"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.4_null_mutation_4_02", Version: "4.02", Suite: func() *framework.TestSuite {
			return selectEditionCases(v4_0.NullValueHandling(), "4.02", "https://docs.oasis-open.org/odata/odata/v4.02/cs01/part1-protocol/odata-v4.02-cs01-part1-protocol.html#UpdateanEntity", []framework.RequiredCapability{framework.Require(framework.CapInsert, "Products"), framework.Require(framework.CapUpdate, "Products")}, "test_patch_to_null", "test_patch_omit_is_noop", "test_put_omitted_nullable_resets_to_null")
		}, ConformanceLevel: framework.LevelIntermediate, Feature: "Data Modification"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.4_conditional_write_4_02", Version: "4.02", Suite: func() *framework.TestSuite {
			return selectEditionCases(v4_0.ConditionalRequests(), "4.02", "https://docs.oasis-open.org/odata/odata/v4.02/cs01/part1-protocol/odata-v4.02-cs01-part1-protocol.html#UseofETagsforAvoidingUpdateConflicts", []framework.RequiredCapability{framework.Require(framework.CapUpdate, "Products"), framework.Require(framework.CapDelete, "Products")}, "test_if_match_non_matching", "test_if_match_delete_matching", "test_if_match_delete_non_matching", "test_if_match_stale_etag_412")
		}, ConformanceLevel: framework.LevelAdvanced, Feature: "Concurrency"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.4_mutation_preconditions_4_02", Version: "4.02", Suite: func() *framework.TestSuite {
			return framework.MutationPreconditionTests("4.02", "https://docs.oasis-open.org/odata/odata/v4.02/cs01/part1-protocol/odata-v4.02-cs01-part1-protocol.html#UseofETagsforAvoidingUpdateConflicts")
		}, ConformanceLevel: framework.LevelAdvanced, Feature: "Concurrency"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.2.6.1_filter_operand_identity_4_02", Version: "4.02", Suite: func() *framework.TestSuite {
			return framework.FilterOperandTests("4.02", "https://docs.oasis-open.org/odata/odata/v4.02/cs01/part1-protocol/odata-v4.02-cs01-part1-protocol.html#SystemQueryOptionfilter")
		}, ConformanceLevel: framework.LevelIntermediate, Feature: "Filtering"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.2.6.1_filter_null_comparison_4_02", Version: "4.02", Suite: func() *framework.TestSuite {
			return framework.FilterNullComparisonTests("4.02", "https://docs.oasis-open.org/odata/odata/v4.02/cs01/part1-protocol/odata-v4.02-cs01-part1-protocol.html#SystemQueryOptionfilter")
		}, ConformanceLevel: framework.LevelIntermediate, Feature: "Filtering"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.2.6.1_filter_function_operands_4_02", Version: "4.02", Suite: func() *framework.TestSuite {
			return framework.FilterFunctionOperandTests("4.02", "https://docs.oasis-open.org/odata/odata/v4.02/cs01/part1-protocol/odata-v4.02-cs01-part1-protocol.html#SystemQueryOptionfilter")
		}, ConformanceLevel: framework.LevelIntermediate, Feature: "Filtering"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.2.6.1_filter_lambda_null_comparison_4_02", Version: "4.02", Suite: func() *framework.TestSuite {
			return framework.LambdaNullComparisonTests("4.02", "https://docs.oasis-open.org/odata/odata/v4.02/cs01/part1-protocol/odata-v4.02-cs01-part1-protocol.html#SystemQueryOptionfilter")
		}, ConformanceLevel: framework.LevelIntermediate, Feature: "Filtering"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.2.6.1_collection_read_contract_4_02", Version: "4.02", Suite: func() *framework.TestSuite {
			return framework.CollectionReadContractTests("4.02", "https://docs.oasis-open.org/odata/odata/v4.02/cs01/part1-protocol/odata-v4.02-cs01-part1-protocol.html#QueryingCollections")
		}, ConformanceLevel: framework.LevelIntermediate, Feature: "Requesting Data"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.2.6.1_delta_contract_4_02", Version: "4.02", Suite: func() *framework.TestSuite {
			return framework.DeltaContractTests("4.02", "https://docs.oasis-open.org/odata/odata/v4.02/cs01/part1-protocol/odata-v4.02-cs01-part1-protocol.html#UsingDeltaLinks")
		}, ConformanceLevel: framework.LevelAdvanced, Feature: "Change Tracking"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.2_stream_property_requests_4_02", Version: "4.02", Suite: func() *framework.TestSuite {
			return framework.StreamPropertyRequestTests("4.02", "https://docs.oasis-open.org/odata/odata/v4.02/cs01/part2-url-conventions/odata-v4.02-cs01-part2-url-conventions.html#AddressingaRawValue")
		}, ConformanceLevel: framework.LevelAdvanced, Feature: "Named Stream Properties"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.2_complex_compute_4_02", Version: "4.02", Suite: func() *framework.TestSuite {
			return framework.ComplexComputeRequestTests("4.02", "https://docs.oasis-open.org/odata/odata/v4.02/cs01/part1-protocol/odata-v4.02-cs01-part1-protocol.html#SelectOptions")
		}, ConformanceLevel: framework.LevelIntermediate, Feature: "Selection"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.2_nullable_complex_4_02", Version: "4.02", Suite: func() *framework.TestSuite {
			return framework.NullableComplexRequestTests("4.02", "https://docs.oasis-open.org/odata/odata/v4.02/cs01/part1-protocol/odata-v4.02-cs01-part1-protocol.html#SystemQueryOptionselect")
		}, ConformanceLevel: framework.LevelIntermediate, Feature: "Selection"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.2_select_collection_4_02", Version: "4.02", Suite: func() *framework.TestSuite {
			return framework.CollectionSelectRequestTests("4.02", "https://docs.oasis-open.org/odata/odata/v4.02/cs01/part2-url-conventions/odata-v4.02-cs01-part2-url-conventions.html#SelectOptions")
		}, ConformanceLevel: framework.LevelIntermediate, Feature: "Selection"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.2_select_requests_4_02", Version: "4.02", Suite: func() *framework.TestSuite {
			return framework.SelectRequestTests("4.02", "https://docs.oasis-open.org/odata/odata/v4.02/cs01/part1-protocol/odata-v4.02-cs01-part1-protocol.html#SystemQueryOptionselect")
		}, ConformanceLevel: framework.LevelIntermediate, Feature: "Selection"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.2_expanded_select_4_02", Version: "4.02", Suite: func() *framework.TestSuite {
			return framework.ExpandedSelectRequestTests("4.02", "https://docs.oasis-open.org/odata/odata/v4.02/cs01/part1-protocol/odata-v4.02-cs01-part1-protocol.html#SystemQueryOptionselect")
		}, ConformanceLevel: framework.LevelIntermediate, Feature: "Selection"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.2_operation_selection_4_02", Version: "4.02", Suite: func() *framework.TestSuite {
			return framework.OperationSelectionRequestTests("4.02", "https://docs.oasis-open.org/odata/odata/v4.02/cs01/part1-protocol/odata-v4.02-cs01-part1-protocol.html#SystemQueryOptionselect")
		}, ConformanceLevel: framework.LevelIntermediate, Feature: "Selection"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.2_annotation_selection_4_02", Version: "4.02", Suite: func() *framework.TestSuite {
			return framework.AnnotationSelectionRequestTests("4.02", "https://docs.oasis-open.org/odata/odata/v4.02/cs01/part1-protocol/odata-v4.02-cs01-part1-protocol.html#SystemQueryOptionselect")
		}, ConformanceLevel: framework.LevelIntermediate, Feature: "Selection"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.2_expanded_property_options_4_02", Version: "4.02", Suite: func() *framework.TestSuite {
			return framework.ExpandedPropertyOptionTests("4.02", "https://docs.oasis-open.org/odata/odata/v4.02/cs01/part1-protocol/odata-v4.02-cs01-part1-protocol.html#SystemQueryOptionselect")
		}, ConformanceLevel: framework.LevelIntermediate, Feature: "Selection"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.2_property_requests_4_02", Version: "4.02", Suite: func() *framework.TestSuite {
			return framework.PropertyRequestTests("4.02", "https://docs.oasis-open.org/odata/odata/v4.02/cs01/part1-protocol/odata-v4.02-cs01-part1-protocol.html#RequestingIndividualProperties")
		}, ConformanceLevel: framework.LevelMinimal, Feature: "Individual Properties"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.2_media_requests_4_02", Version: "4.02", Suite: func() *framework.TestSuite {
			return framework.MediaRequestTests("4.02", "https://docs.oasis-open.org/odata/odata/v4.02/cs01/part1-protocol/odata-v4.02-cs01-part1-protocol.html#RequestingtheMediaStreamofaMediaEntityusingvalue")
		}, ConformanceLevel: framework.LevelAdvanced, Feature: "Media Streams"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.2_requesting_data_4_02_entity", Version: "4.02", Suite: func() *framework.TestSuite {
			return framework.RequestingDataTests("4.02", "https://docs.oasis-open.org/odata/odata/v4.02/cs01/part1-protocol/odata-v4.02-cs01-part1-protocol.html#RequestingData", "entity")
		}, ConformanceLevel: framework.LevelMinimal, Feature: "Requesting Data"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.2_requesting_data_4_02_query", Version: "4.02", Suite: func() *framework.TestSuite {
			return framework.RequestingDataTests("4.02", "https://docs.oasis-open.org/odata/odata/v4.02/cs01/part1-protocol/odata-v4.02-cs01-part1-protocol.html#RequestingData", "query")
		}, ConformanceLevel: framework.LevelAdvanced, Feature: "Requesting Data"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "11.1_metadata_requests_4_02", Version: "4.02", Suite: func() *framework.TestSuite {
			return framework.MetadataRequestTests("4.02", "https://docs.oasis-open.org/odata/odata/v4.02/cs01/part1-protocol/odata-v4.02-cs01-part1-protocol.html#MetadataRequests")
		}, ConformanceLevel: framework.LevelMinimal, Feature: "Metadata Requests"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "10_context_url_4_02", Version: "4.02", Suite: func() *framework.TestSuite {
			return framework.ContextURLTests("4.02", "https://docs.oasis-open.org/odata/odata/v4.02/cs01/part1-protocol/odata-v4.02-cs01-part1-protocol.html#ContextURL", "core")
		}, ConformanceLevel: framework.LevelMinimal, Feature: "Context URL"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "10_context_url_4_02_delta", Version: "4.02", Suite: func() *framework.TestSuite {
			return framework.ContextURLTests("4.02", "https://docs.oasis-open.org/odata/odata/v4.02/cs01/part1-protocol/odata-v4.02-cs01-part1-protocol.html#ContextURL", "delta")
		}, ConformanceLevel: framework.LevelIntermediate, Feature: "Delta"})
		testSuites = append(testSuites, TestSuiteInfo{Name: "10_context_url_4_02_virtual", Version: "4.02", Suite: func() *framework.TestSuite {
			return framework.ContextURLTests("4.02", "https://docs.oasis-open.org/odata/odata/v4.02/cs01/part1-protocol/odata-v4.02-cs01-part1-protocol.html#ContextURL", "virtual")
		}, ConformanceLevel: framework.LevelAdvanced, Feature: "Virtual Collections"})
		testSuites = append(testSuites,
			TestSuiteInfo{
				Name: "8.2.1_header_accept_4_02", Version: "4.02", Suite: v4_02.HeaderAccept,
				ConformanceLevel: framework.LevelMinimal, Feature: "HTTP Protocol",
			},
			TestSuiteInfo{
				Name: "9.1.2_create_response_4_02", Version: "4.02", Suite: v4_02.CreateResponse,
				ConformanceLevel: framework.LevelMinimal, Feature: "HTTP Protocol",
			},
			TestSuiteInfo{
				Name: "5.1_protocol_versioning_4_02", Version: "4.02", Suite: v4_02.ProtocolVersioning,
				ConformanceLevel: framework.LevelMinimal, Feature: "HTTP Protocol",
			},
			TestSuiteInfo{
				Name: "8.2.6_header_isolation_4_02", Version: "4.02", Suite: v4_02.HeaderIsolation,
				ConformanceLevel: framework.LevelAdvanced, Feature: "HTTP Protocol",
			},
			TestSuiteInfo{
				Name: "10.2_context_url_4_02", Version: "4.02", Suite: v4_02.ContextURL,
				ConformanceLevel: framework.LevelMinimal, Feature: "URL Conventions",
			},
			TestSuiteInfo{
				Name: "5.1.4_select_keys_4_02", Version: "4.02", Suite: v4_02.SelectKeys,
				ConformanceLevel: framework.LevelIntermediate, Feature: "Selection",
			},
			TestSuiteInfo{
				Name: "4.17_query_request_body_4_02", Version: "4.02", Suite: v4_02.QueryRequestBody,
				ConformanceLevel: framework.LevelIntermediate, Feature: "Query Options",
			},
			TestSuiteInfo{
				Name: "5.1.3_expand_4_02", Version: "4.02", Suite: v4_02.Expand,
				ConformanceLevel: framework.LevelAdvanced, Feature: "Expansion",
			},
			TestSuiteInfo{
				Name: "5.1.1.7.1_filter_matches_pattern_4_02", Version: "4.02", Suite: v4_02.MatchesPattern,
				ConformanceLevel: framework.LevelAdvanced, Feature: "Filtering",
			},
			TestSuiteInfo{
				Name: "19_json_batch_4_02", Version: "4.02", Suite: v4_02.JSONBatch,
				ConformanceLevel: framework.LevelAdvanced, Feature: "Batch",
			},
			TestSuiteInfo{
				Name: "15_delta_payload_4_02", Version: "4.02", Suite: v4_02.DeltaPayload,
				ConformanceLevel: framework.LevelIntermediate, Feature: "Delta",
			},
		)
	}

	return testSuites
}

// selectEditionCases reuses edition-independent requests and substantive
// oracles rather than duplicating their implementation in another package.
func selectEditionCases(suite *framework.TestSuite, version, spec string, required []framework.RequiredCapability, ids ...string) *framework.TestSuite {
	wanted := make(map[string]bool, len(ids))
	for _, id := range ids {
		wanted[id] = true
	}
	selected := make([]framework.Test, 0, len(ids))
	for _, test := range suite.Tests {
		if wanted[test.Name] {
			selected = append(selected, test)
			delete(wanted, test.Name)
		}
	}
	if len(wanted) != 0 {
		panic("unknown case in edition-specific suite")
	}
	suite.Tests = selected
	suite.Name += " (" + version + ")"
	suite.SpecURL = spec
	suite.RequiredCapabilities = required
	return suite
}
