#!/usr/bin/env bash
# Produce the static (AST) and runtime (Gin) route inventories for one source tree
# and fail when their method/path sets or handler-chain lengths disagree.
#
# usage: scripts/route_inventory.sh <tree-root> <out-dir>
set -euo pipefail

repo="$(cd "$(dirname "$0")/.." && pwd)"
tree="$(cd "$1" && pwd)"
out="$2"
mkdir -p "$out"

# Static inventory: the AST tool is tree-agnostic and always runs from this repository.
(cd "$repo" && go run ./tests/contract/tools/routeast "$tree") > "$out/routes.static.json"

# Runtime inventory: compile routedump against the selected tree through a throwaway module.
work="$(mktemp -d "$repo/.refactor/tmp.routedump.XXXXXX")"
trap 'command rm -rf "$work"' EXIT
cp "$repo/tests/contract/tools/routedump/main.go" "$work/main.go"
# Trees without register/route.go (the frozen legacy tree) register routes through config/router.Init
# and use the app/midwares global middlewares.
if [ ! -f "$tree/register/route.go" ]; then
  sed -i.bak -e 's#"wejh-go/register"#"wejh-go/config/router"#' -e 's#register\.Route(r)#router.Init(r)#' \
    -e 's#"wejh-go/app/compat/legacy"#"wejh-go/app/midwares"#' -e 's#legacy\.ErrHandler#midwares.ErrHandler#' \
    -e 's#legacy\.HandleNotFound#midwares.HandleNotFound#g' "$work/main.go" && command rm -f "$work/main.go.bak"
fi
cp "$tree/go.sum" "$work/go.sum"
cat > "$work/go.mod" <<EOF
module routedump

go 1.22.9

require wejh-go v0.0.0

replace wejh-go => $tree
EOF
# config/config reads its config in init(); the example file is enough to build routes.
# Legacy trees read ./config.yaml; trees on the mygo layout (Step 3.2b) read ./conf/config.yaml.
if [ -f "$tree/conf/config.example.yaml" ]; then
  mkdir -p "$work/conf"
  cp "$tree/conf/config.example.yaml" "$work/conf/config.yaml"
else
  cp "$tree/config.example.yaml" "$work/config.yaml"
fi
(cd "$work" && go mod tidy >/dev/null 2>&1 && go run . 2>/dev/null) > "$out/routes.runtime.jsonl"

python3 - "$out" <<'PY'
import json, sys, collections, re
out = sys.argv[1]
static = json.load(open(f"{out}/routes.static.json"))
runtime = [json.loads(l) for l in open(f"{out}/routes.runtime.jsonl") if l.strip()]
GLOBAL = 5  # gin.Logger, gin.Recovery, cors.Default, ErrHandler, sessions.Sessions
s = collections.Counter((r["method"], r["path"]) for r in static)
t = collections.Counter((r["method"], r["path"]) for r in runtime)
errors = []
for k, n in s.items():
    if n != 1: errors.append(f"static duplicate {k} x{n}")
for k, n in t.items():
    if n != 1: errors.append(f"runtime duplicate {k} x{n}")
for k in sorted(set(s) - set(t)): errors.append(f"static only {k}")
for k in sorted(set(t) - set(s)): errors.append(f"runtime only {k}")
rt = {(r["method"], r["path"]): r for r in runtime}
for r in static:
    k = (r["method"], r["path"])
    if k not in rt: continue
    want = GLOBAL + len(r["groupMiddleware"]) + len(r["routeMiddleware"]) + 1
    if rt[k]["nHandlers"] != want:
        errors.append(f"chain length {k}: runtime {rt[k]['nHandlers']} static {want}")
    # A handler constructor (legacy.X(svc)) registers its returned closure. Its runtime name is
    # "<static>.funcN", or "<caller>.X.funcN" when the compiler inlines the constructor into the router.
    short = r["handler"].rsplit(".", 1)[-1]
    closure = re.search(r"\." + re.escape(short) + r"\.func\d+$", rt[k]["handler"]) is not None
    if rt[k]["handler"] != r["handler"] and not closure:
        errors.append(f"handler {k}: runtime {rt[k]['handler']} static {r['handler']}")
    if r["contract"] is None:
        errors.append(f"no contract for {k} {r['handler']}")
print(f"static={len(static)} runtime={len(runtime)} errors={len(errors)}")
for e in errors: print("ERROR", e)
sys.exit(1 if errors else 0)
PY
