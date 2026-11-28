# Contributing

Use public issues and focused pull requests for this independent repository.
For a behavior change, cite a producer revision and provide a test or an
operator use case. Coordinate changes to shared expectations with the
[Python project](https://github.com/culvert-labs/shirudo-python).

## Verify a checkout

Use Go 1.26 or 1.27. The package and its fixtures have no download-time or
runtime dependencies beyond the Go toolchain. These commands run locally.

```sh
go vet ./...
go test ./...
go test -race ./...
go test ./status -run '^$' -fuzz '^FuzzParse$' -fuzztime=20s
go test ./status -run '^$' -bench . -benchmem
go doc ./status
```

The race detector requires the platform's race-enabled Go toolchain and a C
compiler. Normal builds and unit tests run with `CGO_ENABLED=0`. CI covers
both supported Go versions on Linux, macOS and Windows. A separate Linux
job runs the race detector, fuzzing, real-capture benchmarks and the
pinned Python conformance suite.

Benchmark results depend on hardware and report size. Compare revisions
using the same fixture, Go release and machine. Do not infer a host's
security state from a benchmark input or from successful parsing.

Local benchmarks use the small offline corpus. Set `SHIRUDO_CONFORMANCE_DIR`
as described in the [conformance guide](docs/conformance.md) to benchmark the
six complete upstream reports, including inventory. CI uses the originals.
