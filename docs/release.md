# Rehearse a Go module release

From a Git checkout of the release commit, choose the intended module tag
and run the check with Go, Git and Python 3.9+ available. The example
version is a local candidate.

```sh
python3 tools/release-check.py --tag v0.1.0-rc.1 --out dist/module-candidate
```

`--out` saves a file proxy containing the verified module `.zip`, `.mod` and
`.info`, together with a JSON receipt and `SHA256SUMS` in a new directory.
Manual and tag runs retain these files as an artifact. PRs whose source
branch is named `release/v<version>` build and retain that version at the PR head.
The script creates a temporary bare Git repository, checks any existing
candidate tag against the selected commit and creates the tag there when
needed. The working repository and public remote retain their original
refs. Two fresh consumers resolve the canonical module path and candidate
version through the Go toolchain's VCS downloader. Their module caches are
separate. Git uses a local file remote and the module proxy is disabled.

Each consumer runs the packages' tests from the downloaded module and
`go mod verify`. The rehearsal compares the resolved source commit,
canonical version, Go module `h1:` checksum, `go.mod` checksum and the
actual module ZIP's SHA-256. The public checksum service is consulted
after publication. The local rehearsal provides evidence for this
commit, module path, version and toolchain.

The GitHub Actions rehearsal runs on PRs and pushes to `main`, on candidate
tags, and on demand. On a tag push the workflow checks the actual tag
name. Record its URL and checksums alongside the source commit, module
path, compatibility baseline and conformance results.
[Release workflow](../.github/workflows/release-check.yml)

## Publish and verify a module version

Go module publication uses a Git tag on the canonical repository. Review
the existing tags, choose an unused semantic version consistent with the
module path, and run the rehearsal for that exact version. An authorized
maintainer can then create and push the reviewed tag. Leave published
tags immutable and use a new version for corrections. A future v2
release requires a review of Go's major-version import path rules.
[Go release workflow](https://go.dev/doc/modules/release-workflow) ·
[Publishing modules](https://go.dev/doc/modules/publishing)

After the tag is public, use a clean consumer environment with the normal
public proxy and checksum database. Replace `$TAG` with the published tag.

```sh
go mod init example.invalid/verify-release
go get github.com/culvert-labs/shirudo-go/status@"$TAG"
go mod download -json github.com/culvert-labs/shirudo-go@"$TAG"
go mod verify
go test -count=1 github.com/culvert-labs/shirudo-go/status
```

Compare the downloaded `Sum` and `GoModSum` with the rehearsal, and
verify that the Git tag resolves to the recorded commit. The module
checksum covers canonical module contents. ZIP compression and container
metadata can vary across producers. Record the public tag and module
version with the verified hashes.
[Module ZIP files and checksums](https://go.dev/ref/mod#zip-files)
