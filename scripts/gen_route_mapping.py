#!/usr/bin/env python3
"""Regenerate doc/refactor/routeMapping.csv from a static route manifest.

Inventory columns and fixture_test_ids (from tests/contract/scenarios) are always
rebuilt; the other migration columns
(adapter .. latest_evidence) are carried over from the existing CSV by
method+path so that progress is never lost. List fields use ';' separators.

Inventory columns describe the current tree as extracted by tests/contract/tools/routeast, which
follows same-package helper functions (Step 7.1). An empty list is written as "none" so that a
blank cell always means "not extracted". doc_operation is rebuilt from doc/swagger/swagger.json.
With --refresh-evidence, latest_evidence of every route is set to <evidence-path> (use it only
after a full gate run that re-verified all routes).

usage: scripts/gen_route_mapping.py <routes.static.json> <evidence-path> [--refresh-evidence]
"""
import csv
import glob
import json
import os
import re
import sys

OUT = os.path.join(os.path.dirname(__file__), "..", "doc", "refactor", "routeMapping.csv")
INVENTORY = ["route_id", "method", "path", "middleware", "handler", "handler_file",
             "bindings", "query_keys", "multipart", "other_writes", "response_helpers",
             "api_exceptions", "session_calls", "service_calls"]
MIGRATION = ["adapter", "application_method", "new_implementation", "generated_repository",
             "fixture_test_ids", "doc_operation", "migration_status", "latest_evidence"]


def short(name):
    return name.replace("wejh-go/app/", "").replace("wejh-go/", "")


def scenario_ids():
    """Map "METHOD /path" -> sorted scenario IDs from tests/contract/scenarios/*.yaml."""
    out = {}
    pattern = os.path.join(os.path.dirname(__file__), "..", "tests", "contract", "scenarios", "*.yaml")
    for f in sorted(glob.glob(pattern)):
        current = None
        for line in open(f, encoding="utf-8"):
            m = re.match(r"^\s*- id: (\S+)", line)
            if m:
                current = m.group(1)
                continue
            m = re.match(r"^\s*routes: \[(.*)\]\s*$", line)
            if m and current:
                for r in m.group(1).split(","):
                    out.setdefault(r.strip(), set()).add(current)
    return {k: sorted(v) for k, v in out.items()}


def doc_operations():
    """Map "METHOD /api/path" -> "summary [x-auth]" from the generated Swagger spec."""
    spec = json.load(open(os.path.join(os.path.dirname(__file__), "..", "doc", "swagger", "swagger.json")))
    out = {}
    for p, ops in spec["paths"].items():
        for m, op in ops.items():
            auth = op.get("x-auth", "public")
            out[f"{m.upper()} {spec['basePath']}{p}"] = f"{op.get('summary', '')} [{auth}]"
    return out


def nonempty(v):
    return v if v else "none"


def binding_summary(bs):
    parts = []
    for b in bs or []:
        fields = ",".join(
            f"{f.get('json') or f.get('form') or f['name']}:{f['type']}"
            + ("!" if "required" in (f.get("binding") or "") else "")
            for f in b.get("fields") or [])
        parts.append(f"{b['call']}({b['type']}{{{fields}}})")
    return ";".join(parts)


def main():
    manifest, evidence = sys.argv[1], sys.argv[2]
    refresh = "--refresh-evidence" in sys.argv[3:]
    docs = doc_operations()
    routes = json.load(open(manifest))
    existing = {}
    if os.path.exists(OUT):
        with open(OUT, newline="") as fh:
            for row in csv.DictReader(fh):
                existing[(row["method"], row["path"])] = row
    ids = scenario_ids()
    rows = []
    # route_id is stable: existing routes keep theirs, new routes get the next free number (older log entries cite ids).
    next_id = max([int(v["route_id"][1:]) for v in existing.values()] + [0]) + 1
    for r in routes:
        prev_row = existing.get((r["method"], r["path"]))
        if prev_row:
            rid = prev_row["route_id"]
        else:
            rid = f"R{next_id:03d}"
            next_id += 1
        c = r["contract"] or {}
        row = {
            "route_id": rid,
            "method": r["method"],
            "path": r["path"],
            "middleware": ";".join(short(m).split(".")[-1] for m in r["groupMiddleware"] + r["routeMiddleware"]),
            "handler": short(r["handler"]),
            "handler_file": c.get("file", ""),
            "bindings": nonempty(binding_summary(c.get("bindings"))),
            "query_keys": nonempty(";".join(c.get("queryKeys") or [])),
            "multipart": "yes" if c.get("multipart") else "no",
            "other_writes": nonempty(";".join(c.get("otherWrites") or [])),
            "response_helpers": nonempty(";".join(c.get("responses") or [])),
            "api_exceptions": nonempty(";".join(c.get("apiExceptions") or [])),
            "session_calls": nonempty(";".join(c.get("sessionCalls") or [])),
            "service_calls": nonempty(";".join(c.get("serviceCalls") or [])),
        }
        prev = existing.get((r["method"], r["path"]))
        for col in MIGRATION:
            row[col] = prev[col] if prev and col in prev else ""
        row["fixture_test_ids"] = ";".join(ids.get(f"{r['method']} {r['path']}", []))
        row["doc_operation"] = docs.get(f"{r['method']} {r['path']}", "")
        if refresh:
            row["latest_evidence"] = evidence
        if not row["migration_status"]:
            row["migration_status"] = "LEGACY"
            row["latest_evidence"] = evidence
        rows.append(row)
    with open(OUT, "w", newline="") as fh:
        w = csv.DictWriter(fh, fieldnames=INVENTORY + MIGRATION, lineterminator="\n")
        w.writeheader()
        w.writerows(rows)
    print(f"wrote {len(rows)} rows to {os.path.normpath(OUT)}")


if __name__ == "__main__":
    main()
