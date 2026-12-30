# Verification reports

Only the reports that are still used are kept here:

| Path | Content | Used by |
| --- | --- | --- |
| `architecture/`, `q-007/` | latest full verification of the current build (D-056, D-057) | final-report.md, routeMapping.csv |
| `perf/` | benchmark data: upstream main, before and after D-056 | final-report.md, migration 000002 |
| `route-check/` | comparison with the original repository; `routes-upstream-main/` is the route baseline | `scripts/compare_route_inventories.py` |
| `4.1-a1/captured-ddl.sql` | the legacy schema as captured from MySQL | migration 000001 (released, so its comment cannot change) |

The reports of the individual refactoring steps (0.1 to 7.2, S1 to S4, upstream-sync, reviews and gap checks) and all raw
logs were removed on 2026-12-30 at the owner's request. Their results are recorded in `doc/refactorChangeLog.md`. Older
documents still name them as evidence; every file remains in the git history:

```bash
git show 6436d77:doc/refactor/reports/<path>
```

New runs write to `.refactor/runs/`, which git ignores. Copy a summary here only when a document needs it.
