#!/usr/bin/env python3
"""Per-route summary of a full harness report against a route inventory (route check, 2026-12-12).

For every route of the reference inventory: number of steps that called it, how many of them matched between the
reference and the candidate, the business codes / HTTP statuses each side returned, and whether a successful call
(code 1, or the documented 302 redirect) was observed on each side.

usage: scripts/route_check_report.py <routes.static.json> <report.json> <out.md>
"""
import collections
import json
import sys


def outcome(obs):
    """Business code of a JSON envelope, or the HTTP status for non-envelope responses."""
    try:
        code = json.loads(obs.get("body") or "").get("code")
        if code is not None:
            return str(code)
    except (ValueError, AttributeError):
        pass
    return f"HTTP{obs.get('status')}"


def ok(o):
    return o == "1" or o == "HTTP302"


def main():
    routes_path, report_path, out_path = sys.argv[1:4]
    routes = [(r["method"], r["path"]) for r in json.load(open(routes_path))]
    report = json.load(open(report_path))
    stats = collections.defaultdict(lambda: {"steps": 0, "pass": 0, "ref": collections.Counter(), "cand": collections.Counter(), "fails": []})
    for r in report["results"]:
        k = (r.get("method"), r.get("path"))
        s = stats[k]
        s["steps"] += 1
        s["pass"] += 1 if r["pass"] else 0
        s["ref"][outcome(r["ref"])] += 1
        s["cand"][outcome(r["cand"])] += 1
        if not r["pass"]:
            s["fails"].append(f"{r['scenario']} / {r['step']}")
    lines = ["| # | Method | Path | Steps | Matched | Success seen (ref / cand) | Reference outcomes | Candidate outcomes |",
             "| --- | --- | --- | --- | --- | --- | --- | --- |"]
    problems = []
    for i, k in enumerate(routes, 1):
        s = stats.get(k)
        if not s:
            lines.append(f"| {i} | {k[0]} | {k[1]} | 0 | 0 | – | – | – |")
            problems.append(f"{k[0]} {k[1]}: never called")
            continue
        fmt = lambda c: ", ".join(f"{o}×{n}" for o, n in sorted(c.items()))
        rs = "yes" if any(ok(o) for o in s["ref"]) else "no"
        cs = "yes" if any(ok(o) for o in s["cand"]) else "no"
        lines.append(f"| {i} | {k[0]} | {k[1]} | {s['steps']} | {s['pass']} | {rs} / {cs} | {fmt(s['ref'])} | {fmt(s['cand'])} |")
        if s["pass"] != s["steps"]:
            problems.append(f"{k[0]} {k[1]}: {s['steps'] - s['pass']} step(s) differ: " + "; ".join(s["fails"][:5]))
        if cs == "no":
            problems.append(f"{k[0]} {k[1]}: no successful call observed on the candidate")
    with open(out_path, "w") as fh:
        fh.write("\n".join(lines) + "\n")
    print(f"routes={len(routes)} called={sum(1 for k in routes if k in stats)} problems={len(problems)}")
    for p in problems:
        print("PROBLEM", p)


if __name__ == "__main__":
    main()
