#!/usr/bin/env bash
# Prove the differential harness detects real behavior changes. Each perturbation is applied to a
# throwaway copy of the candidate tree under .refactor/perturb/, built with the same flags, and run
# against the frozen legacy binary on the scenarios it affects. The check passes only if the harness
# exits non-zero AND reports a difference containing the expected marker.
#   scripts/perturbation_check.sh <report-dir>
set -euo pipefail
repo="$(cd "$(dirname "$0")/.." && pwd)"
out="${1:?usage: $0 <report-dir>}"
mkdir -p "$out"
cd "$repo"
tags="${BUILD_TAGS-${CAND_TAGS-}}"  # perturbed candidates use the candidate release tags (D-008)

# name | file | sed expression | scenario filter | expected diff marker
perturbations=(
  "response-msg|app/utils/jsonResponse.go|s/stateCode.OK, \"OK\"/stateCode.OK, \"Ok\"/|^SYS-001$|\$.msg"
  "db-write|app/application/announcement/service_impl.go|s/Record{Title: cmd.Title,/Record{Title: cmd.Title + \"!\",/|^ADM-010$|announcements["
  "redis-ttl|app/application/academic/academic.go|s/string(raw), time.Hour)/string(raw), 2*time.Hour)/|^FUN-022$|redis["
  "external-call|app/infrastructure/yxyClient/electricityService.go|s/params.Set(\"campus\", campus)/params.Set(\"campus\", campus+\"_\")/|^YXY-001$|external call"
  "cookie|app/compat/legacy/login.go|s/MaxAge: 3600 \* 24 \* 7/MaxAge: 3600 * 24 * 6/|^USR-002$|set-cookie"
  "file|app/application/imageupload/imageupload.go|s/Quality: 40/Quality: 41/|^LST-020$|files:"
  "status-code|app/apiException/apiException.go|s/_ = c.AbortWithError(200, apiError)/_ = c.AbortWithError(400, apiError)/|^ADM-001$|status"
  "config-key|config/api/yxyApi/yxyApi.go|s/\"biz.yxy.host\"/\"biz.yxy.hosts\"/|^YXY-001$|external call"
)

(cd tests/contract/harness && go build -o "$repo/.refactor/bin/harness" .)
(cd deploy/sql && go build -o "$repo/.refactor/bin/dbmigrate" ./cmd/dbmigrate)
[ -x .refactor/bin/legacy.bin ] || scripts/build_contract_bins.sh >/dev/null

overall=0
summary="$out/summary.txt"
: > "$summary"
for p in "${perturbations[@]}"; do
  IFS='|' read -r name file expr filter marker <<<"$p"
  work="$repo/.refactor/perturb/$name"
  command rm -rf "$work"
  mkdir -p "$work"
  tar -C "$repo" --exclude ./.git --exclude ./.refactor --exclude ./doc --exclude ./tests --exclude ./deploy -cf - . | tar -C "$work" -xf -
  mkdir -p "$work/doc" && cp -R "$repo/doc/swagger" "$work/doc/"  # generated docs package imported by register (D-050)
  before="$(shasum -a 256 "$work/$file" | cut -d' ' -f1)"
  sed -i.bak -e "$expr" "$work/$file"
  after="$(shasum -a 256 "$work/$file" | cut -d' ' -f1)"
  if [ "$before" = "$after" ]; then
    echo "$name: PERTURBATION NOT APPLIED (sed matched nothing)" | tee -a "$summary"
    overall=1
    continue
  fi
  (cd "$work" && go build -tags="$tags" -trimpath -o "$work/candidate.bin" .)
  set +e
  .refactor/bin/harness -ref .refactor/bin/legacy.bin -cand "$work/candidate.bin" -out "$out/$name" -filter "$filter" > "$out/$name.console.txt" 2>&1
  code=$?
  set -e
  if [ "$code" -ne 0 ] && grep -qF -- "$marker" "$out/$name.console.txt"; then
    echo "$name: DETECTED (harness exit $code, marker '$marker' present)" | tee -a "$summary"
  else
    echo "$name: NOT DETECTED (harness exit $code, marker '$marker' missing)" | tee -a "$summary"
    overall=1
  fi
done
echo "overall=$overall" | tee -a "$summary"
exit "$overall"
