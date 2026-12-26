package main

import (
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/nlstn/odata-compliance-suite/framework"
)

const validFormats = "text, junit, json, sarif"

// buildVersion is stamped at build time via -ldflags "-X main.buildVersion=...".
// It defaults to "dev" for `go run` / `go build` without ldflags.
var buildVersion = "dev"

var (
	coverageMatrix = flag.Bool("coverage-matrix", false, "Print the offline specification reference coverage matrix as Markdown")
	serverURL      = flag.String("server", "http://localhost:9090", "URL of the OData service under test")
	version        = flag.String("version", "all", "OData version to test (4.0, 4.01, 4.02, vocabularies, or all)")
	pattern        = flag.String("pattern", "", "Run only suites whose name matches this substring")
	debug          = flag.Bool("debug", false, "Enable debug mode with full HTTP request/response details")
	verbose        = flag.Bool("verbose", false, "Enable verbose mode to show all individual test results")
	timeout        = flag.Int("timeout", 30, "Seconds to wait for the server to become reachable before giving up")
	strict         = flag.Bool("strict", false, "Treat capability-skipped tests as failures (disables capability-aware skipping)")
	format         = flag.String("format", "text", "Output format: "+validFormats)
	outputFile     = flag.String("output", "", "Write the structured report to this file (default: stdout for non-text formats)")
)

type TestSuiteInfo struct {
	Name             string
	Version          string
	Suite            func() *framework.TestSuite
	ConformanceLevel framework.ConformanceLevel
	Feature          string
}

type coverageBand struct {
	version string
	level   framework.ConformanceLevel
}

type preparedSuite struct {
	info          TestSuiteInfo
	suite         *framework.TestSuite
	versionPrefix string
}

func main() {
	flag.Parse()
	if *coverageMatrix {
		if err := writeCoverageMatrix(os.Stdout, registeredTestSuites("all")); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	// Validate --format early so we fail before touching the network.
	switch *format {
	case "text", "junit", "json", "sarif":
	default:
		fmt.Fprintf(os.Stderr, "Error: unknown format %q — valid values are: %s\n", *format, validFormats)
		os.Exit(1)
	}
	if *format == "text" && *outputFile != "" {
		fmt.Fprintln(os.Stderr, "Error: --output requires a non-text format (use --format junit, json, or sarif)")
		os.Exit(1)
	}

	// progressOut is where human-readable output goes.
	// For non-text formats we redirect it to stderr so that stdout (or --output)
	// carries only the structured report without interleaved human text.
	var progressOut io.Writer = os.Stdout
	if *format != "text" && *outputFile == "" {
		progressOut = os.Stderr
	}

	// useColor controls whether ANSI escape codes appear in progress output.
	useColor := isTerminal(progressOut) && os.Getenv("NO_COLOR") == ""

	fmt.Fprintln(progressOut)
	fmt.Fprintln(progressOut, "╔════════════════════════════════════════════════════════╗")
	fmt.Fprintln(progressOut, "║     OData v4 Compliance Test Suite                     ║")
	fmt.Fprintln(progressOut, "╚════════════════════════════════════════════════════════╝")
	fmt.Fprintln(progressOut)
	fmt.Fprintf(progressOut, "Suite Ver:  %s\n", buildVersion)
	fmt.Fprintf(progressOut, "Server URL: %s\n", *serverURL)
	fmt.Fprintf(progressOut, "Version:    %s\n", *version)
	if *format != "text" {
		fmt.Fprintf(progressOut, "Format:     %s\n", *format)
	}
	if *debug {
		fmt.Fprintln(progressOut, "Debug Mode: ENABLED")
	}
	if *verbose {
		fmt.Fprintln(progressOut, "Verbose Mode: ENABLED")
	}
	fmt.Fprintln(progressOut)

	// The suite runs entirely against an externally-provided OData service.
	// Wait for it to become reachable before running any tests.
	if !waitForServer(*serverURL, *timeout, progressOut, useColor) {
		fmt.Fprintf(os.Stderr, "Error: cannot reach OData service at %s after %ds\n", *serverURL, *timeout)
		fmt.Fprintln(os.Stderr, "Start your service and point -server at its root URL.")
		fmt.Fprintln(os.Stderr, "The service must expose the reference data model documented in CONTRACT.md.")
		os.Exit(1)
	}

	// Fetch and parse the service's $metadata to build a capability profile used for
	// intelligent test skipping. Failure is non-fatal: we warn and run all tests.
	var capProfile *framework.CapabilityProfile
	if !*strict {
		if profile, err := fetchCapabilityProfile(*serverURL); err != nil {
			fmt.Fprintf(progressOut, "⚠ WARNING: Could not parse capability profile from $metadata: %v\n", err)
			fmt.Fprintln(progressOut, "  Capability-aware skipping is disabled; all tests will run.")
			fmt.Fprintln(progressOut)
		} else {
			capProfile = profile
		}
	}

	testSuites := registeredTestSuites(*version)

	if len(testSuites) == 0 {
		fmt.Fprintf(progressOut, "No test suites found for version: %s\n", *version)
		os.Exit(1)
	}

	// capabilityRequirements maps a suite name to the capabilities it depends on.
	// If the service declares any of them unsupported (via Capabilities.V1 annotations in
	// $metadata), the suite is skipped rather than run-and-failed.
	// Entity-set requirements use "Products" — the primary fixture for all protocol suites.
	capabilityRequirements := map[string][]framework.RequiredCapability{
		// --- filter ---
		"11.2.5.1_query_filter":                         {framework.Require(framework.CapFilter, "Products")},
		"5.2.1_complex_filter":                          {framework.Require(framework.CapFilter, "Products")},
		"11.3.1_filter_string_functions":                {framework.Require(framework.CapFilter, "Products")},
		"11.3.2_filter_date_functions":                  {framework.Require(framework.CapFilter, "Products")},
		"11.3.3_filter_arithmetic_functions":            {framework.Require(framework.CapFilter, "Products")},
		"11.3.4_filter_type_functions":                  {framework.Require(framework.CapFilter, "Products")},
		"11.3.5_filter_logical_operators":               {framework.Require(framework.CapFilter, "Products")},
		"11.3.6_filter_comparison_operators":            {framework.Require(framework.CapFilter, "Products")},
		"11.3.7_filter_geo_functions":                   {framework.Require(framework.CapFilter, "Products")},
		"11.3.8_filter_expanded_properties":             {framework.Require(framework.CapFilter, "Products"), framework.Require(framework.CapExpand, "Products")},
		"11.3.9_string_function_edge_cases":             {framework.Require(framework.CapFilter, "Products")},
		"11.3.10_filter_single_entity_navigation":       {framework.Require(framework.CapFilter, "Products")},
		"11.2.9_lambda_operators":                       {framework.Require(framework.CapFilter, "Products")},
		"11.2.5.11_query_select_with_navigation_filter": {framework.Require(framework.CapFilter, "Products")},
		// v4.01 filter
		"11.2.5.1_filter_in_operator":     {framework.Require(framework.CapFilter, "Products")},
		"11.5.1.1_filter_divby_operator":  {framework.Require(framework.CapFilter, "Products")},
		"11.5.3.3_filter_matches_pattern": {framework.Require(framework.CapFilter, "Products")},
		// --- sort ---
		"5.2.2_complex_orderby":                 {framework.Require(framework.CapSort, "Products")},
		"11.3.11_orderby_navigation_property":   {framework.Require(framework.CapSort, "Products")},
		"11.2.5.11_orderby_computed_properties": {framework.Require(framework.CapSort, "Products")},
		// --- expand ---
		"11.2.5.6_query_expand":           {framework.Require(framework.CapExpand, "Products")},
		"11.2.5.9_nested_expand_options":  {framework.Require(framework.CapExpand, "Products")},
		"11.2.5.9_nested_expand_advanced": {framework.Require(framework.CapExpand, "Products")},
		// --- count ---
		"11.2.5.5_query_count":   {framework.Require(framework.CapCount, "Products")},
		"11.2.4.2_count_segment": {framework.Require(framework.CapCount, "Products")},
		// --- search ---
		"11.2.4.1_query_search": {framework.Require(framework.CapSearch, "Products")},
		// --- top / skip ---
		"11.2.5.7_query_skiptoken":        {framework.Require(framework.CapSkip, "Products")},
		"11.2.5.12_pagination_edge_cases": {framework.Require(framework.CapTop, "Products"), framework.Require(framework.CapSkip, "Products")},
		// --- insert ---
		"11.4.2_create_entity":                    {framework.Require(framework.CapInsert, "Products")},
		"11.4.2.1_odata_bind":                     {framework.Require(framework.CapInsert, "Products")},
		"11.4.7_deep_insert":                      {framework.Require(framework.CapInsert, "Products")},
		"11.4.6.1_navigation_property_operations": {framework.Require(framework.CapInsert, "Products")},
		// --- update ---
		"11.4.3_update_entity":        {framework.Require(framework.CapUpdate, "Products")},
		"11.4.8_modify_relationships": {framework.Require(framework.CapUpdate, "Products")},
		// --- upsert (insert + update) ---
		"11.4.5_upsert": {framework.Require(framework.CapInsert, "Products"), framework.Require(framework.CapUpdate, "Products")},
		// --- delete ---
		"11.4.4_delete_entity": {framework.Require(framework.CapDelete, "Products")},
		// --- batch ---
		"11.4.9_batch_requests":                 {framework.Require(framework.CapBatch, "")},
		"11.4.9.1_batch_error_handling":         {framework.Require(framework.CapBatch, "")},
		"11.4.9.3_batch_content_id_referencing": {framework.Require(framework.CapBatch, "")},
		"19_json_batch":                         {framework.Require(framework.CapBatch, "")},
		// --- compute (v4.01; gated via SelectSupport.Computeable on entity set) ---
		"11.2.5.8_query_compute": {framework.Require(framework.CapCompute, "Products")},
		// --- returning results (Prefer: return=representation after mutations) ---
		"11.4.12_returning_results": {framework.Require(framework.CapInsert, "Products")},
		// --- null value handling (create + patch with nullable fields) ---
		"11.4.14_null_value_handling": {framework.Require(framework.CapInsert, "Products")},
		// --- data validation (POST with invalid payloads) ---
		"11.4.15_data_validation": {framework.Require(framework.CapInsert, "Products")},
		// --- conditional requests (ETags; all mutations are PATCH) ---
		"11.5.1_conditional_requests": {framework.Require(framework.CapUpdate, "Products")},
		// --- asynchronous processing (POST /Products as setup) ---
		"13.1_asynchronous_processing": {framework.Require(framework.CapInsert, "Products")},
	}

	// conformanceTags maps a suite name to its coverage band and feature area.
	type conformanceTag struct {
		Level   framework.ConformanceLevel
		Feature string
	}
	conformanceTags := map[string]conformanceTag{
		// --- Service Discovery ---
		"1.1_introduction":     {framework.LevelMinimal, "Service Discovery"},
		"2.1_conformance":      {framework.LevelMinimal, "Service Discovery"},
		"9.1_service_document": {framework.LevelMinimal, "Service Discovery"},
		// --- Metadata ---
		"3.1_edmx_element":                   {framework.LevelMinimal, "Metadata"},
		"3.2_dataservices_element":           {framework.LevelMinimal, "Metadata"},
		"3.3_reference_element":              {framework.LevelMinimal, "Metadata"},
		"3.4_include_element":                {framework.LevelMinimal, "Metadata"},
		"3.5_includeannotations_element":     {framework.LevelMinimal, "Metadata"},
		"9.2_metadata_document":              {framework.LevelMinimal, "Metadata"},
		"9.2.1_metadata_reference_integrity": {framework.LevelMinimal, "Metadata"},
		"9.3_annotations_metadata":           {framework.LevelMinimal, "Metadata"},
		"11.2.12_query_schemaversion":        {framework.LevelAdvanced, "Metadata"},
		"9.2_metadata_documents_4_01":        {framework.LevelAdvanced, "Metadata"},
		"10.2_json_control_4_01":             {framework.LevelAdvanced, "Metadata"},
		// --- Data Types ---
		"4.1_nominal_types":                {framework.LevelMinimal, "Data Types"},
		"4.2_structured_types":             {framework.LevelMinimal, "Data Types"},
		"4.3_navigation_properties":        {framework.LevelMinimal, "Data Types"},
		"4.4_primitive_types":              {framework.LevelMinimal, "Data Types"},
		"4.5_builtin_abstract_types":       {framework.LevelMinimal, "Data Types"},
		"4.6_annotations":                  {framework.LevelMinimal, "Data Types"},
		"5.1.1_primitive_data_types":       {framework.LevelMinimal, "Data Types"},
		"5.1.1.1_numeric_edge_cases":       {framework.LevelMinimal, "Data Types"},
		"5.1.1.2_byte_types":               {framework.LevelMinimal, "Data Types"},
		"5.1.1.3_int16_type":               {framework.LevelMinimal, "Data Types"},
		"5.1.1.4_single_type":              {framework.LevelMinimal, "Data Types"},
		"5.1.1.5_numeric_boundary_tests":   {framework.LevelMinimal, "Data Types"},
		"5.1.1.13_primitive_literals_4_01": {framework.LevelMinimal, "Data Types"},
		"5.1.2_nullable_properties":        {framework.LevelMinimal, "Data Types"},
		"5.1.3_collection_properties":      {framework.LevelMinimal, "Data Types"},
		"5.1.4_temporal_data_types":        {framework.LevelMinimal, "Data Types"},
		"5.1.5_guid_type":                  {framework.LevelMinimal, "Data Types"},
		"5.1.6_binary_type":                {framework.LevelMinimal, "Data Types"},
		"5.1.7_date_timeofday_types":       {framework.LevelMinimal, "Data Types"},
		"5.1.8_duration_type":              {framework.LevelMinimal, "Data Types"},
		"5.2_complex_types":                {framework.LevelMinimal, "Data Types"},
		"5.3_enum_types":                   {framework.LevelMinimal, "Data Types"},
		"5.3_enum_metadata_members":        {framework.LevelMinimal, "Data Types"},
		"5.4_type_definitions":             {framework.LevelMinimal, "Data Types"},
		// --- HTTP Protocol ---
		"6.1_extensibility":                             {framework.LevelMinimal, "HTTP Protocol"},
		"7.1.1_unicode_strings":                         {framework.LevelMinimal, "HTTP Protocol"},
		"8.1.1_header_content_type":                     {framework.LevelMinimal, "HTTP Protocol"},
		"8.1.2_request_headers":                         {framework.LevelMinimal, "HTTP Protocol"},
		"8.1.3_response_headers":                        {framework.LevelMinimal, "HTTP Protocol"},
		"8.1-8.3_header_preference_surface":             {framework.LevelIntermediate, "HTTP Protocol"},
		"8.1.5_response_status_codes":                   {framework.LevelMinimal, "HTTP Protocol"},
		"8.1.6_invalid_query_parameters":                {framework.LevelMinimal, "HTTP Protocol"},
		"8.1.7_method_not_allowed":                      {framework.LevelMinimal, "HTTP Protocol"},
		"8.2.1_cache_control_header":                    {framework.LevelMinimal, "HTTP Protocol"},
		"8.2.2_header_if_match":                         {framework.LevelMinimal, "HTTP Protocol"},
		"8.2.3_header_odata_entityid":                   {framework.LevelMinimal, "HTTP Protocol"},
		"8.2.4_header_content_id":                       {framework.LevelMinimal, "HTTP Protocol"},
		"8.2.5_header_location":                         {framework.LevelMinimal, "HTTP Protocol"},
		"8.2.6_header_odata_version":                    {framework.LevelMinimal, "HTTP Protocol"},
		"8.2.6_header_isolation":                        {framework.LevelMinimal, "HTTP Protocol"},
		"8.2.7_header_accept":                           {framework.LevelMinimal, "HTTP Protocol"},
		"8.3.8_header_vary":                             {framework.LevelMinimal, "HTTP Protocol"},
		"8.2.8_header_prefer":                           {framework.LevelMinimal, "HTTP Protocol"},
		"8.2.8.1_preference_allow_entityreferences":     {framework.LevelIntermediate, "HTTP Protocol"},
		"8.2.8.4_preference_include_annotations":        {framework.LevelIntermediate, "HTTP Protocol"},
		"8.2.8.6_preference_omit_values":                {framework.LevelAdvanced, "HTTP Protocol"},
		"8.2.8.10_preference_wait":                      {framework.LevelAdvanced, "HTTP Protocol"},
		"8.2.9_header_maxversion":                       {framework.LevelMinimal, "HTTP Protocol"},
		"8.3_error_responses":                           {framework.LevelMinimal, "HTTP Protocol"},
		"8.3.1_header_async_result":                     {framework.LevelAdvanced, "HTTP Protocol"},
		"8.4_error_response_consistency":                {framework.LevelMinimal, "HTTP Protocol"},
		"11.2.17_case_sensitivity":                      {framework.LevelMinimal, "HTTP Protocol"},
		"11.2.17_case_insensitive_system_query_options": {framework.LevelMinimal, "HTTP Protocol"},
		// --- JSON Format ---
		"10.1_json_format":       {framework.LevelMinimal, "JSON Format"},
		"10.2_odata_annotations": {framework.LevelMinimal, "JSON Format"},
		"11.2.6_query_format":    {framework.LevelMinimal, "JSON Format"},
		"11.2.7_metadata_levels": {framework.LevelIntermediate, "JSON Format"},
		// --- Entity Read ---
		"11.1_resource_path":            {framework.LevelMinimal, "Entity Read"},
		"11.2.1_addressing_entities":    {framework.LevelMinimal, "Entity Read"},
		"11.2.1_crossjoin":              {framework.LevelAdvanced, "Advanced Querying"},
		"11.2.1_key_as_segments":        {framework.LevelMinimal, "Entity Read"},
		"11.2.1_additional_paths_4_01":  {framework.LevelAdvanced, "Resource Paths"},
		"4.1_entity_identity":           {framework.LevelMinimal, "Entity Read"},
		"11.2.2_canonical_url":          {framework.LevelMinimal, "Entity Read"},
		"11.2.3_property_access":        {framework.LevelMinimal, "Entity Read"},
		"11.2.4_collection_operations":  {framework.LevelMinimal, "Entity Read"},
		"11.2.10_addressing_operations": {framework.LevelIntermediate, "Entity Read"},
		"11.2.11_property_value":        {framework.LevelMinimal, "Entity Read"},
		"11.2.12_stream_properties":     {framework.LevelMinimal, "Entity Read"},
		"11.2.13_type_casting":          {framework.LevelMinimal, "Entity Read"},
		"11.2.14_url_encoding":          {framework.LevelMinimal, "Entity Read"},
		"11.2.15_entity_references":     {framework.LevelIntermediate, "Entity Read"},
		"11.2.16_singleton_operations":  {framework.LevelMinimal, "Entity Read"},
		"11.4.1_requesting_entities":    {framework.LevelMinimal, "Entity Read"},
		"11.4.11_head_requests":         {framework.LevelMinimal, "HTTP Protocol"},
		// --- Filtering ---
		"11.2.5.1_query_filter":                         {framework.LevelIntermediate, "Filtering"},
		"5.2.1_complex_filter":                          {framework.LevelIntermediate, "Filtering"},
		"11.3.1_filter_string_functions":                {framework.LevelIntermediate, "Filtering"},
		"11.3.2_filter_date_functions":                  {framework.LevelIntermediate, "Filtering"},
		"11.3.3_filter_arithmetic_functions":            {framework.LevelIntermediate, "Filtering"},
		"11.3.4_filter_type_functions":                  {framework.LevelIntermediate, "Filtering"},
		"11.3.5_filter_logical_operators":               {framework.LevelIntermediate, "Filtering"},
		"11.3.6_filter_comparison_operators":            {framework.LevelIntermediate, "Filtering"},
		"11.3.7_filter_geo_functions":                   {framework.LevelAdvanced, "Filtering"},
		"11.3.8_filter_expanded_properties":             {framework.LevelAdvanced, "Filtering"},
		"11.3.9_string_function_edge_cases":             {framework.LevelIntermediate, "Filtering"},
		"11.3.10_filter_single_entity_navigation":       {framework.LevelIntermediate, "Filtering"},
		"11.2.9_lambda_operators":                       {framework.LevelAdvanced, "Filtering"},
		"11.2.5.11_query_select_with_navigation_filter": {framework.LevelAdvanced, "Filtering"},
		"11.2.5.1_filter_in_operator":                   {framework.LevelIntermediate, "Filtering"},
		"11.5.1.1_filter_divby_operator":                {framework.LevelIntermediate, "Filtering"},
		"11.5.3.3_filter_matches_pattern":               {framework.LevelIntermediate, "Filtering"},
		// --- Sorting ---
		"11.2.5.2_query_select_orderby":         {framework.LevelIntermediate, "Sorting"},
		"5.2.2_complex_orderby":                 {framework.LevelIntermediate, "Sorting"},
		"11.3.11_orderby_navigation_property":   {framework.LevelAdvanced, "Sorting"},
		"11.2.5.11_orderby_computed_properties": {framework.LevelAdvanced, "Sorting"},
		// --- Paging ---
		"11.2.5.3_query_top_skip":         {framework.LevelIntermediate, "Paging"},
		"11.2.5.7_query_skiptoken":        {framework.LevelIntermediate, "Paging"},
		"11.2.5.12_pagination_edge_cases": {framework.LevelIntermediate, "Paging"},
		// --- Counting ---
		"11.2.5.5_query_count":   {framework.LevelIntermediate, "Counting"},
		"11.2.4.2_count_segment": {framework.LevelIntermediate, "Counting"},
		// --- Searching ---
		"11.2.4.1_query_search": {framework.LevelAdvanced, "Searching"},
		// --- Expanding ---
		"11.2.5.6_query_expand":            {framework.LevelAdvanced, "Expanding"},
		"11.2.5.9_nested_expand_options":   {framework.LevelAdvanced, "Expanding"},
		"11.2.5.9_nested_expand_advanced":  {framework.LevelAdvanced, "Expanding"},
		"11.2.5.14_wildcard_select_expand": {framework.LevelAdvanced, "Expanding"},
		// --- Data Modification ---
		"11.4.2_create_entity":                    {framework.LevelIntermediate, "Data Modification"},
		"11.4.2.1_odata_bind":                     {framework.LevelIntermediate, "Data Modification"},
		"11.4.3_update_entity":                    {framework.LevelIntermediate, "Data Modification"},
		"11.4.4_delete_entity":                    {framework.LevelIntermediate, "Data Modification"},
		"11.4.5_upsert":                           {framework.LevelAdvanced, "Data Modification"},
		"11.4.6_relationships":                    {framework.LevelIntermediate, "Data Modification"},
		"11.4.6.1_navigation_property_operations": {framework.LevelIntermediate, "Data Modification"},
		"11.4.7_deep_insert":                      {framework.LevelAdvanced, "Data Modification"},
		"11.4.8_modify_relationships":             {framework.LevelIntermediate, "Data Modification"},
		"11.4.12_returning_results":               {framework.LevelIntermediate, "Data Modification"},
		"11.4.14_null_value_handling":             {framework.LevelIntermediate, "Data Modification"},
		"11.4.15_data_validation":                 {framework.LevelIntermediate, "Data Modification"},
		// --- Batch ---
		"11.4.9_batch_requests":                 {framework.LevelAdvanced, "Batch"},
		"11.4.9.1_batch_error_handling":         {framework.LevelAdvanced, "Batch"},
		"11.4.9.3_batch_content_id_referencing": {framework.LevelAdvanced, "Batch"},
		"19_json_batch":                         {framework.LevelAdvanced, "Batch"},
		// --- Advanced Querying ---
		"5.2_custom_query_options":                {framework.LevelMinimal, "HTTP Protocol"},
		"11.2.5.4_query_apply":                    {framework.LevelAdvanced, "Advanced Querying"},
		"11.2.5.4.1_advanced_apply":               {framework.LevelAdvanced, "Advanced Querying"},
		"11.2.5.4.2_apply_transformation_catalog": {framework.LevelAdvanced, "Advanced Querying"},
		"11.2.5.4.3_apply_rollup":                 {framework.LevelAdvanced, "Advanced Querying"},
		"11.2.5.8_parameter_aliases":              {framework.LevelIntermediate, "Advanced Querying"},
		"11.2.5.8_query_compute":                  {framework.LevelAdvanced, "Advanced Querying"},
		"11.2.5.10_query_option_combinations":     {framework.LevelIntermediate, "Advanced Querying"},
		"11.2.5.13_query_index":                   {framework.LevelAdvanced, "Advanced Querying"},
		"13.2_intermediate_deltas_4_01":           {framework.LevelIntermediate, "Advanced Querying"},
		"13.2_advanced_deltas_4_01":               {framework.LevelAdvanced, "Advanced Querying"},
		"11.2.8_delta_links":                      {framework.LevelAdvanced, "Advanced Querying"},
		// --- Operations (Functions & Actions) ---
		"12.1_operations":                    {framework.LevelAdvanced, "Operations"},
		"12.2_function_action_overloading":   {framework.LevelAdvanced, "Operations"},
		"11.4.13_action_function_parameters": {framework.LevelAdvanced, "Operations"},
		// --- Concurrency ---
		"11.5.1_conditional_requests": {framework.LevelAdvanced, "Concurrency"},
		// --- Async ---
		"11.4.10_asynchronous_requests": {framework.LevelAdvanced, "Async"},
		"13.1_asynchronous_processing":  {framework.LevelAdvanced, "Async"},
		// --- Annotations ---
		"11.6_annotations":            {framework.LevelAdvanced, "Annotations"},
		"14.1_vocabulary_annotations": {framework.LevelAdvanced, "Annotations"},
		// --- Vocabularies ---
		"vocab_core_computed":               {framework.LevelAdvanced, "Vocabularies"},
		"vocab_core_immutable":              {framework.LevelAdvanced, "Vocabularies"},
		"vocab_core_description":            {framework.LevelMinimal, "Vocabularies"},
		"vocab_capabilities_insert":         {framework.LevelIntermediate, "Vocabularies"},
		"vocab_capabilities_update":         {framework.LevelIntermediate, "Vocabularies"},
		"vocab_capabilities_delete":         {framework.LevelIntermediate, "Vocabularies"},
		"vocab_capabilities_filter":         {framework.LevelIntermediate, "Vocabularies"},
		"vocab_capabilities_sort":           {framework.LevelIntermediate, "Vocabularies"},
		"vocab_capabilities_expand":         {framework.LevelIntermediate, "Vocabularies"},
		"vocab_capabilities_count":          {framework.LevelIntermediate, "Vocabularies"},
		"vocab_capabilities_select_support": {framework.LevelIntermediate, "Vocabularies"},
		"vocab_core_permissions":            {framework.LevelAdvanced, "Vocabularies"},
		"vocab_core_operation_available":    {framework.LevelAdvanced, "Vocabularies"},
	}

	// capabilityRequirements and conformanceTags are keyed by suite name as a
	// separate map, not declared alongside each suite's own constructor, so a
	// typo'd or stale key silently no-ops (map miss) instead of failing loudly
	// — a suite that should have been capability-gated would instead run
	// unconditionally, or one that should carry a coverage-band tag would
	// silently be excluded from the coverage report. Validate both maps
	// reference only suite names that actually exist. The registry is built
	// for the selected version, so cross-version keys can only be checked when
	// all versions are registered.
	if *version == "all" {
		suiteNames := make(map[string]bool, len(testSuites))
		for _, suiteInfo := range testSuites {
			suiteNames[suiteInfo.Name] = true
		}
		var unknown []string
		for name := range capabilityRequirements {
			if !suiteNames[name] {
				unknown = append(unknown, fmt.Sprintf("capabilityRequirements[%q]", name))
			}
		}
		for name := range conformanceTags {
			if !suiteNames[name] {
				unknown = append(unknown, fmt.Sprintf("conformanceTags[%q]", name))
			}
		}
		if len(unknown) > 0 {
			sort.Strings(unknown)
			fmt.Fprintln(os.Stderr, "internal error: the following entries reference a suite name that isn't registered in testSuites (typo, renamed, or removed suite?):")
			for _, u := range unknown {
				fmt.Fprintf(os.Stderr, "  - %s\n", u)
			}
			os.Exit(1)
		}
	}

	// Prepare suites (apply pattern filter) so we can compute totals for concise progress output
	var suitesToRun []preparedSuite
	totalPlannedTests := 0
	registeredBands := map[coverageBand]int{}

	for _, suiteInfo := range testSuites {
		if tag, ok := conformanceTags[suiteInfo.Name]; ok {
			suiteInfo.ConformanceLevel = tag.Level
			suiteInfo.Feature = tag.Feature
		}
		if suiteInfo.ConformanceLevel != framework.LevelUnspecified {
			registeredBands[coverageBand{suiteInfo.Version, suiteInfo.ConformanceLevel}]++
		}
		if *pattern != "" && !strings.Contains(suiteInfo.Name, *pattern) {
			continue
		}

		suite := suiteInfo.Suite()
		suite.ServerURL = *serverURL
		suite.Debug = *debug
		suite.Verbose = *verbose
		suite.Quiet = !*verbose
		suite.Out = progressOut
		suite.Capabilities = capProfile
		suite.Strict = *strict
		if reqs, ok := capabilityRequirements[suiteInfo.Name]; ok {
			suite.RequiredCapabilities = reqs
		}

		versionPrefix := "V4"
		if suiteInfo.Version == "4.01" || suiteInfo.Version == "4.02" {
			versionPrefix = "V" + suiteInfo.Version
		}

		totalPlannedTests += len(suite.Tests)

		suitesToRun = append(suitesToRun, preparedSuite{
			info:          suiteInfo,
			suite:         suite,
			versionPrefix: versionPrefix,
		})
	}

	if len(suitesToRun) == 0 {
		fmt.Fprintln(progressOut, "No test suites matched the provided pattern.")
		os.Exit(1)
	}

	// Run tests
	fmt.Fprintln(progressOut, "═════════════════════════════════════════════════════════")
	fmt.Fprintln(progressOut)

	totalSuites := len(suitesToRun)
	passedSuites := 0
	fullySkippedSuites := 0
	totalTests := 0
	passedTests := 0
	failedTests := 0
	skippedTests := 0

	// Collect all failed tests for final summary
	type FailedTestInfo struct {
		SuiteName string
		TestName  string
		Error     string
	}
	var allFailedTests []FailedTestInfo

	if !*verbose {
		fmt.Fprintf(progressOut, "Running %d suites (%d total tests)\n", totalSuites, totalPlannedTests)
		fmt.Fprintln(progressOut)
	}

	for idx, prepared := range suitesToRun {
		suite := prepared.suite

		if *verbose {
			fmt.Fprintln(progressOut, ansi("0;34", fmt.Sprintf("Running: [%s] %s", prepared.versionPrefix, prepared.info.Name), useColor))
			fmt.Fprintln(progressOut, "─────────────────────────────────────────────────────────")
		}

		err := suite.Run()

		totalTests += suite.Results.Total
		passedTests += suite.Results.Passed
		failedTests += suite.Results.Failed
		skippedTests += suite.Results.Skipped

		// Collect failed tests from this suite
		for _, detail := range suite.Results.Details {
			if detail.Status == framework.StatusFail {
				allFailedTests = append(allFailedTests, FailedTestInfo{
					SuiteName: prepared.info.Name,
					TestName:  detail.Name,
					Error:     detail.Error,
				})
			}
		}

		if err == nil {
			passedSuites++
		}
		if suite.Results.AllSkipped() {
			fullySkippedSuites++
		}

		if *verbose {
			fmt.Fprintln(progressOut)
		} else {
			progressLine := fmt.Sprintf(
				"Progress: suites %d/%d | tests %d/%d | passed %d | failed %d | skipped %d",
				idx+1, totalSuites, totalTests, totalPlannedTests, passedTests, failedTests, skippedTests,
			)
			fmt.Fprintf(progressOut, "\r%-80s", progressLine)
		}
	}

	if !*verbose {
		fmt.Fprintln(progressOut)
		fmt.Fprintln(progressOut)
	}

	// Print overall summary
	fmt.Fprintln(progressOut, "═════════════════════════════════════════════════════════")
	fmt.Fprintln(progressOut)
	fmt.Fprintln(progressOut, "╔════════════════════════════════════════════════════════╗")
	fmt.Fprintln(progressOut, "║                  OVERALL SUMMARY                       ║")
	fmt.Fprintln(progressOut, "╚════════════════════════════════════════════════════════╝")
	fmt.Fprintln(progressOut)
	fmt.Fprintf(progressOut, "Test Scripts: %d/%d passed (%.0f%%)\n", passedSuites, totalSuites,
		float64(passedSuites)/float64(totalSuites)*100)
	if fullySkippedSuites > 0 {
		fmt.Fprintf(progressOut, "  (%d of the passed suites executed zero tests — fully skipped, see below)\n", fullySkippedSuites)
	}
	fmt.Fprintln(progressOut, "Individual Tests:")
	fmt.Fprintf(progressOut, "  - Total: %d\n", totalTests)
	fmt.Fprintf(progressOut, "  - Passing: %d\n", passedTests)
	fmt.Fprintf(progressOut, "  - Failing: %d\n", failedTests)
	fmt.Fprintf(progressOut, "  - Skipped: %d\n", skippedTests)
	if totalTests > 0 {
		fmt.Fprintf(progressOut, "  - Pass Rate: %.0f%%\n", float64(passedTests)/float64(totalTests)*100)
	}
	fmt.Fprintln(progressOut)

	// Print list of failed tests if any
	if len(allFailedTests) > 0 {
		fmt.Fprintln(progressOut, "Failed Tests:")
		for _, failed := range allFailedTests {
			fmt.Fprintf(progressOut, "  ✗ [%s] %s\n", failed.SuiteName, failed.TestName)
			if failed.Error != "" {
				fmt.Fprintf(progressOut, "    Error: %s\n", failed.Error)
			}
		}
		fmt.Fprintln(progressOut)
	}

	// Coverage-band reporting
	//
	// Group suites by (version, feature) and (version, level) to compute the
	// per-feature matrix and the highest fully completed coverage band per version.
	type featureKey struct {
		version string
		feature string
	}
	type featureStats struct {
		level   framework.ConformanceLevel
		passed  int
		failed  int
		skipped int
	}
	featureMap := map[featureKey]*featureStats{}

	type levelStats struct {
		failed  int
		skipped int
		total   int
	}
	// levelMap[version][level] → stats
	levelMap := map[string]map[framework.ConformanceLevel]*levelStats{}

	for _, ps := range suitesToRun {
		if ps.info.ConformanceLevel == framework.LevelUnspecified {
			continue
		}
		ver := ps.info.Version
		feat := ps.info.Feature
		lvl := ps.info.ConformanceLevel
		res := ps.suite.Results

		fk := featureKey{ver, feat}
		if featureMap[fk] == nil {
			featureMap[fk] = &featureStats{level: lvl}
		}
		fs := featureMap[fk]
		fs.passed += res.Passed
		fs.failed += res.Failed
		fs.skipped += res.Skipped
		// level reflects the highest (most restrictive) suite in the feature group
		if lvl > fs.level {
			fs.level = lvl
		}

		if levelMap[ver] == nil {
			levelMap[ver] = map[framework.ConformanceLevel]*levelStats{}
		}
		if levelMap[ver][lvl] == nil {
			levelMap[ver][lvl] = &levelStats{}
		}
		ls := levelMap[ver][lvl]
		ls.total++
		if res.Failed > 0 {
			ls.failed++
		} else if res.Skipped > 0 {
			ls.skipped++
		}
	}

	// Determine the highest fully completed coverage band per version (cumulative).
	conformanceByVersion := map[string]framework.ConformanceLevel{}
	protocolVersions := []string{"4.0", "4.01", "4.02"}
	for index, ver := range protocolVersions {
		lvls := levelMap[ver]
		highest := framework.LevelUnspecified
		for _, lvl := range []framework.ConformanceLevel{
			framework.LevelMinimal,
			framework.LevelIntermediate,
			framework.LevelAdvanced,
		} {
			ls, ok := lvls[lvl]
			if !ok || ls.total == 0 {
				// A cumulative conformance claim cannot jump over a level that
				// was not exercised (for example in a pattern-filtered run).
				break
			}
			if ls.total != registeredBands[coverageBand{ver, lvl}] || ls.failed > 0 || ls.skipped > 0 {
				break
			}
			// The previously computed band already includes its own prerequisites.
			if index > 0 && conformanceByVersion[protocolVersions[index-1]] < lvl {
				break
			}
			highest = lvl
		}
		conformanceByVersion[ver] = highest
	}

	if levelMap["4.0"] != nil || levelMap["4.01"] != nil || levelMap["4.02"] != nil {
		fmt.Fprintln(progressOut, "╔════════════════════════════════════════════════════════╗")
		fmt.Fprintln(progressOut, "║              SUITE COVERAGE BAND REPORT                ║")
		fmt.Fprintln(progressOut, "╚════════════════════════════════════════════════════════╝")
		fmt.Fprintln(progressOut)

		for _, ver := range protocolVersions {
			if _, ok := levelMap[ver]; !ok {
				continue
			}
			highest := conformanceByVersion[ver]
			versionLabel := "OData " + ver
			for _, lvl := range []framework.ConformanceLevel{
				framework.LevelMinimal,
				framework.LevelIntermediate,
				framework.LevelAdvanced,
			} {
				ls := levelMap[ver][lvl]
				if ls == nil || ls.total == 0 {
					continue
				}
				var icon, status string
				successfulSuites := ls.total - ls.failed - ls.skipped
				switch {
				case ls.failed > 0:
					icon = ansi("0;31", "✗", useColor)
					status = "Failures"
				case ls.skipped > 0 || ls.total != registeredBands[coverageBand{ver, lvl}]:
					icon = ansi("0;33", "⊘", useColor)
					status = "Incomplete"
				default:
					icon = ansi("0;32", "✓", useColor)
					status = "Complete"
				}
				fmt.Fprintf(progressOut, "  %s [%s] %s: %s (%d/%d suites)\n",
					icon, versionLabel, lvl.String(),
					status, successfulSuites, registeredBands[coverageBand{ver, lvl}])
			}
			if highest != framework.LevelUnspecified {
				fmt.Fprintf(progressOut, "  → Highest fully completed coverage band: %s\n", ansi("0;32", versionLabel+" "+highest.String(), useColor))
			} else {
				fmt.Fprintf(progressOut, "  → Highest fully completed coverage band: %s\n", ansi("0;31", "None", useColor))
			}
			fmt.Fprintln(progressOut)
		}
	}

	if *verbose && len(featureMap) > 0 {
		fmt.Fprintln(progressOut, "Per-Feature Matrix:")
		fmt.Fprintf(progressOut, "  %-32s %-14s  %6s  %6s  %6s  %s\n",
			"Feature", "Level", "Passed", "Failed", "Skipped", "Status")
		fmt.Fprintln(progressOut, "  "+strings.Repeat("─", 80))

		// Collect and sort feature keys for stable output.
		type featureRow struct {
			key  featureKey
			stat *featureStats
		}
		var rows []featureRow
		for k, v := range featureMap {
			rows = append(rows, featureRow{k, v})
		}
		// Sort by version, then level, then feature name.
		for i := 0; i < len(rows); i++ {
			for j := i + 1; j < len(rows); j++ {
				a, b := rows[i], rows[j]
				if a.key.version > b.key.version ||
					(a.key.version == b.key.version && a.stat.level > b.stat.level) ||
					(a.key.version == b.key.version && a.stat.level == b.stat.level && a.key.feature > b.key.feature) {
					rows[i], rows[j] = rows[j], rows[i]
				}
			}
		}

		for _, row := range rows {
			fs := row.stat
			var status string
			if fs.failed > 0 {
				status = ansi("0;31", "✗ FAIL", useColor)
			} else if fs.passed > 0 {
				status = ansi("0;32", "✓ PASS", useColor)
			} else {
				status = ansi("0;33", "⊘ SKIP", useColor)
			}
			fmt.Fprintf(progressOut, "  %-32s %-14s  %6d  %6d  %6d  %s [%s]\n",
				row.key.feature, fs.level.String(),
				fs.passed, fs.failed, fs.skipped,
				status, row.key.version)
		}
		fmt.Fprintln(progressOut)
	}

	// Clean exit with proper status code
	var exitCode int
	if passedSuites == totalSuites {
		if fullySkippedSuites > 0 {
			fmt.Fprintln(progressOut, ansi("0;33", fmt.Sprintf("✓ ALL TESTS PASSED (%d suite(s) fully skipped — no assertions executed for those, see above)", fullySkippedSuites), useColor))
		} else {
			fmt.Fprintln(progressOut, ansi("0;32", "✓ ALL TESTS PASSED", useColor))
		}
		fmt.Fprintln(progressOut)
		exitCode = 0
	} else {
		fmt.Fprintln(progressOut, ansi("0;31", "✗ SOME TESTS FAILED", useColor))
		fmt.Fprintln(progressOut)
		exitCode = 1
	}

	// Build structured report and write it when a non-text format is requested.
	if *format != "text" {
		report := buildRunReport(buildVersion, *serverURL, passedSuites, fullySkippedSuites, totalSuites,
			passedTests, failedTests, skippedTests, totalTests, suitesToRun)

		reportDest, closeFile, err := openReportDest(*outputFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: cannot open output file %q: %v\n", *outputFile, err)
			os.Exit(1)
		}

		var writeErr error
		switch *format {
		case "junit":
			writeErr = report.WriteJUnit(reportDest)
		case "json":
			writeErr = report.WriteJSON(reportDest)
		case "sarif":
			writeErr = report.WriteSARIF(reportDest)
		}
		closeFile()
		if writeErr != nil {
			fmt.Fprintf(os.Stderr, "Error writing %s report: %v\n", *format, writeErr)
			os.Exit(1)
		}
	}

	os.Exit(exitCode)
}

// buildRunReport assembles a RunReport from the completed suite run.
func buildRunReport(
	toolVersion, serverURL string,
	passedSuites, fullySkippedSuites, totalSuites, passedTests, failedTests, skippedTests, totalTests int,
	suitesToRun []preparedSuite,
) *framework.RunReport {
	suites := make([]framework.SuiteRunResult, 0, len(suitesToRun))
	for _, ps := range suitesToRun {
		lvl := ""
		if ps.info.ConformanceLevel != framework.LevelUnspecified {
			lvl = ps.info.ConformanceLevel.String()
		}
		suites = append(suites, framework.SuiteRunResult{
			Name:             ps.info.Name,
			Version:          ps.info.Version,
			ConformanceLevel: lvl,
			Feature:          ps.info.Feature,
			Results:          ps.suite.Results,
		})
	}
	return &framework.RunReport{
		ToolVersion:        toolVersion,
		ServerURL:          serverURL,
		TotalSuites:        totalSuites,
		PassedSuites:       passedSuites,
		FullySkippedSuites: fullySkippedSuites,
		TotalTests:         totalTests,
		PassedTests:        passedTests,
		FailedTests:        failedTests,
		SkippedTests:       skippedTests,
		Suites:             suites,
	}
}

// openReportDest returns a writer for the report output.
// If path is empty it returns os.Stdout and a no-op closer.
func openReportDest(path string) (io.Writer, func(), error) {
	if path == "" {
		return os.Stdout, func() {}, nil
	}
	f, err := os.Create(path)
	if err != nil {
		return nil, nil, err
	}
	return f, func() { _ = f.Close() }, nil
}

// waitForServer polls the service root until it responds with HTTP 200 or the
// timeout (in seconds) elapses. It returns true once the server is reachable.
func waitForServer(serverURL string, timeoutSeconds int, out io.Writer, useColor bool) bool {
	fmt.Fprintf(out, "Waiting for OData service at %s ...\n", serverURL)
	for i := 0; i < timeoutSeconds; i++ {
		if checkServerConnectivity(serverURL) {
			fmt.Fprintln(out, ansi("0;32", "✓ Service is reachable!", useColor))
			fmt.Fprintln(out)
			return true
		}
		time.Sleep(1 * time.Second)
	}
	return false
}

// fetchCapabilityProfile fetches $metadata from the service and parses it into a
// CapabilityProfile. Returns an error if the document cannot be retrieved or parsed.
func fetchCapabilityProfile(serverURL string) (*framework.CapabilityProfile, error) {
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Get(serverURL + "/$metadata")
	if err != nil {
		return nil, fmt.Errorf("GET /$metadata: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET /$metadata returned status %d", resp.StatusCode)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading $metadata body: %w", err)
	}
	return framework.ParseCapabilityProfile(body)
}

// checkServerConnectivity returns true if the service root responds with 200.
func checkServerConnectivity(serverURL string) bool {
	resp, err := framework.NewTestSuite("", "", "").Client.Get(serverURL + "/")
	if err != nil {
		return false
	}
	//nolint:errcheck
	defer func() { _ = resp.Body.Close() }()
	return resp.StatusCode == 200
}

// isTerminal reports whether w is a file descriptor connected to a terminal.
func isTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	fi, err := f.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}

// ansi wraps text in an ANSI color escape sequence when enabled is true.
func ansi(code, text string, enabled bool) string {
	if !enabled {
		return text
	}
	return "\033[" + code + "m" + text + "\033[0m"
}
