# Provenance and source-input boundary

Game Protocol 1 schemas, specifications, fixtures, tests, and infrastructure
currently present are independently authored MIT work; no historical grant was
used for them. Public product decisions, independently licensed data, black-box
behavior, and interoperability facts informed that contract.

Those historical decisions do not impose a categorical ban on later reuse of
eligible historical Classic source. Independent implementation remains the
default when exact historical reuse cannot be proven. Under the canonical
[`atrinik/atrinik` registry](https://github.com/atrinik/atrinik/blob/main/docs/PROVENANCE.md),
each selected, independently separable contribution must itself fit one
applicable row's “original past Atrinik contributions solely authored” scope.
Historical rows cannot be combined to cover a jointly authored contribution,
agent-generated output, or inseparable mixed work; later or agent-generated
material needs its own contemporaneous compatible rights. Complete,
non-shallow, rename-aware history, identity, embedded-material, separability,
transformation, reviewer, and destination-record evidence is required. Current
blame, committer identity, recollection, or repository-level ownership is
insufficient. Tests and fixtures receive no presumption of coverage; generated
bindings require compatible rights in their inputs and generator as well as a
deterministic generation record. Assets and dependency code likewise require
their own compatible provenance, terms, and notices. This source-reuse route
does not permit GPL/AGPL dependencies or bundles. The checked-in Classic
distribution remains GPL-2.0-or-later; MIT permission applies only to the exact
selected destination material recorded by the review.

Every candidate is recorded in [`provenance/reuse.json`](provenance/reuse.json)
with immutable source, history/identity evidence, embedded-material review,
destination, transformation, copyright, grant, and reviewer. Generated files
are admitted only as mechanical outputs of the repository's MIT schemas and
pinned permissive generators. Content and assets remain external data under
their actual licenses; describing a digest or ID never relicenses them.

Access-token v1, metaserver v2/v3 specifications, schema additions and new
synthetic fixtures are MIT-authored contract work. Current versioned directory
adapters/tests derive from this repository's MIT adapters at
`da5e1247f064284a4e81e870d2031990d3b7bdd6`; they do not copy Classic source.
Classic framing semantics were coordinated as interoperability facts, while
numeric command allocation remains solely in Classic. Current signed fixtures
use a public synthetic P-256 scalar of 1 and fixed 2026–2036 certificate dates,
with deterministic ECDSA signatures; they contain no production identity.
Go/Rust bindings were regenerated using the repository's exact pinned tools.

The browser play protocol (`atrinik.play.v1alpha1`: schema, `spec/play.md`, Go and
TypeScript code, tests, `fixtures/play-v1alpha1.json` and `fixtures/play-weather-v1.json`) is new MIT work from the design
in [`atrinik/server`](https://github.com/atrinik/server/tree/main/decisions), ADR 0006, 0007, 0009 and 0010.
No Classic source was read for it. The example bytes were written by hand-made code
without a Protobuf library and contain no real account, token, password or invite code. Its Go and
TypeScript bindings come from the pinned protoc-gen-go and protoc-gen-es.

`tools/generate-access-fixtures` reproducibly derives current signed publisher
vectors from this repository's immutable MIT v1 fixture templates, the embedded
public synthetic certificate, and scalar1. It uses the pinned Go standard
library's explicit RFC6979 signing mode, recomputes every root/nested digest and
signature, and adds an open-policy publication before the protected Classic
root sequence. Run `go run ./tools/generate-access-fixtures`; validation runs
its read-only `--check` mode and independently verifies all seven Classic
signed scenarios plus the Game and route signatures. Nested replay cases are
cryptographically valid requests whose rejection belongs to replay state,
not malformed authentication.
