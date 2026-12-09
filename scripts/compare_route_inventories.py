#!/usr/bin/env python3
"""Compare a frozen and a candidate route inventory (outputs of scripts/route_inventory.sh).

Fails when the public method/path set, the group/route middleware order or the runtime handler-chain
length differ. Handler names are allowed to change (adapters replace controllers) and are listed.

usage: scripts/compare_route_inventories.py <frozen-dir> <candidate-dir>
"""
import json
import sys


def load(d):
    static = {(r["method"], r["path"]): r for r in json.load(open(f"{d}/routes.static.json"))}
    runtime = {}
    for line in open(f"{d}/routes.runtime.jsonl"):
        if line.strip():
            r = json.loads(line)
            runtime[(r["method"], r["path"])] = r
    return static, runtime


fs, fr = load(sys.argv[1])
cs, cr = load(sys.argv[2])
errors, changed = [], []
for k in sorted(set(fs) | set(cs)):
    if k not in fs or k not in cs:
        errors.append(f"route set differs: {k} frozen={k in fs} candidate={k in cs}")
        continue
    if fs[k]["groupMiddleware"] != cs[k]["groupMiddleware"] or fs[k]["routeMiddleware"] != cs[k]["routeMiddleware"]:
        errors.append(f"middleware differs: {k}")
    if fr[k]["nHandlers"] != cr[k]["nHandlers"]:
        errors.append(f"handler chain length differs: {k} {fr[k]['nHandlers']} vs {cr[k]['nHandlers']}")
    if fs[k]["handler"] != cs[k]["handler"]:
        changed.append(f"{k[0]} {k[1]}: {fs[k]['handler']} -> {cs[k]['handler']}")
print(f"routes frozen={len(fs)} candidate={len(cs)} errors={len(errors)} handlerChanges={len(changed)}")
for c in changed:
    print("HANDLER", c)
for e in errors:
    print("ERROR", e)
sys.exit(1 if errors else 0)
