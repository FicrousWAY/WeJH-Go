# Refactor Progress

> Evidence folders of finished steps were removed from the tree on 2026-12-30; see reports/README.md.

Status vocabulary: PASS, FAIL, BLOCKED, NOT RUN, DISCOVERED, BASELINE_PENDING, IN_PROGRESS, PENDING.

| Step | Status | Last attempt | Evidence |
| --- | --- | --- | --- |
| 0.1 Inspect and initialize records | PASS (baseline gate passed in 1.2-a2) | 0.1-a1 | reports/0.1-a1 |
| 0.2 Pinned docs and versions | PASS | 0.2-a1 | reports/0.2-a1, decisions.md |
| 1.1 Route and contract inventory | PASS | 1.1-a1 | reports/1.1-a1, routeMapping.csv |
| 1.2 Fixtures and differential runner | PASS | 1.2-a2 | reports/1.2-a1, reports/1.2-a2 |
| 2.1 Announcement boundary + adapter | PASS (bridge B-001 open) | 2.1-a1 | reports/2.1-a1 |
| 2.2 Rewire announcement routes | PASS (bridge B-001 open) | 2.2-a1 | reports/2.2-a1 |
| 3.1 Toolchain and dependencies | PASS (Go 1.24.7, Gin 1.11.0, GORM 1.31.0, mygo v1.6.11) | 3.1-a4 | reports/3.1-a1..a4 |
| 3.2 Adopt mygo components | PASS (ndb, config, nlog; D-007, D-009, D-010) | 3.2-a3 | reports/3.2-a1..a3 |
| 4.1 SQL baseline and runner | PASS (legacy-created schema per D-008; D-011) | 4.1-a1 | reports/4.1-a1 |
| 4.2 Remove candidate AutoMigrate | PASS | 4.2-a1 | reports/4.2-a1 |
| 5.1 GORM Gen | PASS (D-013) | 5.1-a1 | reports/5.1-a1 |
| 5.2 Announcement slice on Gen (B-001 removed) | PASS (D-014) | 5.2-a1 | reports/5.2-a1 |
| 5.3 group 1 App list on Gen (+ routedump fix) | PASS | 5.3-a1 | reports/5.3-a1 |
| 5.3 group 2 Custom home + lessons on Gen | PASS (D-015) | 5.3-a2 | reports/5.3-a2 |
| 5.3 group 3 Themes, permissions (a3) + theme preference (a4) on Gen | PASS (D-016) | 5.3-a3, 5.3-a4 | reports/5.3-a3, reports/5.3-a4 |
| 5.3 group 4 batch a5 Session lookup + user info on Gen | PASS (D-017) | 5.3-a5 | reports/5.3-a5 |
| 5.3 group 4 batch a6 Login routes on Gen | PASS (D-018) | 5.3-a6 | reports/5.3-a6 |
| 5.3 group 4 batch a7 Registration + account lifecycle on Gen | PASS (D-019) | 5.3-a7 | reports/5.3-a7 |
| 5.3 group 4 batch a8 Bindings on Gen (group 4 complete) | PASS (D-020) | 5.3-a8 | reports/5.3-a8 |
| 5.3 group 5 batch a9 Notices on Gen | PASS (D-021) | 5.3-a9 | reports/5.3-a9 |
| 5.3 group 5 batch a10 Lost-and-found records on Gen | PASS (D-022) | 5.3-a10 | reports/5.3-a10 |
| 5.3 group 5 batch a11 Image upload (group 5 complete) | PASS (D-023) | 5.3-a11 | reports/5.3-a11 |
| 5.3 group 6 batch a12 Supplies Q&A on Gen | PASS (D-024) | 5.3-a12 | reports/5.3-a12 |
| 5.3 group 6 batch a13 Personal info on Gen | PASS (D-025) | 5.3-a13 | reports/5.3-a13 |
| 5.3 group 6 batch a14 Supplies on Gen | PASS (D-026) | 5.3-a14 | reports/5.3-a14 |
| 5.3 group 6 batch a15 User borrowing on Gen | PASS (D-027) | 5.3-a15 | reports/5.3-a15 |
| 5.3 group 6 batch a16 Admin borrow records on Gen | PASS (D-028) | 5.3-a16 | reports/5.3-a16 |
| 5.3 group 6 batch a17 Import/export (group 6 complete) | PASS (D-029) | 5.3-a17 | reports/5.3-a17 |
| 5.3 group 7 batch a18 School bus admin on Gen (+ -buildvcs=false) | PASS (D-030) | 5.3-a18 | reports/5.3-a18 |
| 5.3 group 7 batch a19 System configuration (B-002 retired) | PASS (D-031) | 5.3-a19 | reports/5.3-a19 |
| 5.3 group 7 batch a20 Academic system + library | PASS (D-032) | 5.3-a20 | reports/5.3-a20 |
| 5.3 group 7 batch a21 yxy integrations (Step 5.3 complete: 103/103 routes migrated) | PASS (D-033) | 5.3-a21 | reports/5.3-a21 |
| Skeleton S1 External service hosts loaded explicitly (gbc-template plan) | PASS (D-034) | S1 | reports/S1 |
| Skeleton S2 Entry via command.Execute, register.Boot/Server/Command | PASS (D-035) | S2 | reports/S2 |
| Skeleton S3 Routes and dependencies in register/ | PASS (D-036) | S3 | reports/S3 |
| Skeleton S4 Cron registration, startup notes (gbc-template skeleton complete) | PASS (D-037) | S4 | reports/S4 |
| 5.4 batch a1 Middlewares in compat layer | PASS (D-038) | 5.4-a1 | reports/5.4-a1 |
| 5.4 batch a2 Unreachable legacy code removed (30 packages) | PASS (D-039) | 5.4-a2 | reports/5.4-a2 |
| 5.4 batch a3 HTTP clients in app/infrastructure | PASS (D-040) | 5.4-a3 | reports/5.4-a3 |
| 5.4 batch a4 Trailing comments complete (0 missing) | PASS (D-041) | 5.4-a4 | reports/5.4-a4 |
| 5.4 batch a5 app/models retired | PASS (D-042) | 5.4-a5 | reports/5.4-a5 |
| Step 5.4 complete | PASS (D-043) | 5.4 | reports/5.4-a1…a5 |
| 6.1 batch b1 Swagger pipeline, swaggercheck, system group (3 ops) | PASS (D-044) | 6.1-b1 | reports/6.1-b1 |
| 6.1 batch b2 User group (13 ops), guard sweeps, unverified allowlist | PASS (D-045) | 6.1-b2 | reports/6.1-b2 |
| 6.1 batch b3 Func query group (21 ops) | PASS (D-046) | 6.1-b3 | reports/6.1-b3 |
| 6.1 batch b4 Func content group (14 ops), nullable list envelopes | PASS (D-047) | 6.1-b4 | reports/6.1-b4 |
| 6.1 batch b5 Admin/ForU/StuAC/init (52 ops), role sweep; Step 6.1 complete (103/103 documented) | PASS (D-048) | 6.1-b5 | reports/6.1-b5 |
| Q-004/Q-005 fixes (owner decision) with approved-change harness support | PASS (D-049) | 6.2 | reports/6.2-q, reports/6.2 |
| 6.2 Swagger UI (dev/test only), generation and coverage checks, CI job | PASS (D-050) | 6.2 | reports/6.2 |
| 7.1 Complete acceptance gate (all local gates PASS; H-1 fixed; G-5 closed; route mapping complete; CI updated) | PASS (D-051–D-053; GitHub run 48979924824) | 7.1 | reports/7.1, acceptance-7.1.md |
| Route check vs upstream main; busconfig ported; reference = upstream main 92391c7 | PASS (D-055) | upstream-sync | reports/route-check, reports/upstream-sync |
| 7.2 Rollback rehearsal (candidate → legacy → candidate on shared data, 18/18), operations runbook, final report | PASS (D-054) | 7.2 | reports/7.2, operations.md, final-report.md |
| Architecture and performance pass (owner request 2026-12-30): lookup indexes (schema version 2), fewer round trips, shared HTTP pool, no globals, module boundaries tested, unused modules removed | PASS (D-056) | architecture | reports/architecture, reports/perf |
| Q-007 fix (owner decision): a database error no longer clears the session | PASS (D-057) | q-007 | reports/q-007 |

- Last passing gate: q-007 (reference upstream main 92391c7: gate 97/1206/104 with 16 approved-change steps, slow 7/68, swaggercheck 104 ops 0 errors, schema, no-DDL, generated, sensitivity 14/14, rollback rehearsal 18/18).
- Runtime changes made so far: all 103 routes run through app/compat/legacy adapters -> app/application services -> Gen repositories / integration adapters (D-014–D-033); Go 1.24.7, Gin 1.11.0, GORM 1.31.0, sessions 1.0.4, mygo v1.6.11; ndb DB connection; mygo config (conf/config.yaml); nlog logging; no runtime DDL (schema via deploy/sql dbmigrate); release build without jsoniter.
- Current blocker: none. Refactor complete (2026-12-12).
- Exact next action: none open; commit when the owner asks. Release needs `dbmigrate adopt` followed by `dbmigrate up` (operations.md section 2).
- Open coverage gaps: none open. G-1 accepted by the owner on unit-level evidence (D-052). G-5 closed (CON-001/002), G-6 and G-8 closed by D-008, G-2/3/4/7 closed earlier. H-1 fixed (D-051).

## Resume here (updated 2026-12-09 after Step 5.4)

Working tree = commit 8652eb1 (branch refactor/gbc-mygo-gen, pushed): everything through Step 5.4 is committed.

1. Read this file, the tail of doc/refactorChangeLog.md and `git status`; confirm `go build ./...`.
2. Start Docker Desktop; run `make verify-legacy-equivalence` (exit 3 = environment invalid, rerun), then `make verify-no-runtime-ddl` and `make verify-schema-baseline`.
3. Next: Step 5.4, building on D-014–D-020 (session via compat currentUser; external calls via injected ports wired to legacy clients, B-003). Every reachability mutation must be observable: make sure a scenario returns at least two rows before relying on an ordering mutation. Also run `make verify-route-inventory` in every batch. `make gen` regenerates dao/ (never edit *.gen.go by hand); `make verify-generated` checks it. Runtime config is now conf/config.yaml (D-009); the schema is owned by deploy/sql (D-011, run tools from that module directory).
