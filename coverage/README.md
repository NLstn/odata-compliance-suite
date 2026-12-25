# Maintaining spec coverage

The [generated matrix](../SPEC_COVERAGE.md) is a navigation aid for standards
work, separate from runtime results and the suite coverage bands. Its input is
the real runner registry and pinned OASIS document headings, not a second list
of test names. It includes Protocol, URL Conventions, JSON Format and CSDL for
4.0, 4.01 and 4.02; aggregation extensions, vocabularies and other documents
are not in this initial heading catalog and their registered tests are listed
separately. The 4.02 edition is Committee Specification 01.

## From heading to requirement

1. Start with a priority behavior (data integrity, version negotiation,
   filtering, paging, batch atomicity, interoperability). Use the matrix to
   find the appropriate sections, including those with no direct reference.
2. Read the actual edition and identify individual service obligations,
   distinguishing unconditional MUSTs, conditional requirements, SHOULDs, and
   optional capabilities. Do not treat informative or client-only text as a
   service obligation. Compare the three editions independently; not every
   difference requires a separate implementation.
3. Inspect the existing assertions, test fixtures and capability checks.
   Record the exact case that is tested and any remaining gap. A passing test
   that only checks an HTTP status is not proof of correct semantics.
4. Add or correct black-box tests with deterministic fixtures and a
   spec-derived oracle. Check valid cases, negative cases and persisted state
   for rejected writes. Only skip optional features when the relevant
   capability is absent; do not hide mandatory failures.
5. Run the tests against the reference service for the applicable versions.
   Fix a confirmed server violation in go-odata, pin the companion candidate
   suite in its CI, and require the database matrix to pass. Do not get green
   by loosening a correct assertion.

For example, the open payload-version issue (#80) already has create,
invalid/repeated-version, async rejection and batch inheritance tests in
the registry. Review their assertions rather than duplicating them. Check
4.02 request-payload versioning and version inheritance separately: it has
a protocol negotiation suite and JSON batch tests, but no dedicated
positive/negative payload-version validation in the 4.02 registry.

The first-pass matrix intentionally does **not** assign a normative coverage
percentage or mark sections fully tested. Direct links are verified against
the heading inventory, not against each normative sentence. Candidate anchors
are never counted as resolved. Tests linked to a different edition require
review, not automatic inheritance. A future requirement-level inventory may
add explicit reviewed test IDs and applicability after the assertions have
been examined.

## Regeneration

When adding or changing tests, regenerate the Markdown using
`go run . --coverage-matrix > SPEC_COVERAGE.md`. The unit test fails if the
committed report drifts. No server, network, or external dependencies are needed.

The JSON catalog contains numbered headings and heading IDs only, obtained
from the pinned OASIS documents listed in it. The sources are linked in the
matrix. To refresh after an intentional edition change, update the URLs in
`scripts/update-spec-catalog.py`, run the script with Python 3 (network access
to OASIS required), review the catalog diff, and regenerate. Never refresh
against a moving draft without reviewing applicability. The catalog is not a
copy of normative requirement text.
