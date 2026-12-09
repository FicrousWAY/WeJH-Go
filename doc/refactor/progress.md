# Refactor Progress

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
| 5.3 group 7 – 7.2 | PENDING | — | — |

- Last passing gate: 5.3-a17 (cumulative gate 76/822/103; perturbation 8/8; route inventory 103/103; generated code unchanged).
- Runtime changes made so far: 76 routes (the whole supplies family,  lost-and-found incl. upload, notices, all /api/user routes, admin user/check, announcement, app list, custom home, lessons, themes, theme permissions, theme preference) on new services + Gen repositories (D-014–D-016); Go 1.24.7, Gin 1.11.0, GORM 1.31.0, sessions 1.0.4, mygo v1.6.11; ndb DB connection; mygo config (conf/config.yaml); nlog logging; no runtime DDL (schema via deploy/sql dbmigrate); release build without jsoniter.
- Current blocker: none.
- Exact next action: Step 5.3 group 7 (external integrations; 27 legacy routes remain), replacing bridges B-002/B-003; migrated slices' old code stays unreachable until 5.4. Open owner questions: Q-004, Q-005.
- Open coverage gaps: G-1 (WeChat success path), G-5 (concurrency), G-6 (logs), G-8 (production schema). G-2, G-3, G-4, G-7 closed (reports/gaps-a1, gaps-a2).

## Resume here (updated 2026-12-09 after 5.3-a17)

Working tree = last passing gate 5.3-a17 plus documentation. Nothing is committed.

1. Read this file, the tail of doc/refactorChangeLog.md and `git status`; confirm `go build ./...`.
2. Start Docker Desktop; run `make verify-legacy-equivalence` (exit 3 = environment invalid, rerun), then `make verify-no-runtime-ddl` and `make verify-schema-baseline`.
3. Next: Step 5.3 group 7 (external integrations), following D-014–D-020 (session via compat currentUser; external calls via injected ports wired to legacy clients, B-003). Every reachability mutation must be observable: make sure a scenario returns at least two rows before relying on an ordering mutation. Also run `make verify-route-inventory` in every batch. `make gen` regenerates dao/ (never edit *.gen.go by hand); `make verify-generated` checks it. Runtime config is now conf/config.yaml (D-009); the schema is owned by deploy/sql (D-011, run tools from that module directory).
