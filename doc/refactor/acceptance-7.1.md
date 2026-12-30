# Step 7.1 acceptance matrix (2026-12-10)

> The step reports named below were removed from the tree on 2026-12-30 (see reports/README.md). They remain in the git
> history: `git show 6436d77:doc/refactor/reports/7.1/<file>`.

Evidence root: `doc/refactor/reports/7.1/` (gate summary `gates.txt`; each gate has its own log and report
directory). A first attempt whose `make` arguments were never split by zsh (no gate actually ran) is kept in
`attempt1-zsh-nosplit/` and is not counted as evidence.

## Required gates

| Runbook item | Command | Result | Evidence |
| --- | --- | --- | --- |
| Build, test, vet (application module) | `go build ./...`, `go vet ./...`, `go test ./...` | PASS | build.log |
| Harness and migration tool modules | `go vet`/`go test` in tests/contract/harness; `go vet`/`go build` in deploy/sql | PASS | build.log (the `sqlmod=1` line is a grep exit status, see the note at its end) |
| Deployment-equivalent builds | linux/amd64 `CGO_ENABLED=0 -trimpath` (candidate release tags: none, D-008); `-tags jsoniter` build and vet | PASS | build.log |
| Frozen legacy vs candidate, clean fixtures | `make verify-swagger` (route coverage, full gate, slow suite, response-based doc check) | PASS: gate 94 scenarios / 1164 steps / 0 failed / 103/103 routes, 8 approved-change steps (Q-004, Q-005, DOCS-UI); slow 7/68; swaggercheck 103 ops, 1221 steps, 0 errors, 8 allowlisted | equivalence/, verify-swagger.log |
| Schemas from handwritten SQL, existing-database baselining on a disposable copy | `make verify-schema-baseline` | PASS | schema/, verify-schema-baseline.log |
| No startup DDL, version refusal | `make verify-no-runtime-ddl` | PASS | no-ddl/, verify-no-runtime-ddl.log |
| Regenerate models/queries/comments, repeatability | `make verify-generated` | PASS | generated/, verify-generated.log |
| Regenerate Swagger, repeatability | `make verify-swagger-generated` | PASS (no diff against the committed doc/swagger) | verify-swagger-generated.log |
| All routes reach the new core through compatibility adapters | `make verify-route-inventory` + comparison with the frozen inventory (5.4-a1) | PASS: static 103 = runtime 103; frozen 103 = candidate 103, 0 errors, 6 reviewed middleware renames, every handler in app/compat/legacy | routes/, routes-compare.txt, ../../routeMapping.csv |
| No missing Chinese function comment | `make verify-function-comments` | PASS: 191 files, 2050 functions, 0 missing | verify-function-comments.log |
| Harness sensitivity | `make verify-harness-sensitivity` | PASS: 8/8 perturbations detected | sensitivity/ |
| Route mapping has no incomplete rows | `scripts/gen_route_mapping.py … --refresh-evidence` | PASS: 103 rows, no empty cell ("none" = extracted and empty) | ../../routeMapping.csv |

## Behavior areas rechecked (all inside the gate above)

| Area | Scenarios |
| --- | --- |
| Sessions, role and init matrix | SWP-001..004 (every route: 200404 by init state, 200503 without session, 200502 for non-admins), USR-001..004, THM-021, ENG/SYS |
| Errors | every documented business code of all 103 operations observed (swaggercheck), except the 8 allowlisted items in swaggerUnverified.csv |
| Schema, NULL and default behavior | FUN-002, USR-004, THM-012, SUP-027, schema baseline |
| Themes and transactions | THM-001..021 (THM-003 delete transaction, THM-005 Q-005 fix) |
| Supplies, inventory, batches | SUP-001..030, CON-001 (20 simultaneous approvals and returns) |
| Files, import, export | LST-020 (upload), SUP-024, SUP-025, SUP-027 (xlsx) |
| Encryption | ADM-040..043, SUP contact decryption paths, USR-020 (re-encryption on password reset) |
| External failures | USR (user center), FUN-020..030 (funnel), YXY-001..012, LIF-002 (dropped connections) |
| Cache and TTL | FUN-022 (room cache), YXY-002/005 (room and consumption caches), session PTTL on every login step |
| Time zone | processes run with TZ=UTC while both binaries force CST (+8); every time field (publish_time, apply_time, …) is compared byte for byte |
| Graceful shutdown | LIF-003, LIF-004 (slow suite) |
| Concurrency (G-5) | CON-001, CON-002; a read-modify-write mutant of the subscription counter is detected (concurrency-mutant.txt: legacy count 11, mutant 2) |

## Known gaps and harness items

| Item | Status |
| --- | --- |
| H-1 sleep not detected | FIXED: the harness compares wall-clock and monotonic elapsed time per step and per run (macOS stops the monotonic clock during sleep); unit test covers the D-040 case |
| G-1 WeChat success path | ACCEPTED by the owner (D-052, 2026-12-12) on unit-level evidence; not differentially verified. The SDK calls the fixed host api.weixin.qq.com; a differential run needs both binaries in a Linux container with a test CA and a TLS-intercepting stub. Mitigation: tests/unit/compatlegacy/wechat_test.go drives both success branches through the injected code-to-openID port and compares the bytes with the frozen legacy literal, cookie attributes, upper-casing and default theme permission. The owner accepted this evidence and the residual risk. |
| G-5 concurrency | CLOSED (CON-001, CON-002, mutation check) |
| G-6 log output | CLOSED by owner decision D-008 (log format and location change; not part of the contract) |
| G-8 production schema | CLOSED by owner decision D-008 (baseline is the legacy AutoMigrate schema; no production copy) |

## CI

`.github/workflows/go.yml` no longer mutates dependencies (`go mod download` + `go mod verify` instead of `go get .`) and runs
gofmt, vet, tests, the release build, the harness and migration-tool modules, the comment audit, the Swagger job and the
`contract-gate` job (`make verify-refactor`, which now aggregates route inventory, verify-swagger, no-runtime-DDL, schema
baseline, generated code, Swagger generation and comments). Every command was run locally and passed. GitHub run 48979924824 on FicrousWAY/WeJH-Go (commit 3075700, push trigger
`refactor/**`, D-053) succeeded on 2026-12-12: build 2m, swagger 1m, contract-gate 7m34s. The contract-gate log shows the
real gate (route inventory 103 = 103, coverage 103/103, gate 94/1164/0 failed with 8 approved-change steps, slow 7/68,
swaggercheck 103 ops 0 errors, schema, no-runtime-DDL and generated checks ALL PASS, comments 2050/0 missing). Evidence:
reports/7.1/github-ci/. The only annotation is GitHub's Node.js 20 deprecation notice for actions/checkout@v4,
setup-go@v5 and upload-artifact@v4 (they run on Node.js 24 for now).
