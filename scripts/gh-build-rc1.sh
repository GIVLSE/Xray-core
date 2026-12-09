#!/usr/bin/env bash
# Build and focused regression test only; no system installation or service changes.
set -Eeuo pipefail
umask 077
export GOTOOLCHAIN=local GOWORK=off GOFLAGS= CGO_ENABLED=0
unset GOOS GOARCH
cd "$(git rev-parse --show-toplevel)"
test -z "$(git status --porcelain)" || { echo 'ERROR: clean checkout required' >&2; exit 1; }
test "$(go env GOOS)" = linux || { echo 'ERROR: Linux lab required' >&2; exit 1; }
go version | grep -Eq '^go version go1\.27(\.[0-9]+)? linux/' || { echo 'ERROR: install Go 1.27.x separately before building' >&2; exit 1; }
command -v python3 >/dev/null || { echo 'ERROR: python3 required for test evidence validation' >&2; exit 1; }
out="$(mktemp -d "${TMPDIR:-/tmp}/gridhunter-xray-rc1.XXXXXXXX")"
trap 'echo "FAILED: incomplete build output at $out" >&2' ERR
echo "Output: $out"
git rev-parse HEAD > "$out/source-commit.txt"
go version > "$out/go-version.txt"
go env GOOS GOARCH CGO_ENABLED > "$out/platform.txt"
go test -mod=readonly -count=1 -timeout=5m ./infra/conf ./transport/internet/splithttp ./transport/internet/httpupgrade -run '^(TestGHLegacyKeepAliveGuard|TestSplitConnCloseErrors|TestGHUpgradeBufferedResponse|TestGHUpgradeServerBufferedData|TestGHUpgradePassThrough)$' -json 2>&1 | tee "$out/focused-tests.jsonl"
python3 scripts/gh-verify-focused-tests.py "$out/focused-tests.jsonl" | tee "$out/focused-tests-verdict.txt"
go build -mod=readonly -trimpath -buildvcs=true -o "$out/xray" ./main
go mod verify | tee "$out/modules.log"
"$out/xray" version | tee "$out/xray-version.txt"
go version -m "$out/xray" > "$out/build-info.txt"
test -z "$(git status --porcelain)" || { echo 'ERROR: build modified checkout' >&2; exit 1; }
(cd "$out" && sha256sum xray > xray.sha256 && sha256sum -c xray.sha256)
printf '%s\n' 'FOCUSED_TESTS_AND_BUILD_PASS (not production acceptance)' > "$out/status.txt"
echo "PASS: $out"
