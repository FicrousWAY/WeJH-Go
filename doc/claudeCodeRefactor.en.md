# Claude Code Execution Runbook: Compatible WeJH-Go Refactor

## Primary goal

Keep every existing client working without changes, with the same observable HTTP behavior and business side effects. Wrap all legacy endpoints in a compatibility layer that calls the new application API, adopt gbc/mygo, replace AutoMigrate with reviewed SQL plus GORM Gen, and generate API documentation from code.

## Execution directive

When asked to execute this file, implement it in the repository; do not merely produce another plan. Work sequentially through the steps below and continue after successful verification. This file itself does not mean the refactor has already been executed.

This is the English, execution-oriented consolidation of `doc/refactorGbcMygoPlan.md`, including the owner's subsequent requirements. This runbook takes precedence over conflicting migration suggestions in that earlier document. Follow applicable repository instructions and preserve unrelated user changes.

Use English for progress records, implementation reports, and this runbook. **Write the required short comments after Go functions in Chinese.** Existing user-facing messages and protocol field names must retain their original language and spelling.

## Non-negotiable requirements

1. Preserve every legacy method/path, parameter source, validation rule, role/initialization gate, response shape, HTTP status, business code/message, Cookie behavior, and observable side effect.
2. Implement the direction **legacy HTTP endpoint → compatibility adapter → new application API → new service/repository → generated query/model**. The adapter maps results/errors back to the legacy protocol.
3. Use the new application API in-process by default. Do not introduce public `/api/v2` routes or HTTP self-calls unless the owner later requests them. “New API” here means an explicit, typed application boundary reusable by another transport.
4. Keep one source of business logic in the new core. A wrapper that continues calling an old controller is not a completed migration. Temporary legacy-service bridges must be tracked and eliminated before final acceptance.
5. Handwritten, reviewed, versioned SQL is the schema authority. Neither application startup nor code generation may execute AutoMigrate or equivalent schema mutation.
6. Generate persistence models and typed queries with GORM Gen. Keep external request/response DTOs separate from generated persistence types.
7. Generate and publish Swagger from code. Do not maintain Apifox as a second manually edited API specification.
8. After **every atomic implementation step**, verify equivalence against the frozen legacy implementation and run the cumulative regression gate. Do not defer verification until the end of a phase.
9. Record every step, failed attempt, correction, verification result, and blocker in the execution log. Never mark an unexecuted or unavailable check as passed.
10. Add a concise Chinese purpose comment after every project-owned Go function/method. Make generated comments reproducible through generation, not manual edits.

Do not bundle API cleanup, renamed fields, new authentication, new validation rules, dependency-wide modernization, transaction/locking redesign, new constraints, or historical bug fixes into this compatibility refactor. Record discovered issues separately.

## Required architecture

```text
Existing clients
    ↓ identical legacy method/path, body/query/form, Cookie and middleware order
Legacy compatibility adapter
    ├─ decode/validate legacy request exactly as before
    ├─ preserve legacy initialization/auth/role behavior
    ├─ map transport/session data to typed new application input
    ↓ direct Go interface/method call; no HTTP self-call
New application API / use cases
    ↓ one implementation of business rules
New repositories → GORM Gen query/model → existing compatible schema
    ↓ typed result / application error
Legacy adapter → original code/msg/data, status, headers and side effects
```

Transport-specific legacy validation and middleware behavior may remain in the adapter. Business authorization that depends on domain data must remain enforceable by the application service; preserve error precedence and avoid introducing duplicate checks that change results.

Use plain constructors/interfaces and explicit dependency wiring consistent with the existing code. Do not build a generic RPC gateway or require a dependency-injection framework.

Suggested layout, subject to applicable repository naming rules:

```text
cmd/server/                    server startup, signals, shutdown
cmd/gen/                       isolated GORM Gen entry point
register/                      route and dependency assembly
app/compat/legacy/             legacy handlers, DTOs, response/error/session mapping
app/application/               typed new application inputs/results and service interfaces
app/services/                  new implementation of business rules
app/repositories/              handwritten composition over generated queries
dao/model/                     generated persistence models
dao/query/                     generated typed database access
deploy/sql/migrations/         handwritten SQL and migration metadata policy
docs/                          generated Swagger artifacts
tests/contract/                frozen-baseline differential tests and fixtures
scripts/                       reproducible verification entry points
doc/refactor/                  progress, route mapping, reports and decisions
```

Existing packages may remain during migration. Avoid moving all files at once. At completion every retained legacy business route must enter the compatibility boundary and reach the new core; preserve public method/path pairs even when handler names change.

## Frozen reference and known compatibility traps

The inspected legacy commit is `5e35679ec56521fcf945f2d9bf682be0e1b85fc5`. Verify the checkout before proceeding. If relevant uncommitted application changes exist, preserve and explicitly capture them as part of the reference rather than silently ignoring or committing them.

| Concern | Reference to read | Required preservation |
| --- | --- | --- |
| Routes | `config/router/*.go` | `/api` prefix; 103 static method registrations were observed, not a guaranteed future count. Reconcile with actual Gin routes and record middleware separately. |
| Response | `app/utils/jsonResponse.go`, `app/utils/stateCode/codes.go` | `code/msg/data`, success `1`, message `OK`; ordinary business errors usually use HTTP 200 and null data. |
| Exceptions | `app/apiException/apiException.go`, `app/midwares/errHandler.go` | Exact codes/text and precedence; old/new code definitions coexist. Preserve observed unknown-route/method behavior too. |
| Sessions | `config/session/*.go`, `app/services/sessionServices/user.go` | Configured Cookie name (default wejh-session), Path=/api, seven-day lifetime, id key, int value encoding, renewal and deletion behavior. |
| Roles | `app/midwares/*.go`, `app/models/user.go` | Distinct ordinary, ForU, Admin, and StudentAffairsCenter access rules, plus initialized/uninitialized gates. |
| Login variants | `app/controllers/userController/auth.go` | Password, Session and WeChat login payloads differ. Do not silently add/remove fields by sharing one response DTO. |
| JSON tags | `app/models/*.go` and controller DTOs | Mixed ID/id, publishTime/publish_time, and the existing spelling threshhold must remain externally unchanged. |
| Deletion/nulls | `app/models/supplies.go`, `app/models/borrowRecord.go` | Time-based gorm.DeletedAt, Unscoped visibility, nullable borrow/return times and their old JSON conversions. |
| Queries/transactions | `app/services/themeServices`, `app/services/suppliesServices` | Zero-value omission, Save/Updates behavior, stock expressions, existing transaction boundaries, First/Find semantics and paging. |
| External behavior | funnelServices, yxyServices, userCenterServices, circuitBreaker, app/config | Requests, retries/timeouts, failure mapping, Redis keys/TTL, encryption, initialization data, files, probes and graceful shutdown. |
| Time/encoding | `main.go`, `README.md`, actual deployment build | UTC+8 fixed local zone and the deployed JSON encoder/build tags, including jsoniter when used. |
| Existing docs/tests | `doc/apis/*.md`, `.github/workflows/go.yml` | Handwritten API docs are stale in places; no *_test.go files were found during initial inspection. Do not use either as proof of behavioral equivalence. |

## Documentation and allowed tools

Read exact pinned source files before copying patterns. Findings below were verified on 2026-10-29; recheck the selected version before execution.

| Tool/source | Verified capability | Guard |
| --- | --- | --- |
| [gbc](https://github.com/zjutjh/gbc) | `gbc new {app} [path]`, `gbc api <key>` with body/query/header/uri switches | Generate into an isolated reference directory. The inspected new command clones the template through SSH and upgrades mygo to latest; immediately inspect/pin dependencies. |
| [business_code_gen.go](https://github.com/zjutjh/gbc/blob/main/cmd/business_code_gen.go) | `gbc codegen` generates business-status registration | It does not generate ORM models or export Swagger. Do not invent CLI commands. |
| [gbc API template](https://github.com/zjutjh/gbc/blob/main/template/api.template.go) | Generates native mygo metadata | It does not generate swaggo annotations. Adapt the template to the chosen documentation path. |
| [template generator](https://github.com/zjutjh/gbc-template/blob/main/cmd/gen/generate.go) | `go run ./cmd/gen`; NewGenerator → UseDB → GenerateModel → ApplyBasic → Execute | Replace sample table names, tinyint mappings and millisecond soft-delete rules with verified legacy semantics. |
| [Gen configuration](https://gorm.io/gen/dao.html), [field options](https://gorm.io/gen/database_to_structs.html) | Explicit table/model/type mappings | Use a business-table allowlist and a SQL-built development database. |
| [Gen deletion](https://gorm.io/gen/delete.html), [transactions](https://gorm.io/gen/transaction.html) | gorm.DeletedAt/Unscoped and transaction-bound query objects | Preserve existing behavior; do not use a global query inside a transaction. |
| [mygo reply](https://github.com/zjutjh/mygo/blob/main/foundation/reply/reply.go) | Default code/message/data and success code 200 | Do not expose this envelope through legacy routes; retain the compatibility response writer. |
| [mygo database](https://github.com/zjutjh/mygo/tree/main/ndb) | Connection/pool setup without AutoMigrate | Check error translation, datetime precision, local zone and other changed defaults before adoption. |
| [mygo HTTP server](https://github.com/zjutjh/mygo/blob/main/foundation/httpserver/server.go), [session](https://github.com/zjutjh/mygo/tree/main/session) | Gin-based startup and session utilities | Default recovery and session identity/Cookie settings differ. Preserve or explicitly adapt them. |
| [swag](https://github.com/swaggo/swag), [gin-swagger](https://github.com/swaggo/gin-swagger) | `swag init -g main.go -o docs`, Gin UI middleware | Generate actual legacy DTOs, statuses and parameter locations; fixed tool versions only. |
| [native mygo Swagger](https://github.com/zjutjh/mygo/tree/main/swagger) | CM metadata + DocumentHandler produce OpenAPI 3.1 | Envelope is preset to code/message/data; missing CM handlers are skipped; no public envelope override was found. Do not enable unadapted output. |

Inspected snapshots:

```text
gbc          7a54e3d9ee08fa9e2b6c8b9eb554b65ac41d0129
mygo         dcf0370990a8104af063f0a9a367b74c675264be
gbc-template 7c5ff371b99f98ed2581d8b2043fcfb0a307e9ca
```

Current legacy dependencies declare Go 1.22.9, Gin 1.10 and GORM 1.25.12. The inspected mygo/template sources require Go 1.24.7, with Gin 1.11 and GORM 1.31; the template declares mygo v1.6.11 and Gen v0.3.26. Pin actual selected versions; a main snapshot is not necessarily identical to a tag. Upgrade the toolchain as a separately verified step, including CI and build images.

The default documentation decision is **swaggo + gin-swagger**, with custom legacy response DTOs. Use native mygo Swagger only if an explicit recorded decision justifies and implements its compatibility extension; maintain one documentation source, not two.

## Mandatory per-step execution loop

Apply this loop to every numbered step below **and to every smaller mutation batch within it**, including each module/repository/route migration:

1. Select one bounded change and mark it IN_PROGRESS. List affected routes, functions, behavior, files, prerequisites, and baseline fixtures before editing.
2. Read the cited implementation/documentation. Copy verified patterns and implement only the selected change.
3. Add the required short Chinese function comments through the reproducible mechanism where necessary; format changed Go code.
4. Run targeted old-versus-new equivalence cases, compare side effects, then run the cumulative suite covering all inventoried legacy routes. Early harness-building steps must compare the unchanged implementation to its frozen reference before enabling runtime refactoring.
5. Run relevant build/static/schema/generation/documentation/comment checks. A compilation-only result is not behavioral verification.
6. Save commands, exit codes, counts, differences and sanitized evidence. Append the change log and update progress/mapping.
7. On FAIL, fix that batch and rerun all affected gates. Do not update baseline expectations to make the new implementation pass. On unavailable prerequisites, mark BLOCKED/NOT RUN, record the missing input, and do not proceed to dependent mutations. Independent investigation may continue.
8. Only mark PASS when the required checks actually ran and passed. Then take the next bounded change without requesting routine confirmation.

For documentation/comment-only steps, verify syntax/artifacts and rerun the established cumulative behavior gate; do not assume they are exempt. At initial discovery before the harness exists, status is DISCOVERED or BASELINE_PENDING, not a claim of proven equivalence. The first full old-versus-old baseline gate must pass before any runtime change.

Do not deploy, migrate production, send real SMS/WeChat messages, or invoke other real mutating external operations as part of local verification. Use isolated disposable fixtures. If the environment lacks required tooling, a database, or approved test data, report the concrete prerequisite; never substitute a guessed schema or silently skip a check.

## Verification design

Build a frozen legacy binary/source snapshot in an isolated reference location. It must not import edited current-tree business code. Record source revision, relevant initial changes, binary checksum, build tags, dependency versions and fixture version. Run baseline and candidate against separate resettable MySQL schemas, Redis databases/keyspaces, filesystem roots and deterministic external-service stubs.

The old binary may invoke its original AutoMigrate only in its disposable baseline database; do not edit it to modernize behavior. Candidate startup and generation must not execute DDL. Compare business schemas separately from migration-tool metadata.

For each route, cover success and all applicable meaningful failure branches: missing/invalid/zero/false/empty/null input, absent/deleted data, role/session/init state, external failure/timeout, paging, repeat invocation and batch failures. Compare sequences for stateful flows, not just isolated requests. Classify truly inapplicable cases with reasons.

Compare status, JSON key presence, types and values, headers/Cookie attributes, selected database rows, Redis values/TTL behavior, file operations and external call traces. Distinguish missing from null, null from [], zero timestamps from absent values, and no-op updates from writes. Compare JSON structurally rather than depending on object key order. Preserve list ordering behavior and raw encoding where clients rely on it.

Normalize only named nondeterministic fields using field-specific rules: for example, compare timestamp format/zone and allowed timing tolerance, or compare a file URL's structure and referenced content while substituting its generated UUID. Preserve relationships across subsequent requests. Never blanket-ignore data, errors, identifiers or timestamps.

Retain observed legacy bugs as compatibility requirements for this task; record proposed corrections separately. Do not redefine a failing old test or an old unstable behavior as an acceptable new behavior without an explicit, documented scope decision.

Provide reproducible project commands after implementing the harness, for example:

```text
make verify-legacy-equivalence   targeted/full differential cases and side effects
make verify-function-comments   AST-based function-comment audit
make verify-generated           rebuild isolated schema; regenerate; compare outputs
make verify-api-docs            regenerate/validate Swagger and route coverage
make verify-refactor            aggregate required gates with nonzero exit on failure
```

These are **targets to implement**, not existing commands. Define their prerequisites, fixture isolation, cleanup, useful output, and failure exit codes. Never run a placeholder target and report success.

## Change log and resumable state

Continue `doc/refactorChangeLog.md` as an append-only narrative. Do not rewrite failures into successes; add a correction record and retain the original result. Redact secrets and personal data before saving evidence.

Create and maintain:

- `doc/refactor/progress.md`: phase/step/substep status, last passing gate, current blocker and exact next action.
- `doc/refactor/routeMapping.csv`: one row per actual legacy method/path, adapter, application method, new implementation, generated repository, fixture/test IDs, documentation operation, migration status and latest evidence. Split list fields consistently so the CSV is machine-readable.
- `doc/refactor/reports/<step-id>/`: sanitized reports and command results, with fixture and source identifiers. Give each attempt a unique ID.
- `doc/refactor/decisions.md`: selected versions, migration runner/baselining mechanics, schema assumptions, documentation choice and deferred issues.

Use this log entry structure for each atomic batch:

```markdown
### <date/time Asia/Singapore> — <step ID / attempt ID> — <PASS|FAIL|BLOCKED|NOT RUN|DISCOVERED>
- Objective and reason:
- Changed files and functions:
- Affected legacy routes / application methods:
- Reference revision, candidate revision or tree identity, and fixture version:
- Implementation summary, including compatibility mappings:
- Commands executed and exit codes:
- Legacy versus candidate results; test counts and side-effect comparison:
- Evidence paths:
- Differences, failed attempts, corrections and remaining limitations:
- Function-comment and generated-output checks:
- Rollback procedure for this batch:
- Next action:
```

Use actual times in Asia/Singapore. Distinguish fixture setup, tool failures, legacy failures, candidate regressions and unexecuted tests. On resume, read progress, log, latest evidence and working-tree diff before continuing. Re-run stale evidence when the relevant code, dependencies or fixtures changed. Do not auto-commit, push, or deploy merely to create a checkpoint; use file/tree hashes if needed.

## Chinese comments after functions

Apply this requirement to every project-owned Go function declaration and method, including main/init, tests, scripts written in Go, helpers, and generated model/query functions. Annotate changed functions in the same batch, then cover untouched project functions in a dedicated bounded sweep before final acceptance. Exclude external dependencies, module caches, vendored third-party code and frozen baseline snapshots.

Place one short Chinese purpose comment on the function's closing-brace line, normally around 6–20 Chinese characters, using precise wording rather than repeating the name. Preserve existing exported GoDoc and Swagger annotations above the function.

```go
func (a *Adapter) GetAnnouncement(c *gin.Context) {
	// Decode legacy input and invoke the new application method here.
} // 适配旧版公告查询

func mapLegacyError(err error) LegacyError {
	// Preserve the old error code, message and precedence here.
	return LegacyError{}
} // 映射旧版业务错误
```

The example names/types are illustrative; derive actual interfaces from the code. Comments must describe the implementation, not claim an unverified outcome.

For anonymous functions/closures, add a concise Chinese purpose comment at their syntactically valid closing statement. Keep required `)`, `,` and composite-literal delimiters intact; do not insert a line comment that comments out syntax. If several closures share a statement, place separate short comments next to each valid closing delimiter or restructure the statement without changing evaluation order. Audit their association using the Go AST, not a regex that counts the word func.

**Generated functions:** extend the generator template or add an idempotent AST-based postprocessor invoked by the generation command. Derive short meaningful comments from generated operation/method names. Preserve generated-file markers, run gofmt, and verify that two generations produce identical results. Never manually patch generated files after generation.

The AST audit must report missing/empty/non-Chinese trailing purpose comments with file and function positions. Also review wording for accuracy; a generic comment such as “处理函数” everywhere does not satisfy the requirement. If this requirement exposes a syntax/generation conflict, fix the mechanism and rerun verification instead of excluding generated functions.

## Phase 0 — Discover and pin the execution reference

**How this serves the primary goal:** Establish trustworthy source and tool references before changing runtime behavior.

### Step 0.1 — Inspect and initialize records

- Read repository instructions, status/diff, go.mod, startup, routes, controllers, services, models, session/error handling and CI. Reconfirm all known traps above.
- Preserve user changes. Freeze the actual legacy reference and record the inspected commit plus any relevant initial changes.
- Create progress/mapping/report/decision structures and append a discovery entry to the change log. Inventory unknown database/fixture prerequisites immediately.
- **Check:** compare frozen and current relevant source identities; validate inventories/log paths. Mark BASELINE_PENDING until Phase 1 passes; no runtime changes are allowed yet.
- **References:** current `main.go`, `config/router`, `config/database`, `app/midwares`, `go.mod`; original Chinese plan for background.
- **Guard:** do not replace the reference with the evolving candidate or initialize from stale API documents.

### Step 0.2 — Read pinned documentation and select versions

- Read the exact official sources listed above. Select compatible versions of gbc, mygo, template, Gen, Swagger tools, Go, MySQL and Redis.
- Document verified CLI/API signatures and default differences. Generate a reference scaffold only in a separate directory; preserve module name wejh-go in the real project.
- **Check:** record source/version identities and scaffold diff; confirm no application files, schema or behavior changed. Continue with the unchanged baseline setup.
- **Guard:** no invented gbc ORM/Swagger commands, no unreviewed latest dependency upgrade in the application.

## Phase 1 — Build the legacy equivalence gate

**How this serves the primary goal:** Turn “same as the old backend” into repeatable evidence that can gate every later change.

### Step 1.1 — Inventory routes and contracts

- Extract the actual Gin method/path set and separately capture grouping, middleware order and initialization/role rules. Reconcile the initially observed 103 registrations.
- Fill routeMapping with request fields, binding locations, response DTOs/errors, session behavior and required fixtures/tests; keep machine-readable details in adjacent manifests when needed.
- **Check:** every real legacy route has exactly one inventory entry; compare frozen/current inventories and contract extraction. Auxiliary endpoints added later require a named exclusion.
- **References:** copy existing route/DTO/error/session behavior from the source files in the compatibility table.
- **Guard:** do not infer middleware from Routes() alone or merge differing login responses.

### Step 1.2 — Create isolated fixtures and the differential runner

- Build independent old/candidate processes and resettable MySQL, Redis, file and external-service fixtures. Seed both identically, including business initialization/config data.
- Add scenario sequences and side-effect assertions covering every route and relevant role/init/error branch. Add named normalization rules only where unavoidable.
- Implement the initial aggregate verification command. Compare unchanged candidate against frozen old reference before introducing runtime changes.
- **Check:** old-versus-old full suite passes; deliberately perturb a test-only candidate response/side effect and prove the harness fails, then remove the perturbation and rerun. Record coverage gaps as blockers, not successes.
- **Guard:** never replay writes against production or share one mutable fixture store between old and candidate. No baseline overwrite to hide a difference.

## Phase 2 — Introduce the new application boundary and legacy adapters

**How this serves the primary goal:** Preserve the public contract while establishing the required direction from old endpoints into the new implementation.

### Step 2.1 — Add typed application and compatibility boundaries

- Define small module-specific application interfaces/commands/results and errors. Inject dependencies explicitly.
- Extract legacy request/response DTOs and writers, preserving exact fields, empty/null behavior, messages and statuses. Preserve current session/auth middleware initially.
- Add an announcement adapter as the first vertical slice. Initially a clearly marked temporary bridge may call an old service while the new implementation is built; never call an old HTTP handler or loop back through HTTP.
- **Check:** targeted announcement/error cases and the cumulative full suite pass; test that the adapter delegates exactly once with expected input and preserves output/error mappings. Log the temporary bridge as incomplete.
- **References:** existing announcement controller/service, jsonResponse, apiException and session middleware; architecture section above.
- **Guard:** the compatibility layer must not gain database access or duplicate business rules.

### Step 2.2 — Rewire routes without changing public behavior

- Register the adapter for the original method/path once, retaining the original middleware order and route joining semantics. Leave other modules on their old handlers until their own slice is ready.
- Track adapter → application method → current/new implementation in routeMapping.
- **Check:** actual method/path set unchanged; middleware, initialized/uninitialized, unknown-route/method, trailing-slash and Cookie cases match; cumulative suite passes.
- **Guard:** do not add public v2 routes, change POST endpoints into GET/DELETE, or rename existing fields.

## Phase 3 — Adopt the verified gbc/mygo foundation

**How this serves the primary goal:** Introduce the requested engineering foundation while keeping protocol adaptation explicit and tested.

### Step 3.1 — Upgrade the minimum required toolchain and dependencies

- Make one bounded dependency/toolchain change at a time. Pin Go/mygo/Gen/tool versions and update CI/build images consistently.
- Copy verified startup/register patterns selectively from the scaffold. Keep the compatibility response/error path, deployed JSON encoder, signals, five-second shutdown and one probe lifecycle.
- **Check:** build, tests, static checks and full equivalence suite pass after each batch. Verify recovery/error mapping, headers, time zone, startup and shutdown behavior.
- **References:** pinned template, mygo httpserver/reply sources, current main.go and CI.
- **Guard:** framework defaults are not compatibility evidence; avoid unrelated package upgrades.

### Step 3.2 — Introduce foundation components selectively

- Wire actual mygo components where appropriate, starting with connection/log/config assembly after default comparisons. Record which components are adopted and which legacy facilities remain for compatibility.
- Keep existing gin-contrib/sessions unless an isolated migration proves Cookie, Redis serialization, id type, renewal and logout compatibility. Memory sessions cannot be assumed to survive restart or process changes.
- Retain existing external clients/caches until their module is migrated and tested. Avoid two background probes or duplicated effects.
- **Check:** targeted connection/session/config/probe tests plus full equivalence gate after each adopted component; log compared settings and side effects.
- **Guard:** do not claim adoption merely by adding an unused mygo dependency, and do not force incompatible components into the legacy boundary.

## Phase 4 — Establish SQL ownership and eliminate runtime DDL

**How this serves the primary goal:** Make database creation explicit and reproducible while continuing to read/write legacy data correctly.

### Step 4.1 — Capture and review the real schema

- Use SHOW CREATE TABLE/information_schema on an appropriate database copy to verify all business tables, columns, signedness, indexes, PKs, defaults, nullability, collation, engine, time precision and existing constraints.
- Create handwritten numbered baseline SQL under deploy/sql/migrations. Select and pin a SQL runner with documented existing-database baselining/version/checksum mechanics.
- For fresh environments, execute SQL in order. For existing schemas, verify equivalence before registering the baseline; use explicit corrective SQL if needed. Do not execute CREATE TABLE over existing data.
- Preserve business initialization/config/encryption data separately from schema version metadata. Do not add new business seed data or constraints.
- **Check:** disposable fresh schema equals the verified legacy schema; existing-data copy survives baseline adoption; cumulative behavior suite passes. Record environment limitations honestly.
- **References:** real captured DDL, config/database, models as supporting evidence, runner documentation for the selected pinned version.
- **Guard:** if the actual schema is unavailable, do not invent and certify a production baseline from Go models or template DDL.

### Step 4.2 — Remove candidate AutoMigrate

- Remove startup autoMigrate invocation and obsolete runtime migration implementation. Initialize only connections/pools/Ping and schema-version/required-column checks.
- Separate SQL application into development/release tooling. Candidate runtime should operate with appropriate DML access and no DDL grants.
- Keep schema compatible with the frozen old binary for rollback. Do not add automatic destructive down-migrations; plan backup/restore for MySQL DDL.
- **Check:** start candidate with DDL denied and prove success on a compatible schema; incompatible version yields the intended clear startup error; compare schema before/after startup and run cumulative equivalence tests.
- **Guard:** no replacement startup CreateTable/ALTER/AutoMigrate through another library. Any static search must distinguish frozen baseline fixtures from candidate runtime code.

## Phase 5 — Generate persistence code and migrate every business slice

**How this serves the primary goal:** Complete the new core behind all legacy adapters without changing external or database semantics.

### Step 5.1 — Implement deterministic GORM Gen

- Copy the generator lifecycle from the verified template into cmd/gen. Read a dedicated development DSN without importing packages that start the full application or require runtime config in init().
- Connect to a database built from reviewed SQL. Explicitly allowlist business tables; exclude migration metadata and unrelated tables.
- Configure ModelPkgPath/OutPath and types per actual schema. Preserve gorm.DeletedAt, custom enums, unsigned values and defaults; never copy the sample millisecond deleted_at or blanket tinyint mapping.
- Add the Chinese-function-comment generator/postprocessor and audit. Run generation, formatting and the audit as one documented command.
- **Check:** generate twice with no change; compile output; compare generated metadata to the schema; run cumulative equivalence tests. Assert generation did not mutate schema.
- **References:** pinned template generator, Gen configuration/field/delete/transaction docs.
- **Guard:** do not edit generated outputs by hand or serialize generated persistence models as legacy API responses.

### Step 5.2 — Complete the announcement vertical slice

- Implement the new repository using generated query objects and explicit DTO mapping. Preserve limit, query ordering behavior, not-found behavior, updates and timestamps.
- Implement the new application service and connect the announcement adapter to it. Remove its temporary old-service bridge.
- **Check:** targeted success/failure/empty-data and write-side-effect comparisons plus cumulative full regression; routeMapping proves the slice reaches new code and Gen repositories.
- **Guard:** do not introduce new ordering or stronger validation merely because the old behavior seems inconsistent.

### Step 5.3 — Repeat the same bounded loop for all modules

Migrate one use case or small related group at a time, completing the per-step gate after **each** change, in this suggested order:

1. Remaining announcements and app list.
2. Custom home and lessons.
3. Themes, permissions and theme preference.
4. Login, registration, account lifecycle and bindings.
5. Lost-and-found and notices.
6. Personal data, supplies, borrowing, inventory, batch actions and import/export.
7. Electricity, campus card, buses, library, academic-system/funnel calls and remaining external integrations.

For every use case, extract old transport behavior into the adapter, implement typed new application behavior and generated repository access, map results/errors, rewire once, remove the bridge, update mapping, annotate functions, and run the full gate before advancing.

Pay special attention to struct Where zero-value omission versus explicit Eq predicates; Updates/Save/upsert differences; nil slices and nullable timestamps; soft-deleted supplies visible through Unscoped; JSON stored inside string columns; encrypted contact data; stock SQL expressions; theme deletion transaction rollback; existing batch partial-failure semantics; file URLs/content and third-party call ordering/timeouts/cache behavior.

- **Check:** each route has old/new evidence for applicable branches and state transitions; all writes/external calls happen once; no migrated core calls legacy HTTP adapters; all cumulative tests pass after every slice.
- **References:** original controller/service for that use case, its frozen fixtures, generated query API and Gen docs.
- **Guard:** do not “improve” transaction boundaries, concurrency/locking, error precedence, paging or retries as part of migration. Keep deferred fixes separately recorded.

### Step 5.4 — Eliminate remaining bridges and finish function annotations

- Audit the complete routeMapping and call graph. Remove old business implementations and bridge wiring only after replacements pass. Keep the public compatibility layer permanently as the legacy transport boundary.
- Audit all first-party database access paths; final persistence queries must use generated access through the new repositories, with any unavoidable special SQL explicitly justified/tested rather than silently retaining an old service.
- Add trailing Chinese purpose comments to untouched project functions in bounded batches. Generated functions must still be handled by the generator.
- **Check:** no legacy route terminates at an old controller/service bridge, no duplicated business implementation remains, all required functions/closures pass the audit, regeneration stays stable, cumulative behavior suite passes after every cleanup batch.
- **Guard:** deleting old files is not proof of migration; verify reachability and side effects. Do not annotate or alter the frozen reference.

## Phase 6 — Generate accurate Swagger and remove manual Apifox synchronization

**How this serves the primary goal:** Publish a code-derived specification that documents the preserved public contract rather than framework defaults.

### Step 6.1 — Define DTO-backed operation documentation

- Add swaggo annotations above legacy adapter handlers, preserving the short Chinese trailing comments below functions. Document exact parameters, DTO field names/types, required/optional behavior, roles/init states and business error codes.
- Use BasePath=/api with relative @Router paths, or a consistently tested equivalent. Do not duplicate the prefix.
- Document real HTTP statuses. A 200 response can be either success or a business error; describe the envelope and error samples without conflicting @Success 200/@Failure 200 definitions or fabricated 401 responses.
- Explain the real Cookie login flow. Swagger 2.0 does not natively model Cookie authentication; do not label it Bearer/JWT. For browser testing, use same-origin paths that respect the Cookie Path=/api and verify actual behavior. See [Swagger 2 authentication](https://swagger.io/docs/specification/v2_0/authentication/authentication/).
- **Check:** compare every documented operation/schema/example to actual candidate responses and legacy fixtures; full behavior gate passes after annotation/DTO changes.
- **Guard:** code generation cannot infer all business conditions; a generated file is not proof that its content is accurate.

### Step 6.2 — Automate export, UI and coverage checks

- Generate docs using pinned swag init, changing -g to cmd/server/main.go if the entry moved. Mount gin-swagger UI and publish generated JSON/YAML as versioned build artifacts. Keep helper paths out of the original business initialization gate and explicitly configure access.
- Implement spec syntax/reference validation, operation/schema checks and method/path coverage against actual business routes. Missing and surplus operations must fail except named helper exclusions.
- Run deterministic generation checks in CI. Publish to the chosen artifact/documentation destination through the normal release mechanism; local implementation need not deploy it.
- If Apifox remains useful, document consumption of the generated spec URL or a verified import mechanism. Do not edit API definitions in two places.
- **Check:** clean generation reproduces output; route coverage is 100%; Cookie-based browser flow works where supported; cumulative behavior gate proves the docs integration did not alter legacy routes.
- **Guard:** do not keep both mygo.CM and swaggo as independently maintained spec sources.

If the team selects native mygo Swagger instead, first implement and verify an explicit envelope/legacy-error/upload/query compatibility extension. Register all handlers and applicable Cookie middleware, test coverage, and export DocumentHandler output. Its default code/message/data response cannot document code/msg/data correctly. Record this decision and replace the swaggo-specific steps rather than maintaining both systems.

## Phase 7 — Final verification and handoff

**How this serves the primary goal:** Demonstrate end-to-end compatibility, reproducibility and recoverability before declaring the refactor complete.

### Step 7.1 — Run the complete acceptance gate

- Run go build ./..., go test ./..., go vet ./... and deployment-equivalent build-tag checks. Rebuild and re-run the frozen-old/candidate differential suite with clean fixtures.
- Recreate schemas from handwritten SQL, exercise existing-database baselining on a disposable data copy, regenerate models/queries/comments and Swagger, and prove repeatability.
- Verify all routes reach the new core through compatibility adapters; no startup DDL, undocumented bridge, duplicated effect or missing Chinese function comment remains.
- Recheck sessions and role/init matrix, errors, schema/null/default behavior, themes/transactions, supplies/inventory/batches, files/import/export, encryption, external failures, cache/TTL, time zone and graceful shutdown.
- Update CI to use fixed dependencies and the reproducible aggregate gate, replacing implicit dependency mutation such as go get . where appropriate.
- **Check:** all required gates actually pass, route mapping has no incomplete rows, logs contain evidence for every step and failed attempt, and known gaps are resolved. If any mandatory check is BLOCKED/NOT RUN, completion is blocked.
- **Guard:** do not infer full compatibility solely from compilation, a passing mock unit test, unchanged route counts, or generated documentation.

### Step 7.2 — Rehearse rollback and deliver execution evidence

- In an isolated environment rehearse rolling back the application to the frozen binary against the compatible schema and shared-session configuration where applicable; document memory-store limitations and recovery prerequisites.
- Record schema version compatibility, backup/restore procedure, file mounts, probe lifecycle and exact release commands for the operator. Do not execute a production release as a side effect of this runbook.
- Append final results and mark progress complete only if all mandatory gates passed. Supply the route mapping, SQL/generation commands, docs location, log and reports, selected versions, rollback instructions and explicitly deferred issues.
- **Check:** rollback rehearsal and post-rollback legacy scenarios pass; final report matches actual evidence and working-tree changes.
- **Guard:** never promise automatic MySQL DDL rollback or hide an unverified operational prerequisite.

## Definition of done

- Every original public business endpoint is preserved and handled by a legacy compatibility adapter calling the new application API in-process.
- Business logic lives in the new core; temporary legacy bridges and duplicate implementations are removed.
- Full legacy-versus-candidate behavior and side-effect checks pass, with per-step evidence and no unresolved mandatory gaps.
- Application startup and generation perform no DDL; reviewed versioned SQL supports both fresh creation and verified existing-schema adoption.
- GORM Gen persistence code and required Chinese function comments are reproducible, and all project-owned functions meet the comment requirement.
- Swagger accurately covers all legacy business operations and is generated/validated automatically; Apifox is no longer a second manually maintained contract.
- Change log, progress, route mapping, decisions, verification reports and rollback rehearsal are complete and truthful.
