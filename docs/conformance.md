# Compatibility and evidence

The baseline is upstream `dbdb125edbdf2cc83344669cd50f8c07d723668a`.
Summary fields come from the status and verdict writers. A zero CLI exit
status can accompany an adverse verdict. Read the value the producer emitted.
[Producer](https://github.com/shirudo-dev/shirudo/blob/dbdb125edbdf2cc83344669cd50f8c07d723668a/builtin-status.c#L1815-L1840) ·
[format reference](https://github.com/shirudo-dev/shirudo/blob/dbdb125edbdf2cc83344669cd50f8c07d723668a/Documentation/reference/formats/status-json.rst)

Both SDKs use the `shirudo-status-summary-v1` profile. Supply one UTF-8 JSON
object with the seven required case-sensitive fields. Unknown fields may be
added. Explicit null is valid for `reason`. Duplicate keys anywhere, UTF-8
replacement during decoding, and isolated surrogate escapes would make a
lossless reading ambiguous. The readers reject those inputs and accept
valid supplementary characters and literal U+FFFD.

Both bound input at 8 MiB, 64 levels of nesting including the root, 262,144
opening containers plus commas outside strings, and 128 decimal digits per
integer. Limits also apply to extensions. The structural budgets protect
consumer allocations and can reject unusually dense input within the
producer's byte budget. Go's `Decode` reads at most one byte past the byte
limit. For multiply invalid input, the first detected failure may differ.

The Python project maintains the shared vectors and expected outcomes. This
repository vendors the manifest at Python commit
`68a8b41a53810c66e4bfbb38b43b4401e8a83256`; its matching bounded entry point
is `parse_status_bounded`. The offline corpus includes the byte-exact
uninitialized-host report and seven-field projections of the other five
captures. Projections contain only the fields consumed by this package.
The original VM inventory and certificate details stay in the canonical
evidence archive.

CI checks the local corpus, then reads all six original files from a checkout
of the pinned commit on each OS. It verifies their SHA-256 hashes against the
manifest and runs the Python side of the profile on Linux. To replay the
originals offline after obtaining that checkout, set
`SHIRUDO_CONFORMANCE_DIR` to its absolute `tests/fixtures` directory.
Update the canonical vectors, projections and CI pins together.
[Canonical profile](https://github.com/culvert-labs/shirudo-python/blob/68a8b41a53810c66e4bfbb38b43b4401e8a83256/docs/summary-conformance.md) ·
[local vectors](../testdata/conformance/summary-v1.json)

Six genuine reports cover the upstream package before and after key
generation, the official VM at boot, optional inventory and events, and
a signed no-op upatch load and unload. Their raw byte hashes are checked.
The captured verdicts were `lsm-off` and `ok`. Additional cases are
synthetic tests of the wire contract. Coverage of other verdicts, hardware
TPMs and other producer revisions requires additional evidence.
[Capture commands, artifacts, hashes and limitations](https://github.com/culvert-labs/shirudo-python/blob/68a8b41a53810c66e4bfbb38b43b4401e8a83256/docs/evidence.md)
