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
# Reference: the original repository's main (zjutjh/WeJH-Go 92391c7, PR #119), D-055. Until 2026-12-12 it was the
# frozen commit 5e35679; the only difference is the added POST /api/admin/set/busconfig.
ref_rev=92391c721bbe645e9576691cecd1cfb50adbb7be
ref_repo=https://github.com/zjutjh/WeJH-Go.git
ref_dir="$repo/.refactor/legacy-ref/92391c7"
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
  # The commit is not in the fork's history: fetch exactly this commit from the original repository if needed.
  git -C "$repo" cat-file -e "$ref_rev^{commit}" 2>/dev/null || git -C "$repo" fetch --no-tags "$ref_repo" "$ref_rev"
  git -C "$repo" archive "$ref_rev" | tar -x -C "$ref_dir"
fi
(cd "$ref_dir" && go build -buildvcs=false -tags="$ref_tags" -trimpath -o "$repo/.refactor/bin/legacy.bin" .)
(cd "$cand_dir" && go build -buildvcs=false -tags="$cand_tags" -trimpath -o "$repo/.refactor/bin/candidate.bin" .)
echo "# ref tags: '$ref_tags'  cand tags: '$cand_tags'"
shasum -a 256 "$repo/.refactor/bin/legacy.bin" "$repo/.refactor/bin/candidate.bin"
