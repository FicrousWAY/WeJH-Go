# WeJH-Go compatible refactor: final report (Step 7.2, 2026-12-12)

> Reports of individual steps (for example reports/7.1, reports/7.2 and reports/upstream-sync) were removed from the tree on
> 2026-12-30 and remain in the git history; reports/README.md lists what is kept and how to read the rest.

Branch `refactor/gbc-mygo-gen` (fork FicrousWAY/WeJH-Go). Reference: the original repository's main, zjutjh/WeJH-Go 92391c7 (D-055; until 2026-12-12 the frozen commit 5e35679, which lacked `POST /api/admin/set/busconfig`). No production release,
production migration or real external call was made; all evidence comes from disposable fixtures and CI.

## Definition of done

| Requirement | Status | Evidence |
| --- | --- | --- |
| Every public business endpoint preserved, served by a compat adapter calling the new application API in-process | MET | routeMapping.csv (104 rows, every handler in app/compat/legacy); route inventory vs upstream main 104/104 (reports/upstream-sync/routes-compare.txt) |
| Business logic in the new core; bridges and duplicates removed | MET | D-043 (app/controllers, app/services, app/midwares, app/config, app/models removed) |
| Full legacy-vs-candidate behavior and side-effect checks pass, per-step evidence, no unresolved mandatory gap | MET | reports/upstream-sync (gate 95/1178/104 with no differences against upstream main; 8 approved changes Q-004/Q-005/DOCS-UI); reports/7.1 and GitHub run 48979924824 for the earlier reference; G-1 accepted by the owner (D-052), other gaps closed (acceptance-7.1.md) |
| No DDL at startup or generation; versioned SQL supports fresh creation and verified adoption | MET | reports/7.1/no-ddl, reports/7.1/schema, deploy/sql (D-011) |
| Gen code and Chinese function comments reproducible; all project functions commented | MET | reports/7.1/generated (two regenerations identical), comments 2050/0 missing |
| Swagger covers all business operations, generated and validated automatically; Apifox not a second contract | MET | doc/swagger (104/104), swaggercheck 0 errors, CI swagger job, api.md import note (D-044–D-050) |
| Change log, progress, route mapping, decisions, reports and rollback rehearsal complete and truthful | MET | doc/refactorChangeLog.md, progress.md, decisions.md D-001–D-055, reports/, reports/7.2 |

## Deliverables

- Route mapping: `doc/refactor/routeMapping.csv` (regenerate with `go run ./tests/contract/tools/routeast . > routes.json`
  and `scripts/gen_route_mapping.py routes.json <evidence> [--refresh-evidence]`).
- SQL and generation: `deploy/sql/migrations` + `dbmigrate up|version|check|adopt`; `make gen` and `make verify-generated`.
- API docs: `doc/swagger/swagger.json|yaml`, `doc/swagger/md/api.md`; `make swagger`, `make verify-swagger`; UI at
  `/api/swagger/index.html` in dev/test only; CI artifact `swagger-<sha>`.
- Gates: `make verify-refactor` (aggregate), `make verify-harness-sensitivity`; CI workflow `.github/workflows/go.yml`.
- Operations: `doc/refactor/operations.md` (release, rollback, roll-forward, backup/restore, file mounts, probes, versions).
- Acceptance matrices: `doc/refactor/acceptance-7.1.md`; this file for 7.2.

## Rollback rehearsal (Step 7.2)

`.refactor/bin/harness -rehearse-rollback -ref legacy.bin -cand candidate.bin -out <dir>` runs three phases on one
database and one Redis: candidate (dbmigrate schema, DML-only account) → frozen legacy (AutoMigrate at start) →
candidate again. Result (reports/7.2/rehearsal): 18/18 checks pass. Legacy started on the candidate's database; its
AutoMigrate changed no business column or index, wrote no data and left `schema_migrations` untouched. Sessions crossed
the switch in both directions, every read was byte-identical across each switch and saw the other side's writes, both
binaries could write after switching, and every stop was graceful (exit 0).

## Owner decisions taken during the refactor (selection)

D-008 (versions, schema strategy, logs), D-049 (fix Q-004/Q-005), D-050 (Swagger only outside production, no
/api/health), D-052 (accept unit-level evidence for G-1), D-053 (CI on refactor branches).

## Explicitly deferred or accepted

- G-1: WeChat Code2Session success path is unit-tested only (accepted, D-052).
- Q-002: production MySQL version, time zone and a production data copy were never provided; the baseline is the
  legacy AutoMigrate schema (D-008). Check before release.
- Q-003 and Q-006: legacy behaviors kept on purpose (session name lower-casing and Redis DB; theme type case handling).
- Legacy defects that are preserved on purpose and pinned by scenarios remain documented in decisions.md (for
  example in D-016: duplicate theme permission rows collapse on delete, and read endpoints create default permission
  rows lazily); only Q-004 and Q-005 (D-049) and later Q-007 (D-057) were fixed.
- GitHub's Node.js 20 deprecation notice for actions/checkout@v4, setup-go@v5 and upload-artifact@v4: bump the
  action versions in a later change.
- Publishing the docs to a site was not chosen; the committed doc/swagger and the CI artifact are the publication.

## Update 2026-12-12: reference moved to the original repository's main (D-055)

A route check against zjutjh/WeJH-Go `main` (reports/route-check) found one route added upstream after the freeze:
`POST /api/admin/set/busconfig` (PR #119). It is now ported (`legacy.SetBusConfig` → `sysconfig.Store.SetBusConfigURL`),
documented, swept by SWP-001/003/004 and tested by ADM-044, and the gate reference is upstream main 92391c7. All gates
pass against it (reports/upstream-sync): 104/104 routes, gate 95/1178 with no differences, slow 7/68, swaggercheck 104
operations 0 errors, route inventory 104/104, schema, no-DDL, generated, comments, sensitivity 8/8, and the rollback
rehearsal 18/18 with the upstream main binary.

## Update 2026-12-30: architecture and performance pass (D-056)

The owner asked for a re-check against the original requirements, a simpler and better decoupled architecture, and the
lowest possible query and request cost. Differences from the state described above: the schema version is 2 (indexes
only), global clients are gone, and external clients share one HTTP connection pool.

### Audit against the runbook's non-negotiable requirements

| # | Requirement | Result | Evidence |
| --- | --- | --- | --- |
| 1 | Methods, paths, validation, codes, bodies, cookies and side effects preserved | MET | full gate against upstream main: 97 scenarios, 1206 steps, 0 differences, 104/104 routes; slow suite 7/68; 16 owner-approved change steps (Q-004, Q-005, Q-007, Swagger UI) |
| 2 | Legacy endpoint → adapter → application API → repository → generated query | MET | tests/unit/architecture fails on any import against this direction |
| 3 | In-process application API, no new public routes | MET | route inventory static 104 = runtime 104 = upstream main 104 |
| 4 | One source of business logic, no bridges | MET | no legacy service package is left; each table is used by exactly one repository (tested) |
| 5 | Handwritten versioned SQL; no runtime DDL | MET | migrations 000001 and 000002; the app runs with a DML-only account and refuses versions 1 and 3 |
| 6 | GORM Gen models and queries, separate DTOs | MET | regeneration is byte-identical; adapters cannot import dao/ (tested) |
| 7 | Swagger generated from code | MET | regeneration gives no diff; 104 operations match the observed responses, 0 errors |
| 8 | Equivalence checked after every step | MET | one gate run per batch (database, structure, queries, clients, request context) |
| 9 | Every attempt, failure and correction recorded | MET | doc/refactorChangeLog.md |
| 10 | Chinese purpose comment on every Go function | MET | comment audit: 0 missing |

The runbook forbids mixing redesign into the compatibility refactor. The owner's request authorizes this pass, and its
only non-code change is the index migration.

### Measured result

Upstream main → this build, on the same machine and data (50,000 users; tables scaled to match), 20 ms simulated delay
for external services. Raw data: `doc/refactor/reports/perf/`; repeat with `harness -bench <label>`.

| Endpoint | p50 ms | p95 ms at 32 concurrent | requests/s | SQL round trips | rows read | Redis commands |
| --- | --- | --- | --- | --- | --- | --- |
| `/info` | 1.63 → 0.42 | 8.0 → 3.1 | 4735 → 18019 | 0 → 0 | 0 → 0 | 10 → 2 |
| `/announcement` | 0.57 → 0.49 | 8.6 → 11.9 | 6106 → 7723 | 2 → 1 | 10 → 10 | 1 → 1 |
| `/applist` | 0.56 → 0.35 | 7.9 → 3.3 | 6776 → 14646 | 2 → 1 | 0 → 0 | 1 → 1 |
| `/user/login` | 32.04 → 23.23 | 74.3 → 36.0 | 596 → 1242 | 2 → 1 | 25006 → 1 | 4 → 2 |
| `/user/login/session` | 1.46 → 0.90 | 9.6 → 4.4 | 4467 → 9636 | 2 → 1 | 1 → 1 | 6 → 3 |
| `/user/info` | 1.01 → 0.58 | 8.9 → 4.3 | 5292 → 11925 | 2 → 1 | 1 → 1 | 4 → 2 |
| `/user/theme` | 1.59 → 0.71 | 18.0 → 8.7 | 2124 → 8017 | 7 → 2 | 2 → 2 | 4 → 2 |
| `/func/lesson/get` | 14.43 → 0.71 | 157.2 → 3.9 | 321 → 10077 | 4 → 2 | 50001 → 2 | 4 → 2 |
| `/func/home/get` | 5.01 → 0.72 | 63.7 → 5.1 | 894 → 9210 | 4 → 2 | 25001 → 2 | 4 → 2 |
| `/func/theme/get` | 9.70 → 0.90 | 110.2 → 5.2 | 432 → 8035 | 8 → 3 | 50007 → 6 | 4 → 2 |
| `/func/information` | 1.89 → 1.11 | 23.0 → 17.3 | 2084 → 2726 | 1 → 1 | 200 → 200 | 3 → 2 |
| `/func/lost` | 2.97 → 1.04 | 26.6 → 14.2 | 1787 → 3029 | 4 → 2 | 10010 → 1010 | 3 → 2 |
| `/supplies-borrow/borrow` | 8.31 → 0.98 | 51.3 → 7.5 | 755 → 6366 | 26 → 3 | 10239 → 26 | 4 → 2 |
| `/supplies-borrow/supplies` | 0.92 → 0.55 | 9.7 → 4.4 | 5185 → 11136 | 2 → 1 | 6 → 6 | 3 → 2 |
| `/func/zf/classtable` | 24.03 → 22.70 | 34.7 → 26.2 | 1268 → 1305 | 2 → 1 | 1 → 1 | 4 → 2 |
| `/func/card/balance` | 47.31 → 21.96 | 64.8 → 27.2 | 691 → 1369 | 2 → 1 | 1 → 1 | 4 → 2 |
| `/func/electricity/balance` | 23.82 → 23.17 | 29.9 → 29.3 | 1306 → 1213 | 2 → 1 | 1 → 1 | 4 → 2 |
| `/electricity/subscription` | 14.25 → 1.85 | 346.2 → 6.7 | 104 → 6621 | 8 → 3 | 74997 → 3 | 4 → 2 |
| `/stuac/record` | 24.24 → 4.72 | 247.2 → 202.5 | 184 → 232 | 88 → 5 | 30972 → 20496 | 25 → 2 |
| `/stuac/supplies` | 1.82 → 0.85 | 23.5 → 7.0 | 2027 → 6835 | 6 → 2 | 8 → 7 | 5 → 2 |
| `/foru/lost` | 3.80 → 1.50 | 43.4 → 51.3 | 998 → 1395 | 8 → 3 | 10012 → 1011 | 5 → 2 |
| `/admin/user/status` | 9.38 → 0.86 | 96.1 → 4.4 | 569 → 9032 | 4 → 2 | 25007 → 2 | 4 → 2 |
| `/stuac/supplies-export` | 101.38 → 7.88 | 644.0 → 98.5 | 117 → 481 | 406 → 3 | 10418 → 10220 | 206 → 3 |

- The concurrent p95 column comes from 480 requests and is noisy. `/announcement` and `/foru/lost` looked slower there, so
  they were repeated with 3000 requests: `/announcement` 8.4 → 4.0 ms, `/foru/lost` 36.7 → 29.7 ms. `/func/electricity/balance`
  is on par with legacy (25.1 and 26.3 ms); almost all of its time is the external service.
- Endpoints that call an external service cannot be faster than that service (20 ms here).
- The admin record list still counts all matching records through a join on every page (5 ms alone, about 200 ms at
  32 concurrent). It is an administrator page, and the total is part of the response, so it was left as is.
- Local numbers show relative cost. Production latency also depends on the network between the services; there the gain
  is larger where round trips were removed.

### Owner decision after this pass

- Q-007 is fixed (D-057): a temporary database error during the user lookup no longer logs the user out. The response is
  unchanged; the session is cleared only when the user does not exist.

### Before release

- Release needs one more step than before: `dbmigrate adopt`, then `dbmigrate up` (operations.md section 2).
