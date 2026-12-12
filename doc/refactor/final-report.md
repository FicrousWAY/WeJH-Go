# WeJH-Go compatible refactor: final report (Step 7.2, 2026-12-12)

Branch `refactor/gbc-mygo-gen` (fork FicrousWAY/WeJH-Go). Frozen reference: commit 5e35679. No production release,
production migration or real external call was made; all evidence comes from disposable fixtures and CI.

## Definition of done

| Requirement | Status | Evidence |
| --- | --- | --- |
| Every public business endpoint preserved, served by a compat adapter calling the new application API in-process | MET | routeMapping.csv (103 rows, every handler in app/compat/legacy); route inventory vs frozen 103/103 (reports/7.1/routes-compare.txt) |
| Business logic in the new core; bridges and duplicates removed | MET | D-043 (app/controllers, app/services, app/midwares, app/config, app/models removed) |
| Full legacy-vs-candidate behavior and side-effect checks pass, per-step evidence, no unresolved mandatory gap | MET | reports/7.1 (gate 94/1164/103 with no differences; 8 approved changes Q-004/Q-005/DOCS-UI), GitHub run 48979924824; G-1 accepted by the owner (D-052), other gaps closed (acceptance-7.1.md) |
| No DDL at startup or generation; versioned SQL supports fresh creation and verified adoption | MET | reports/7.1/no-ddl, reports/7.1/schema, deploy/sql (D-011) |
| Gen code and Chinese function comments reproducible; all project functions commented | MET | reports/7.1/generated (two regenerations identical), comments 2050/0 missing |
| Swagger covers all business operations, generated and validated automatically; Apifox not a second contract | MET | doc/swagger (103/103), swaggercheck 0 errors, CI swagger job, api.md import note (D-044–D-050) |
| Change log, progress, route mapping, decisions, reports and rollback rehearsal complete and truthful | MET | doc/refactorChangeLog.md, progress.md, decisions.md D-001–D-054, reports/, reports/7.2 |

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
  rows lazily); only Q-004 and Q-005 were fixed (D-049).
- GitHub's Node.js 20 deprecation notice for actions/checkout@v4, setup-go@v5 and upload-artifact@v4: bump the
  action versions in a later change.
- Publishing the docs to a site was not chosen; the committed doc/swagger and the CI artifact are the publication.
