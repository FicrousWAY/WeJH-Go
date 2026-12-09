#!/usr/bin/env bash
# Build the frozen legacy binary and the candidate binary.
#   scripts/build_contract_bins.sh [candidate-tree]   (default: repository root)
# Build tags (decision D-008):
#   REF_TAGS  (default "jsoniter") — the legacy release build documented in README.md
#   CAND_TAGS (default "")         — the new release build: standard encoding/json, as in the gbc template
#   BUILD_TAGS, if set (even empty), overrides both, e.g. BUILD_TAGS=jsoniter for a same-encoder comparison.
# Outputs: .refactor/bin/legacy.bin, .refactor/bin/candidate.bin and their sha256 sums.
set -euo pipefail
repo="$(cd "$(dirname "$0")/.." && pwd)"
ref_rev=5e35679ec56521fcf945f2d9bf682be0e1b85fc5
ref_dir="$repo/.refactor/legacy-ref/5e35679"
cand_dir="$(cd "${1:-$repo}" && pwd)"
ref_tags="${REF_TAGS-jsoniter}"
cand_tags="${CAND_TAGS-}"
if [ "${BUILD_TAGS+set}" = set ]; then
  ref_tags="$BUILD_TAGS"
  cand_tags="$BUILD_TAGS"
fi
mkdir -p "$repo/.refactor/bin"
if [ ! -f "$ref_dir/go.mod" ]; then
  mkdir -p "$ref_dir"
  git -C "$repo" archive "$ref_rev" | tar -x -C "$ref_dir"
fi
(cd "$ref_dir" && go build -buildvcs=false -tags="$ref_tags" -trimpath -o "$repo/.refactor/bin/legacy.bin" .)
(cd "$cand_dir" && go build -buildvcs=false -tags="$cand_tags" -trimpath -o "$repo/.refactor/bin/candidate.bin" .)
echo "# ref tags: '$ref_tags'  cand tags: '$cand_tags'"
shasum -a 256 "$repo/.refactor/bin/legacy.bin" "$repo/.refactor/bin/candidate.bin"
