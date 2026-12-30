#!/usr/bin/env bash
# Differential gate: frozen legacy binary versus candidate binary on isolated fixtures.
#   scripts/verify_legacy_equivalence.sh <report-dir> [extra harness flags...]
# Prerequisites: Docker running (scripts/contract_env.sh up is invoked automatically), Go toolchain.
# Exit code is non-zero on any difference, expectation failure, lifecycle difference or
# (with -require-full-coverage) any uncovered route.
set -euo pipefail
repo="$(cd "$(dirname "$0")/.." && pwd)"
out="${1:?usage: $0 <report-dir> [harness flags]}"
shift
cd "$repo"
scripts/contract_env.sh up
mkdir -p "$out"
scripts/build_contract_bins.sh > "$out/bins.sha256"
(cd tests/contract/harness && go build -o "$repo/.refactor/bin/harness" .)
(cd deploy/sql && go build -o "$repo/.refactor/bin/dbmigrate" ./cmd/dbmigrate)
set +e
# Scenarios are split over parallel harness instances (own ports, databases, Redis pair); SHARDS=1 runs them in one process.
"$repo/.refactor/bin/harness" -shards "${SHARDS:-4}" -ref .refactor/bin/legacy.bin -cand .refactor/bin/candidate.bin -out "$out" "$@" 2>&1 | tee "$out/console.txt"
code=${PIPESTATUS[0]}
set -e
echo "exit=$code" >> "$out/console.txt"
exit "$code"
