# Check a saved report for monitoring

Shirudo's operator guide asks monitors to alert when the emitted verdict differs from `ok`. An operator can give a monitoring job an already collected file. This example reads that file on stdin, prints the producer's verdict and nullable reason as one JSON record, and exits with a code a job runner can use. An unfamiliar verdict is preserved and receives the same attention as any other value outside `ok`. [Upstream monitoring requirement](https://github.com/shirudo-dev/shirudo/blob/dbdb125edbdf2cc83344669cd50f8c07d723668a/Documentation/operate/run/read-status.rst#L893-L931)

```sh
go build -o statuscheck ./examples/statuscheck
./statuscheck < testdata/conformance/upstream/uninitialized.json
# {"status":"lsm-off","reason":"LSM not attached, enforcement off"}
# exit 1
```

| Exit | Meaning |
| --- | --- |
| 0 | The report says `ok`. |
| 1 | The report carries another verdict. See stdout for the exact value. |
| 2 | Reading, decoding or writing returned an error. |

The shell can also report a signal when a downstream command closes its pipe. Supply the file through a collection path you trust. The SDK reads claims and the caller owns freshness and attestation. Counters and missing keepalives have separate monitoring requirements upstream. The reason is producer-supplied text. Review it before forwarding the result outside the incident team.
