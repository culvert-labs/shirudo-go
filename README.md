# shirudo-go

[![CI](https://github.com/culvert-labs/shirudo-go/actions/workflows/ci.yml/badge.svg)](https://github.com/culvert-labs/shirudo-go/actions/workflows/ci.yml)

Read the host, roles and verdict from a saved `shirudo status --json` report
in Go. The `status` package uses only the standard library. It works
offline on systems without Shirudo, CGO, a TPM or a Linux kernel.

This is an independent, unofficial community project hosted in the
`culvert-labs` GitHub namespace. Shirudo's maintainers own the upstream
format and verdicts. [Upstream Shirudo](https://github.com/shirudo-dev/shirudo)

## Read a report

For an exact candidate installation, see the [v0.1.0-rc.1 notes](docs/releases/v0.1.0-rc.1.md).

In a Go module, install the development version with
`go get github.com/culvert-labs/shirudo-go/status@main`. Pin the resolved
pseudo-version in `go.mod` for reproducible builds.

```go
package main

import (
	"fmt"
	"log"
	"os"

	"github.com/culvert-labs/shirudo-go/status"
)

func main() {
	report, err := status.Decode(os.Stdin)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(report.Host, report.Status)
	if report.Reason != nil {
		fmt.Println(*report.Reason)
	}
}
```

Pass a saved report to the program's standard input, or call
`status.Parse(data)` when you already have its bytes. For the archived VM
load report the first line is `sdk-status ok`.
[Seven-field excerpt](testdata/conformance/summaries/target-loaded.json)

## Contract

| Result | Meaning |
| --- | --- |
| `Summary` | Schema, build ID, host, producer verdict, two independent role flags, and nullable reason. A non-nil reason can point to an empty string. |
| `ErrInvalidReport` | Malformed UTF-8 or JSON, duplicate decoded keys, missing or mistyped summary fields, or an invalid schema representation. |
| `ErrUnsupportedSchema` | The producer supplied an integer schema other than 1. |
| `ErrLimit` | The input exceeds the byte, depth, structural or integer budget. |

Use `errors.Is` to classify failures. `Decode` reads through EOF and
propagates I/O errors. The caller owns the reader, its deadline and its
lifetime. An error returns a zero summary. The reader allows additive
members, preserves unfamiliar verdict strings, and checks duplicate keys
and Unicode in skipped sections too.

A successful parse tells you what the document records. A saved report
can be edited. Establish origin and freshness through your collection path
and use Shirudo's attestation tooling for verification.

- [Design, discovery and roadmap](docs/decisions/0001-offline-summary.md)
- [Cross-language compatibility and evidence](docs/conformance.md)
- [Treeward inventory compatibility trial](docs/treeward-proposal.md)
- [Monitoring a saved report](examples/statuscheck/README.md)
- [Rehearsing and verifying a module release](docs/release.md)
- [Coordinated roadmap and Rust onboarding](https://github.com/culvert-labs/shirudo-python/blob/main/docs/ecosystem.md)
- [Tests, fuzzing and benchmarks](CONTRIBUTING.md)
- [BSD 2-Clause license](LICENSE)
