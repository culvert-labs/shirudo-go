# Treeward inventory compatibility proposal

**Decision for Treeward maintainers:** Would a shared test that reads an upstream captured report help protect your existing inventory adapter? The six captures below already exercise both implementations. A fixture-only integration would let Treeward keep its current decoding behavior and add no production dependency.

## What the two readers need

Treeward's runtime runs `status --json`, wraps command and decode failures separately, and decodes a concrete `ShirudoStatus`. Inventory uses its verdict as a node label and copies the loaded names into the node observation. It also reads optional host, kernel and architecture fields, with local fallbacks. Treeward owns those fallback and labeling decisions. [Status entry point](https://github.com/treeward-ai/treeward/blob/b52ce0b20b06e71c5ba32d04b58e75ee9b409f5a/internal/runtime/shirudo.go#L283-L294) · [Inventory](https://github.com/treeward-ai/treeward/blob/b52ce0b20b06e71c5ba32d04b58e75ee9b409f5a/internal/runtime/shirudo.go#L403-L453)

| Surface | Observed behavior | What a shared test should preserve |
| --- | --- | --- |
| Verdict and identity | Both readers expose `status`. Shirudo emits top-level `host`. Treeward's adapter reads `hostname`. The SDK requires the seven summary fields and returns classified errors. | Compare verdicts from identical bytes. A host reported in JSON and a locally selected inventory hostname can have different origins. |
| Loaded names | Treeward accepts string arrays and arrays of objects with a `name`. Missing or null yields no list. It ignores empty names in object rows. SDK summaries omit inventory fields. | Exercise a captured object row and preserve the existing string-array test. Document which producers or callers need the latter before adopting a stricter model. |
| TPM and assets | Treeward uses TPM metadata and, when needed, an eventlog path derived from `assets.root` to calculate an NV-writer label. Its merged PR documents the fallback. | Keep Treeward's tests for TPM and eventlog behavior. A verdict-and-names reader could cover only part of this adapter. |

[Treeward decoder](https://github.com/treeward-ai/treeward/blob/b52ce0b20b06e71c5ba32d04b58e75ee9b409f5a/internal/runtime/shirudo.go#L75-L133) · [SDK contract](https://github.com/culvert-labs/shirudo-go/blob/e73cb76054f35368df27fa024ebb6d9aa965d0d9/status/status.go) · [Upstream producer](https://github.com/shirudo-dev/shirudo/blob/dbdb125edbdf2cc83344669cd50f8c07d723668a/builtin-status.c#L1815-L1840) · [Treeward NV-writer PR](https://github.com/treeward-ai/treeward/pull/4)

## Differential trial

On November 28, 2026, we ran Treeward's actual `ShirudoStatus.UnmarshalJSON` through `encoding/json` and the SDK's `status.Parse` against the same inputs on Windows/amd64 with Go 1.26.1 and CGO disabled. The harness checked each original file against the SHA-256 in the pinned corpus. Both modules declare Go 1.26.0. [Treeward module](https://github.com/treeward-ai/treeward/blob/b52ce0b20b06e71c5ba32d04b58e75ee9b409f5a/go.mod) · [SDK module](https://github.com/culvert-labs/shirudo-go/blob/e73cb76054f35368df27fa024ebb6d9aa965d0d9/go.mod) · [Fixture manifest](https://github.com/culvert-labs/shirudo-python/blob/68a8b41a53810c66e4bfbb38b43b4401e8a83256/tests/fixtures/summary-v1.json)

| Input | Treeward adapter | SDK summary |
| --- | --- | --- |
| Uninitialized host and operator captures | `lsm-off`, no loaded names | `lsm-off` |
| VM boot, inventory and unload captures | `ok`, no loaded names | `ok` |
| VM load capture | `ok`, one loaded name, `basic` | `ok` |
| Treeward's fake CLI fixture from its inventory test | `ok`, two loaded names from strings, hostname `lab-vm-1` | `ErrInvalidReport` because required summary fields are missing |
| Synthetic schema-1 summary with `upatches_loaded` set to a number | Decode error for the inventory field | Valid summary. The field is outside its projection. |

All six captured reports provided a nonempty SDK `Host` and left the Treeward adapter's `Hostname` empty. The fixture shows a supported **test** shape. Its real-producer provenance is unknown. This trial exercised the decoders only. Calling the live inventory method would also use the host's local inputs. [Treeward test](https://github.com/treeward-ai/treeward/blob/b52ce0b20b06e71c5ba32d04b58e75ee9b409f5a/internal/runtime/shirudo_test.go#L52-L99) · [Original capture provenance](https://github.com/culvert-labs/shirudo-python/blob/68a8b41a53810c66e4bfbb38b43b4401e8a83256/docs/evidence.md)

### Reproduce

From the SDK checkout containing this proposal, use a temporary directory and read-only source checkouts. The disposable module's import path lets the harness compile Treeward's internal package. The local module replacements select the exact revisions and keep the normal SDK dependency graph unchanged. The final command runs offline. [Trial source](treeward-trial.go)

```sh
set -eu
trial_source="$PWD/docs/treeward-trial.go"
scratch=$(mktemp -d)
cd "$scratch"
git clone --quiet https://github.com/treeward-ai/treeward treeward
git -C treeward checkout --quiet --detach b52ce0b20b06e71c5ba32d04b58e75ee9b409f5a
git clone --quiet https://github.com/culvert-labs/shirudo-go sdk
git -C sdk checkout --quiet --detach e73cb76054f35368df27fa024ebb6d9aa965d0d9
git clone --quiet https://github.com/culvert-labs/shirudo-python corpus
git -C corpus checkout --quiet --detach 68a8b41a53810c66e4bfbb38b43b4401e8a83256
cp "$trial_source" main.go
go mod init github.com/treeward-ai/treeward/compat-trial
go mod edit -go=1.26.0 \
  -require=github.com/treeward-ai/treeward@v0.0.0 \
  -replace=github.com/treeward-ai/treeward=./treeward \
  -require=github.com/culvert-labs/shirudo-go@v0.0.0 \
  -replace=github.com/culvert-labs/shirudo-go=./sdk
GOWORK=off GOPROXY=off CGO_ENABLED=0 go run -mod=readonly main.go corpus/tests/fixtures treeward
```

## Collaboration options

1. **Treeward maintainer decision.** If a fixture would help, choose the contract you want to protect. A test that the saved load report yields `ok` and one loaded `basic` name needs only the adapter. A small synthetic fixture with those fields can also cover this shape without redistributing a raw report.
2. **SDK maintainer decision.** Consider a loaded-name projection if a consumer needs it and can define required fields, accepted list representations, and error behavior. The shared seven-field contract already serves smaller monitoring consumers.
3. **Ownership.** Treeward documents fork-based PRs with local tests for accepted changes. Its public issue and PR history reviewed on November 28 contained the NV-writer integration and no request for this SDK. This proposal is published on the SDK side for evaluation. [Treeward contributing guide](https://github.com/treeward-ai/treeward/blob/b52ce0b20b06e71c5ba32d04b58e75ee9b409f5a/CONTRIBUTING.md) · [Treeward issues](https://github.com/treeward-ai/treeward/issues) · [Treeward pull requests](https://github.com/treeward-ai/treeward/pulls?q=is%3Apr)
