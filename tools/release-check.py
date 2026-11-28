"""Resolve a candidate tag twice through Go's VCS downloader using local Git."""

import argparse
import hashlib
import json
import os
import re
import shutil
import subprocess
import tempfile
from pathlib import Path

MODULE = "github.com/culvert-labs/shirudo-go"


def download(
    consumer: Path, mirror: Path, tag: str, commit: str
) -> tuple[dict, dict[str, Path]]:
    consumer.mkdir()
    # Go's VCS downloader sees the canonical module URL. Git can reach only
    # the temporary file remote. Each consumer gets a fresh module cache.
    env = {
        **os.environ,
        "GOWORK": "off",
        "GOTOOLCHAIN": "local",
        "CGO_ENABLED": "0",
        "GOPROXY": "off",
        "GONOPROXY": MODULE,
        "GONOSUMDB": MODULE,
        "GOFLAGS": "-modcacherw",
        "GOMODCACHE": str(consumer / "cache"),
        "GIT_CONFIG_NOSYSTEM": "1",
        "GIT_CONFIG_GLOBAL": os.devnull,
        "GIT_ALLOW_PROTOCOL": "file",
        "GIT_CONFIG_COUNT": "1",
        "GIT_CONFIG_KEY_0": f"url.{mirror.as_uri()}.insteadOf",
        "GIT_CONFIG_VALUE_0": f"https://{MODULE}",
    }

    def go(*args: str) -> str:
        return subprocess.check_output(["go", *args], cwd=consumer, env=env, text=True)

    go("mod", "init", "example.invalid/consumer")
    go("mod", "edit", f"-require={MODULE}@{tag}")
    result = json.loads(go("mod", "download", "-json", f"{MODULE}@{tag}"))
    if (result["Path"], result["Version"], result["Origin"]["Hash"]) != (
        MODULE,
        tag,
        commit,
    ):
        raise ValueError(
            "downloaded path, version or commit differs from the candidate"
        )
    print(go("test", "-count=1", "-mod=readonly", MODULE + "/..."), end="")
    print(go("mod", "verify"), end="")
    files = {
        ext: Path(result[key])
        for ext, key in (("zip", "Zip"), ("mod", "GoMod"), ("info", "Info"))
    }
    hashes = {
        "module_hash": result["Sum"],
        "go_mod_hash": result["GoModSum"],
        **{
            f"{ext}_sha256": hashlib.sha256(file.read_bytes()).hexdigest()
            for ext, file in files.items()
        },
    }
    return hashes, files


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument(
        "--tag", required=True, help="candidate module version, e.g. v0.1.0-rc.1"
    )
    parser.add_argument(
        "--out", type=Path, help="new directory for the verified module ZIP and receipt"
    )
    args = parser.parse_args()
    # The Go command also checks canonical module versions and major-path compatibility.
    if not re.fullmatch(r"v[01]\.\d+\.\d+(?:-[0-9A-Za-z.-]+)?", args.tag):
        parser.error("expected a v0 or v1 module release tag")
    repo = Path(__file__).resolve().parents[1]
    commit = subprocess.check_output(
        ["git", "-C", repo, "rev-parse", "HEAD"], text=True
    ).strip()
    with tempfile.TemporaryDirectory() as temp:
        root = Path(temp).resolve()
        mirror = root / "source.git"
        subprocess.run(
            ["git", "clone", "--quiet", "--bare", "--no-local", str(repo), mirror],
            check=True,
        )
        tags = subprocess.check_output(
            ["git", "-C", mirror, "tag", "--list", args.tag], text=True
        )
        if tags.strip():
            tagged = subprocess.check_output(
                ["git", "-C", mirror, "rev-parse", args.tag + "^{commit}"], text=True
            ).strip()
            if tagged != commit:
                raise ValueError("the existing tag names a different commit")
        else:
            subprocess.run(["git", "-C", mirror, "tag", args.tag, commit], check=True)
        first, files = download(root / "one", mirror, args.tag, commit)
        second, _ = download(root / "two", mirror, args.tag, commit)
        if first != second:
            raise ValueError(
                "independent module downloads produced different checksums"
            )
        receipt = json.dumps(
            {"module": MODULE, "tag": args.tag, "commit": commit, **first}, indent=2
        )
        print(receipt)
        if args.out:
            args.out.mkdir(parents=True)
            proxy = args.out / "proxy" / MODULE / "@v"
            proxy.mkdir(parents=True)
            sums = []
            for ext, file in files.items():
                dest = proxy / f"{args.tag}.{ext}"
                shutil.copyfile(file, dest)
                sums.append(
                    f"{first[ext + '_sha256']}  {dest.relative_to(args.out).as_posix()}\n"
                )
            (args.out / "release.json").write_bytes((receipt + "\n").encode("utf-8"))
            (args.out / "SHA256SUMS").write_bytes("".join(sorted(sums)).encode("ascii"))


if __name__ == "__main__":
    main()
