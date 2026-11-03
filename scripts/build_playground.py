#!/usr/bin/env python3
"""Build the browser playground assets."""

from __future__ import annotations

import os
import shutil
import subprocess
import sys
from pathlib import Path


def build(root: Path, go: str) -> int:
    playground = root / "playground"
    output = playground / "basa.wasm"
    runtime_output = playground / "wasm_exec.js"
    temporary_output = playground / "basa.wasm.tmp"
    temporary_runtime = playground / "wasm_exec.js.tmp"

    env = os.environ.copy()
    env["GOOS"] = "js"
    env["GOARCH"] = "wasm"
    env["CGO_ENABLED"] = "0"

    try:
        subprocess.run(
            [go, "build", "-trimpath", "-o", str(temporary_output), "./playground/wasm"],
            cwd=root,
            env=env,
            check=True,
        )

        goroot = subprocess.run(
            [go, "env", "GOROOT"],
            cwd=root,
            check=True,
            capture_output=True,
            text=True,
        ).stdout.strip()

        runtime = None
        for relative in ("lib/wasm/wasm_exec.js", "misc/wasm/wasm_exec.js"):
            candidate = Path(goroot) / relative
            if candidate.is_file():
                runtime = candidate
                break

        if runtime is None:
            raise FileNotFoundError("wasm_exec.js was not found in GOROOT")

        shutil.copyfile(runtime, temporary_runtime)
        os.replace(temporary_output, output)
        os.replace(temporary_runtime, runtime_output)

        print(f"Built {output}")
        print(f"Copied {runtime} to {runtime_output}")
        print("Run: go run ./cmd/basa-playground")
        return 0
    except (OSError, subprocess.CalledProcessError, KeyboardInterrupt) as error:
        temporary_output.unlink(missing_ok=True)
        temporary_runtime.unlink(missing_ok=True)
        print(f"Playground build failed: {error}", file=sys.stderr)
        return 1


def main() -> int:
    root = Path(__file__).resolve().parents[1]
    go = shutil.which("go")
    if go is None:
        print("Go is not in PATH.", file=sys.stderr)
        return 1

    return build(root, go)


if __name__ == "__main__":
    raise SystemExit(main())
