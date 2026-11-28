# 0001. Start with an importable offline status summary

## Discovery

On November 28, 2026, we checked the upstream organization's repositories,
milestones, contribution discussions and issue/PR index. At
`dbdb125edbdf2cc83344669cd50f8c07d723668a`, Shirudo's tree contained no
Go source or `go.mod`. Searches for “Go SDK”, “Go client” and “Go bindings”
did not identify a published plan. The open schema compatibility discussion
is a place to follow upstream direction. Unannounced plans are unknown.
[Upstream tree](https://github.com/shirudo-dev/shirudo/tree/dbdb125edbdf2cc83344669cd50f8c07d723668a) ·
[upstream milestones](https://github.com/shirudo-dev/shirudo/milestones) ·
[compatibility discussion](https://github.com/shirudo-dev/shirudo/issues/389)

Two public Go projects matter for scope. Treeward already has a Shirudo
runtime adapter and status decoder for its fleet controller. Its
`internal/runtime` package is private to that module. Spin Stack provides
a runnable demonstration with command packages and guest assets. Neither
exposes a public, bounded offline summary reader for other Go modules.
[Treeward adapter at b52ce0b](https://github.com/treeward-ai/treeward/blob/b52ce0b20b06e71c5ba32d04b58e75ee9b409f5a/internal/runtime/shirudo.go) ·
[Spin Stack demo at d0b0a59](https://github.com/spin-stack/shirudo-demo/tree/d0b0a59b40de1d4061763db621d691ae7394db28)

## Decision

Accept bytes or an `io.Reader` and return a typed summary and a Go error.
Operators and controllers can own collection and timeouts. A valid report
may describe an unhealthy host; the error return describes reading the input.
Keep the two roles independent, preserve unfamiliar verdicts, and expose
the difference between a null reason and an empty explanation.

Use the standard JSON decoder after a size, structure and Unicode check.
Go's default struct decoding accepts case-insensitive member names and
overwrites repeated keys. An explicit token walk checks the whole document,
including ignored objects. Using `json.Number` preserves integer spelling.
This costs a scan and more work on large inventories, in exchange for
bounded behavior and agreement with the Python conformance profile.

## What would justify expanding the SDK?

| Candidate | Evidence needed before implementation |
| --- | --- |
| Full status models | Go consumers need specific diagnostic sections and representative producer captures exercise each proposed wire shape. Reuse the Python evidence. |
| Read-only command integration | A caller needs local collection and can specify executable selection, timeouts, exit status and output limits. Coordinate with existing runtime adapters. |
| Keepalive decoding | A consumer needs the separate compact upstream format. Establish its versioning and fixtures independently of full status. |
| Fleet health integration | A controller requests an adapter. Let that controller own scheduling, policy and fleet storage. |
| OpenTelemetry interoperability | An existing collector needs a documented mapping. Reuse Shirudo's OTLP conventions and telemetry pipeline. |
| Attestation tooling integration | An operator needs an interface to a supported upstream verifier, with agreed trust inputs and error handling. Keep verification in that tool. |

Any proposed extension starts with a concrete consumer, a pinned upstream
contract and a compatibility test. The official backend already handles
ingestion and fleet views. [Upstream backend](https://github.com/shirudo-dev/shirudo/tree/dbdb125edbdf2cc83344669cd50f8c07d723668a/tools/backend)
