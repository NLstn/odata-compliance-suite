# Maintaining spec coverage

The [generated matrix](../SPEC_COVERAGE.md) combines the real runner registry,
a pinned OASIS heading catalog, and the reviewed requirement ledger in
`reviews.json`. It includes Protocol, URL Conventions, JSON Format and CSDL
for 4.0, 4.01 and 4.02. The 4.02 edition is Committee Specification 01.
Aggregation extensions and vocabularies have separate versions and are listed
outside the core inventory. Their links still need a separate catalog audit.

## Workflow: start at the beginning

1. Proceed through 4.0 Protocol in section order, then URL Conventions, CSDL
   and JSON Format. Repeat for 4.01 and 4.02, explicitly reviewing additions
   and changed behavior. Cross-references are useful; they do not automatically
   credit a different edition.
2. Read the actual section. Split its service obligations into individual
   behaviors, distinguish mandatory/conditional requirements from recommended
   and optional behavior, and mark sections without standalone service
   requirements. Do not treat examples or client-only text as obligations.
3. Inspect existing cases, fixtures and assertions before adding tests.
   Record exact case IDs, not just suite names. A passing status-only
   assertion may miss incorrect behavior. Use the ledger statuses:
   **no standalone obligation**, **partial**, **gap**, or **covered** (only
   when all the described requirement's applicable cases have evidence).
   These statuses describe test evidence, not the result of a server run.
4. Add or correct black-box tests with deterministic fixtures and a
   spec-derived oracle. Include valid, negative and persisted-state cases as
   applicable. If a capability is optional, test advertised support or the
   permitted unsupported response; do not hide mandatory failures.
5. Run the tests on the applicable protocol versions. Fix confirmed server
   violations in go-odata, pin the companion candidate suite in its CI, and
   require the database matrix to pass. Do not loosen a correct assertion
   just to get green.

The ledger records the reviewed coverage and remaining gaps. Unreviewed
sections are not necessarily unimplemented. A primary reference is navigation
only: a suite may exercise multiple requirements in neighboring documents or
sections. Use exact case IDs to record evidence.

Versioned suites send their edition as the default OData-MaxVersion on
requests, including continuation requests, unless a test explicitly overrides
it. Negotiation suites leave this header unset by default so they can test
the absence of a maximum version. Vocabulary tests retain their existing
negotiation behavior. The maximum is a response cap, not proof that the server
selected that edition; assertions about version-specific wire behavior should
also verify the actual response version.

## Regeneration

When adding or changing tests or the ledger, regenerate the Markdown using
`go run . --coverage-matrix > SPEC_COVERAGE.md`. Unit tests fail when a core
suite reference is not pinned to an actual same-edition section, a reviewed
section or cited test ID does not exist, or the committed report drifts. No
server, network, or external dependencies are needed for report generation.

The JSON catalog contains numbered headings and heading IDs only, obtained
from the pinned OASIS documents listed in it. The sources are linked in the
matrix. To refresh after an intentional edition change, update the URLs in
`scripts/update-spec-catalog.py`, run the script with Python 3 (network access
to OASIS required), review the catalog diff, and regenerate. Never refresh
against a moving draft without reviewing applicability. The catalog is not a
copy of normative requirement text.

## Mapping and duplicate tests

The rendered matrix is intentionally section-to-case only. A case may be
evidence for several sections, but it runs only once. Detailed review notes
stay in the ledger source. An initial mapping is inherited from a suite's
reference and is not yet a verified assertion mapping.

During review, compare the actual request, headers, fixture, expected result,
and capability guard before consolidating duplicates. Preserve stronger
assertions and meaningful differences between versions. For the opening
Protocol review, redundant discovery checks in the introduction/conformance
suites were consolidated into the existing service and metadata document
suites. Retain the distinct default-format smoke and explicit Accept tests.
