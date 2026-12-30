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
  "response-msg|app/compat/legacy/respond.go|s/Data: data, Msg: \"OK\"/Data: data, Msg: \"Ok\"/|^SYS-001$|\$.msg"
  "db-write|app/application/announcement/service_impl.go|s/Record{Title: cmd.Title,/Record{Title: cmd.Title + \"!\",/|^ADM-010$|announcements["
  "redis-ttl|app/application/academic/academic.go|s/string(raw), time.Hour)/string(raw), 2*time.Hour)/|^FUN-022$|redis["
  "external-call|app/infrastructure/yxyClient/electricity.go|s/{campus}}, elecBalanceErrors/{campus + \"_\"}}, elecBalanceErrors/|^YXY-001$|external call"
  "background-call|app/infrastructure/yxyClient/card.go|s/c.silentLogin(deviceID, uid, phoneNum)/_ = phoneNum/|^YXY-010$|external call"
  "cookie|app/compat/legacy/login.go|s/MaxAge: 3600 \* 24 \* 7/MaxAge: 3600 * 24 * 6/|^USR-002$|set-cookie"
  "session-key|config/session/store.go|s/\"session_\"/\"sess_\"/|^USR-002$|redis["
  "session-kept|app/compat/legacy/respond.go|s/errors.Is(err, user.ErrNotFound)/err != nil/|^USR-004$|Q-007 candidate"
  "session-cleared|app/compat/legacy/respond.go|s/errors.Is(err, user.ErrNotFound)/false/|^USR-030$|redis["
  "file|app/application/imageupload/imageupload.go|s/Quality: 40/Quality: 41/|^LST-020$|files:"
  "status-code|app/compat/legacy/respond.go|s/c.AbortWithError(http.StatusOK, apiErr)/c.AbortWithError(http.StatusBadRequest, apiErr)/|^ADM-001$|status"
  "config-key|register/resources.go|s/\"biz.yxy.host\"/\"biz.yxy.hosts\"/|^YXY-001$|external call"
  "batch-order|app/repositories/suppliesRepository/adminborrow.go|s/Order(\"id\").Limit(1)/Order(\"id desc\").Limit(1)/|^SUP-031$|\$.data"
  "batch-supplies|app/repositories/suppliesRepository/borrow.go|s/out\[int(m.ID)\] = supplyFromModel(m)/out[int(m.ID)] = supplyFromModel(rows[0])/|^SUP-031$|\$.data"
)

(cd tests/contract/harness && go build -o "$repo/.refactor/bin/harness" .)
(cd deploy/sql && go build -o "$repo/.refactor/bin/dbmigrate" ./cmd/dbmigrate)
[ -x .refactor/bin/legacy.bin ] || scripts/build_contract_bins.sh >/dev/null

summary="$out/summary.txt"
: > "$summary"
check() { # $1 perturbation, $2 harness instance; writes one line to $out/<name>.result
  local name file expr filter marker work before after code
  IFS='|' read -r name file expr filter marker <<<"$1"
  work="$repo/.refactor/perturb/$name"
  command rm -rf "$work"
  mkdir -p "$work"
  tar -C "$repo" --exclude ./.git --exclude ./.refactor --exclude ./doc --exclude ./tests --exclude ./deploy -cf - . | tar -C "$work" -xf -
  mkdir -p "$work/doc" && cp -R "$repo/doc/swagger" "$work/doc/"  # generated docs package imported by register (D-050)
  before="$(shasum -a 256 "$work/$file" | cut -d' ' -f1)"
  sed -i.bak -e "$expr" "$work/$file"
  after="$(shasum -a 256 "$work/$file" | cut -d' ' -f1)"
  if [ "$before" = "$after" ]; then
    echo "$name: PERTURBATION NOT APPLIED (sed matched nothing)" > "$out/$name.result"
    return
  fi
  if ! (cd "$work" && go build -tags="$tags" -trimpath -o "$work/candidate.bin" .) > "$out/$name.build.txt" 2>&1; then
    echo "$name: PERTURBATION DOES NOT BUILD (see $name.build.txt)" > "$out/$name.result"
    return
  fi
  command rm -f "$out/$name.build.txt"
  code=0
  .refactor/bin/harness -instance "$2" -ref .refactor/bin/legacy.bin -cand "$work/candidate.bin" -out "$out/$name" -filter "$filter" > "$out/$name.console.txt" 2>&1 || code=$?
  if [ "$code" -ne 0 ] && grep -qF -- "$marker" "$out/$name.console.txt"; then
    echo "$name: DETECTED (harness exit $code, marker '$marker' present)" > "$out/$name.result"
  else
    echo "$name: NOT DETECTED (harness exit $code, marker '$marker' missing)" > "$out/$name.result"
  fi
}
# One lane per harness instance; each lane runs its share of the perturbations one after another.
lanes="${CONTRACT_INSTANCES:-4}"
for lane in $(seq 0 $((lanes - 1))); do
  ( for i in "${!perturbations[@]}"; do [ $((i % lanes)) -eq "$lane" ] && check "${perturbations[$i]}" "$lane"; done; true ) &
done
wait
overall=0
for p in "${perturbations[@]}"; do
  name="${p%%|*}"
  cat "$out/$name.result" | tee -a "$summary"
  grep -q ': DETECTED' "$out/$name.result" || overall=1
  command rm -f "$out/$name.result"
done
echo "overall=$overall" | tee -a "$summary"
exit "$overall"
