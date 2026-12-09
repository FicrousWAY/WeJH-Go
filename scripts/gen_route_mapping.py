#!/usr/bin/env python3
"""Regenerate doc/refactor/routeMapping.csv from a static route manifest.

Inventory columns and fixture_test_ids (from tests/contract/scenarios) are always
rebuilt; the other migration columns
(adapter .. latest_evidence) are carried over from the existing CSV by
method+path so that progress is never lost. List fields use ';' separators.

usage: scripts/gen_route_mapping.py <routes.static.json> <evidence-path>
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
    routes = json.load(open(manifest))
    existing = {}
    if os.path.exists(OUT):
        with open(OUT, newline="") as fh:
            for row in csv.DictReader(fh):
                existing[(row["method"], row["path"])] = row
    ids = scenario_ids()
    rows = []
    for i, r in enumerate(routes, 1):
        c = r["contract"] or {}
        row = {
            "route_id": f"R{i:03d}",
            "method": r["method"],
            "path": r["path"],
            "middleware": ";".join(short(m).split(".")[-1] for m in r["groupMiddleware"] + r["routeMiddleware"]),
            "handler": short(r["handler"]),
            "handler_file": c.get("file", ""),
            "bindings": binding_summary(c.get("bindings")),
            "query_keys": ";".join(c.get("queryKeys") or []),
            "multipart": "yes" if c.get("multipart") else "no",
            "other_writes": ";".join(c.get("otherWrites") or []),
            "response_helpers": ";".join(c.get("responses") or []),
            "api_exceptions": ";".join(c.get("apiExceptions") or []),
            "session_calls": ";".join(c.get("sessionCalls") or []),
            "service_calls": ";".join(c.get("serviceCalls") or []),
        }
        prev = existing.get((r["method"], r["path"]))
        for col in MIGRATION:
            row[col] = prev[col] if prev and col in prev else ""
        row["fixture_test_ids"] = ";".join(ids.get(f"{r['method']} {r['path']}", []))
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
