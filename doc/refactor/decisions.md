# Refactor Decisions

Decisions are append-only; supersede an entry with a new dated entry instead of editing it.

## D-001 (2026-10-29) Frozen legacy reference

- Reference commit `5e35679ec56521fcf945f2d9bf682be0e1b85fc5`, tree `d87a61a0fb26283141f5ce5379583fcbeca7c46b`. No uncommitted application changes existed at start (only the three untracked runbook documents).
- Snapshot: `git archive` into `.refactor/legacy-ref/5e35679/` (git-ignored; reproducible from the commit). It is its own module `wejh-go`, so it never imports edited current-tree code.
- Frozen binary build: `go build -tags=jsoniter -trimpath` in the snapshot with the local Go toolchain. The `jsoniter` tag follows README; the repository `dockerfile`/CI do not pass it, so the deployed encoder is **unconfirmed** (open question Q-001). Candidate and reference are always built with identical tags.

## D-002 (2026-10-29) Selected versions (selection only; not yet applied to the application)

| Component | Selected | Reason |
| --- | --- | --- |
| Go toolchain (local) | go1.26.5 darwin/arm64 (installed) | Builds `go 1.22.9` module; used for both reference and candidate builds. |
| Go directive after Phase 3 | 1.24.7 | Minimum required by mygo v1.6.11 / template. |
| mygo | v1.6.11 (tag e0313d7) | Declared by pinned template; main differs only in 2 lines of jwt/kit (not used). |
| gbc / gbc-template | 7a54e3d / 7c5ff37 | Pinned inspected snapshots; reference scaffold = template checkout. |
| GORM Gen | v0.3.26 | Declared by template (v0.3.29 exists; not selected to avoid unreviewed drift). |
| GORM | v1.31.0, Gin v1.11.0 | Declared by template; applied only in a separately verified Phase 3 batch. |
| swaggo/swag, gin-swagger | v1.16.6, v1.6.1 | Latest releases at selection time; fixed versions. |
| MySQL fixture | `mysql:8.0` @ sha256:7dcddc01f13bab2f15cde676d44d01f61fc9f99fe7785e86196dfc07d358ae2b | Production version unknown (Q-002). |
| Redis fixture | `redis:7` @ sha256:b6b6e3dc0c0952737748e55d5d885272840c7e42ba41ab1d5489f693419882f5 | Production version unknown (Q-002). |

## D-003 (2026-10-29) Documentation tool

swaggo + gin-swagger (runbook default). Native mygo Swagger is not adopted: its envelope is fixed to `code/message/data`.

## Open questions / deferred issues

- Q-001: Which JSON encoder/build tags does production use (`jsoniter` per README vs default `encoding/json` per dockerfile/CI)?
- Q-002: Production MySQL/Redis versions and a sanitized schema copy (needed for Step 4.1; the baseline gate uses the legacy AutoMigrate schema in a disposable DB).
- Q-003: `config/session/config.go` lower-cases `session.name`; Redis session store ignores `redis.db` (always DB 0 via gin-contrib redis `NewStore`). Recorded as legacy behavior to preserve.
- Q-004 (resolved 2026-12-10 by D-049; originally deferred): `/api/func/lesson/update` and `/delete` act on any lesson id without an ownership check (update also reassigns the lesson to the caller; delete does not read the session at all). Preserved as legacy behavior in Step 5.3 (D-015, gated by FUN-010/FUN-002); a fix needs an owner decision because it changes visible behavior.
- Q-005 (resolved 2026-12-10 by D-049; originally deferred): `/api/admin/theme/permission/create` loses grants. Legacy appends missing default permission rows to the capacity-20 slice returned by GORM Find while holding pointers into it. When the slice grows (more than 20 rows in total), changes made through the stale pointers, to every existing row processed after the growth, are not saved, yet the response is success. Reproduced by THM-003 (21 students, the first without a row: the other 20 stay ungranted). The candidate keeps this behavior on purpose (D-016); a fix changes stored permissions and needs an owner decision.
- Q-006 (observation): theme type checks differ between SQL and Go. SQL `type = 'all'` is case-insensitive under utf8mb4_0900_ai_ci, while the Go checks `== "all"` are exact, so a theme typed 'ALL' is a default in queries but gets the limited-theme delete and grant paths. Preserved (THM-003).
- Q-007 (resolved 2026-12-30 by D-057; found the same day): when a logged-in request could not load its user, the session id was deleted whatever the reason, so one temporary database error logged the user out until they logged in again. Legacy does the same (`sessionServices.GetUserSession`). Seen in a benchmark run: 15 failed connections turned into 447 "not logged in" answers.

## D-004 (2026-10-29) Differential harness design

- Location: `tests/contract/harness` (own Go module `contractharness`, so `go build ./...` of the application is unaffected), scenarios in `tests/contract/scenarios/*.yaml`, fixtures in `tests/contract/fixtures/`.
- Isolation: one disposable MySQL 8.0 container with two schemas (`wejh_contract_ref`, `wejh_contract_cand`), two Redis containers (16379 ref, 16380 cand), separate working directories (`.refactor/contract-work/{ref,cand}`), and one programmable HTTP stub per side for funnel / user center / yxy. Both processes get `HTTP_PROXY`/`HTTPS_PROXY` pointing at a closed local port, so no request can reach a real external service.
- Schema: each binary creates its own tables at startup (legacy AutoMigrate, allowed only in the disposable baseline DB). The harness compares both business schemas (columns, types, nullability, defaults, keys, collation, comments, indexes) after every startup.
- Per step it compares: HTTP status; all headers except Date/Content-Length/Set-Cookie; Set-Cookie attributes (name, path, domain, MaxAge, Secure, HttpOnly, SameSite, Expires within tolerance, value emptiness); JSON bodies structurally with `UseNumber` (missing ≠ null ≠ [], number literals exact, array order exact) or raw bytes for non-JSON; ordered external-call traces (method, path, query, content type, body); then a full side-effect snapshot: every table row (sorted by all columns), every Redis key with type, value and PTTL, and every file/directory under `./tmp`, `./img`, `./files`.
- Expectations (`expect`) are sanity assertions on the reference only; they prove a scenario reached the intended branch. They are never a substitute for ref/cand equality and are corrected when they misdescribe legacy behavior (see change log).

## D-005 (2026-10-29) Named normalization rules (the only tolerated differences)

| Rule | Scope | Reason |
| --- | --- | --- |
| `time` | named JSON paths only (e.g. `$.data.time`, `publishTime` of rows created during the run) | both sides call `time.Now()` independently; requires parseable RFC3339, identical zone offset, equal zero-ness, ≤5 s apart |
| DB time-type columns | `datetime/timestamp/date/time` columns | same reason; NULL vs non-NULL and >5 s differences still fail |
| Redis PTTL | all keys | ≤5 s tolerance; -1/-2 must match exactly |
| `session_*` key names | gin-contrib session keys | random session IDs; values (gob-encoded user id) compared exactly; ties sorted by PTTL |
| Set-Cookie value | session cookie | securecookie value embeds a timestamp/MAC; only emptiness compared |
| `uuid` | named JSON paths and file names | upload/export names come from `uuid.NewString()` |
| `random` (`device_id`, `users.device_id`) | named scenarios only | `utils.GenerateRandomDeviceID` uses math/rand; values replaced by `<rand:N>` in first-appearance order, so cross-request/DB relationships are still verified |
| `unordered` | named JSON arrays built by ranging over a Go map (`/func/supplies-borrow/supplies`, `/stuac/supplies-borrow/supplies`) | legacy order is random; element multiset compared |
| startup external calls | liveness probe at boot | probe runs one goroutine per login type; compared as a multiset |
| xlsx `docProps/core.xml` created/modified | export files | generation-time metadata only; all other zip entries compared byte-for-byte |

## D-006 (2026-10-29) Fixture assumptions

- `./img` exists in the working directory (deployment-provided); `./tmp` and `./files` are created by the legacy code on demand.
- Process environment: `TZ=UTC`, `GIN_MODE=release`; the legacy `main` forces `time.Local = CST(+8)` regardless. MySQL server time zone is the container default (UTC); production value unknown (Q-002).
- Configuration: single funnel API in `zfCircuit.apis` (makes the random load balancer deterministic), probe duration 1 h, session driver redis, wechat driver memory, log writer file.

## D-007 (2026-11-13) mygo component adoption (Step 3.2)

| Component | Decision | Reason / compatibility settings |
| --- | --- | --- |
| `ndb` (DB connection) | ADOPTED in `config/database` via `ndb.New(legacyNdbConfig())`, no IoC boot | Overrides: DefaultDatetimePrecision=3 (the gate proved precision 0 changes DDL for users.create_time and supplies.deleted_at), TranslateError=false, DisableForeignKeyConstraintWhenMigrating=true, OpenLogger=false (gorm logger.Default as before), pool = database/sql defaults. DSN unchanged. AutoMigrate kept until Step 4.2. |
| `config` | DEFERRED (owner decision) | `config.Boot(dir)` loads a config directory into IoC viper instances and expects an `app` section: this changes the deployment configuration layout. Legacy `config/config` (viper, ./config.yaml, WatchConfig) stays. |
| `nlog` | DEFERRED (owner decision) | logrus JSON to ./logs/app.log would replace the zap/WeJH-SDK log format and location used by operators; log output is not in the verified contract (G-6). |
| `httpserver` / `reply` / `middleware/cors` | NOT ADOPTED on legacy routes | requestid header, different recovery body, 10 s shutdown and the code/message/data envelope all change observable behavior (reports/0.2-a1). |
| `session` | NOT ADOPTED | gin-contrib/sessions 1.0.4 (boj/redistore) is kept and verified cross-compatible with legacy sessions in both directions (reports/3.1-a4/session-cross-compat.txt). |
| `nesty`, `nedis`, `lock`, `jwt`, `wechat`, `feishu` | NOT ADOPTED | no legacy counterpart is being replaced in this compatibility refactor; external clients stay until their module migrates (Step 5.3). |

TranslateError: `grep` finds no use of gorm.ErrDuplicatedKey/ErrForeignKeyViolated or raw MySQL error codes, and current routes map DB errors to fixed codes. A changed setting would therefore not be observable today; it is kept false so error identities stay unchanged for later migrations.

## D-008 (2026-11-24) Owner decisions of 2026-11-24 and resulting choices

| Topic | Owner instruction | Resulting choice |
| --- | --- | --- |
| Business schema / sanitization (Q-002) | "Keep the pre-refactor project's strategy" | The baseline schema is the schema the legacy project itself creates (frozen 5e35679 AutoMigrate), captured with SHOW CREATE TABLE from a disposable database and written as reviewed SQL. No production dump is used. Existing databases are adopted only after an automated schema-equivalence check against this baseline (Step 4.1). Risk recorded: production drift from the legacy models is detected at adoption time, not before. |
| MySQL / Redis versions | "Latest stable versions" | MySQL 9.7.4 LTS (`mysql:lts@sha256:1f2ca53a…bbbf1`; `latest` = 26.10 innovation release, not chosen); Redis 8.12.0 (`redis:latest@sha256:ace7d4c0…fc21`). Fixtures pinned in scripts/contract_env.sh. |
| Configuration and logging | "Adopt mygo config and log formats, same requirements" | Step 3.2b (mygo config) and 3.2c (nlog) proceed as gated batches. The configuration layout and log format change for operators; HTTP behavior must stay equivalent. Supersedes the DEFERRED rows of D-007. |
| jsoniter (Q-001) | "Decide yourself" | Release builds use the standard `encoding/json` (no build tags), matching the gbc template Dockerfile. Evidence: every batch since 1.2-a2 passed the full gate under both encoders; env-a1 passed with legacy built `-tags=jsoniter` (as documented in README) against the candidate built without tags. scripts/build_contract_bins.sh now defaults to REF_TAGS=jsoniter / CAND_TAGS="". |
| Evidence size | "Trim reports; remove unimportant JSON reports" | All per-run `report.json` files (53 files, 18 MB of full step dumps) and redundant route-inventory copies were deleted. Kept: console summaries, binary hashes, comparisons, READMEs. The harness now writes compact reports (summary + failing steps only); `-full-report` restores full dumps for debugging. |

## D-009 (2026-11-24) Configuration moved to the mygo format (Step 3.2b)

Loaded with `mygo/config.Boot("conf/")`; the default scope is `conf/config.yaml`. `conf/config.yaml` is git-ignored and `conf/config.example.yaml` is the template. The root `config.example.yaml` was removed. `config.Config` stays the viper instance used by the code and keeps `WatchConfig()`. A missing file still fails at start with "Config not found".

| Legacy key | New key | Default when unset (unchanged semantics) |
| --- | --- | --- |
| `server.port` | `http_server.addr` (full address, e.g. `":8080"`) | none (as before) |
| `database.user/pass/host/port/name` | `db.username/password/host/port/database` (ndb keys, decoded onto the legacy-compatible ndb defaults of D-007) | ndb defaults host localhost, port 3306 (legacy produced an empty host/port DSN, which also failed) |
| `redis.host` + `redis.port` / `db` / `pass` | `redis.addrs[0]` (`host:port`) / `db` / `password` (nedis keys) | localhost:6379, DB 0, empty password |
| `session.name` / `session.driver` | unchanged | `wejh-session` (lower-cased) / memory |
| `wechat.appid/appsecret/driver` | `biz.wechat.appid/appsecret/driver` | appid/appsecret required (fatal), driver memory |
| `funnel.host` | `biz.funnel.host` | empty |
| `zfCircuit.studentId/oauthPassword/zfPassword/duration/apis` | `biz.zf_circuit.student_id/oauth_password/zf_password/duration/apis` | empty / 0 |
| `user.host` | `biz.user_center.host` | empty |
| `yxy.host` | `biz.yxy.host` | empty |
| `log.*` | unchanged until Step 3.2c (nlog) | as before |

Operator action at release: convert each environment's `config.yaml` to `conf/config.yaml` with this table.

## D-010 (2026-11-24) Logging moved to mygo nlog (Step 3.2c)

- `config/logger.Init` boots `nlog` from the `log` section of conf/config.yaml (keys filename, max_size, max_age, max_backups, local_time, compress, level as logrus levels 0–6). It then replaces the global zap logger with a bridge (`config/logger/nlogcore.go`, `NewZapBridge`). The 63 existing `zap.L()` calls stay unchanged and write logrus JSON lines (`app`, `level`, `msg`, `error`, `ts`, `time`, business fields under `body`) to the nlog file (default ./logs/app.log).
- Level mapping: debug/info/warn/error/fatal are one-to-one. zap panic/dpanic are written at `error` with `body.zap_level`, because logrus would itself panic at PanicLevel; zap still performs the panic or exit after the write, as before.
- Consequences for operators: log file name, format and rotation keys change (owner decision D-008). The legacy WeJH-SDK zapHelper console+file writer is gone, and `go mod tidy` removed github.com/zjutjh/WeJH-SDK and its transitive modules. Gin's own access logger (gin.Default) is unchanged.
- Legacy log keys → nlog: `log.level "info"` → `level: 4`; `log.loggerDir` + `log.name` → `filename`; `logMaxSize` → `max_size`; `logMaxAge` → `max_age`; `logCompress` → `compress`; `disableStacktrace` / `writer` have no nlog equivalent (stack traces are no longer written; output is file only, or `/dev/stdout` via filename).

## D-011 (2026-11-24) SQL ownership: baseline, runner, adoption (Step 4.1)

- Schema authority: `deploy/sql/migrations/*.up.sql`, reviewed and numbered. `000001_baseline.up.sql` is the legacy-created schema captured on MySQL 9.7.4 (D-008); reviewed details are listed in its header. `SHA256SUMS` pins the released files, and the tool refuses to run if any of them is edited. There are no down migrations: rollback is by backup and restore (Step 7.2).
- Runner: golang-migrate v4.19.1 (`schema_migrations(version, dirty)`), wrapped by `deploy/sql/cmd/dbmigrate` (`up`, `version`, `check`, `adopt`). It lives in its own Go module `wejh-go/deploy/sql`, so its large driver dependency graph and the x/* upgrades it would force stay out of the application module and binary. The tool takes an explicit DSN (`-dsn` / `WEJH_MIGRATE_DSN`) and never reads the application config.
- Fresh environments: `dbmigrate up`. Existing environments: `dbmigrate adopt`. It applies the migrations to a scratch database `<db>__wejh_baseline_check` and compares business tables (table options, columns with type/nullability/default/extra/collation/comment, indexes), excluding schema_migrations. Only if they are identical does it `force` the latest version. A refused database is left unchanged. adopt and check need an operator account with CREATE/DROP DATABASE; the application runtime account needs DML only (Step 4.2).
- Business initialization/config data (configs rows such as initKey/encryptKey) is not part of the migrations and is not seeded by them.

## D-012 (2026-11-26) Owner-approved fixes from the Phase 3–4 review

The owner instructed "Fix all" for the eight review findings. Two of them change behavior in failure modes and are therefore explicit scope decisions, not silent historical bug fixes:
- Session store: `sessionRedis.NewStore` errors are no longer ignored. Legacy kept running with a nil store and every request panicked (HTTP 500); the candidate now exits at startup with "Session store init failed" when Redis is unreachable.
- `http_server.addr` is validated at startup (non-empty host:port). A missing key no longer binds :80 silently, and "8080" without the colon fails with an explicit message.
The other fixes do not change any verified behavior: dbmigrate `up` refuses unversioned existing databases; Redis addresses are joined with net.JoinHostPort (IPv6-safe; IPv4/hostname results unchanged); zap Panic/DPanic are written at logrus panic level and are never filtered; an empty schema_migrations gives a precise startup error; the stdout-logging change is documented in conf/config.example.yaml; the Makefile gates are `.NOTPARALLEL`.

## D-013 (2026-11-26) GORM Gen configuration (Step 5.1)

- Generator: `cmd/gen` (main module, because the generated `dao/query` imports gorm.io/gen at run time). It takes an explicit DSN and never imports packages that read runtime config. `make gen` builds a disposable `wejh_gen_dev` with `dbmigrate up` and runs it. Versions: gorm.io/gen v0.3.26 with gorm.io/plugin/dbresolver v1.6.2, gorm.io/datatypes v1.2.7 and gorm.io/hints v1.1.2, aligned with the gbc template. Gen's default dbresolver v1.5.0 does not compile against GORM 1.31.
- Allowlist: the 18 business tables of the baseline; schema_migrations is never generated. Output: `dao/model` (persistence models, `*.gen.go`) and `dao/query` (typed queries with default query + query interfaces).
- Types: FieldNullable=false and FieldCoverable=false (non-pointer, like the legacy models, so NULL text/numbers read as zero values); FieldSignable=true (unsigned stays unsigned); type and index tags are kept. Explicit map: tinyint(1)→bool, tinyint unsigned→uint8, other tinyint→int8. Every timestamp/datetime column (all NULL DEFAULT NULL in the baseline) maps to `*time.Time` so NULL↔nil is exact; legacy models relied on `default:null` tags instead. supplies.deleted_at stays gorm.DeletedAt. Generated models are persistence types only and must never be serialized as legacy API responses (repositories map them to DTOs in Step 5.2+).
- Chinese trailing comments: `cmd/gen/gencomment.go` runs after `g.Execute()` and appends "<中文业务名词>：<用途>" comments built from per-model nouns and per-method phrases (closures by enclosing function and order). An unknown model, method or closure fails generation, so comments never fall back to generic text. The step is idempotent and gofmt-formatted; generated files are never edited by hand.

## D-014 (2026-11-26) Announcement slice layout and semantics (Step 5.2)

- Layout: the application package `app/application/announcement` holds the API (`Service`), the business rules (`service_impl.go`, e.g. PublishTime = now on create) and the repository port (`Repository`, `Record`). The GORM Gen implementation lives in `app/repositories/announcementRepository` and is the only code that sees `dao/model`; it maps generated models to `Record` explicitly. Dependencies are built in `config/router/deps.go` with `query.Use(database.DB)`; the global `query.SetDefault` is not used.
- Preserved semantics, each matched to the legacy GORM call: List has no ORDER BY, only LIMIT; an empty result is a non-nil empty slice (JSON `[]`), an error is nil. NULL title/content read as "" and NULL publish_time as the zero time. Update writes only non-zero fields (struct Updates) and, like legacy `Where(&Announcement{ID: id})`, adds no condition when id is 0 so GORM reports ErrMissingWhereClause; Delete does the same. Unknown ids are not errors. The adapter keeps the legacy error mapping (list → ServerError, create → AbortWithError, update/delete → ParamError).
- The legacy `announcementServices` package and the old admin/system announcement controllers are now unreachable from the router, but are kept until Step 5.4 removes old implementations after all slices pass (runbook 5.4). The `db-write` harness perturbation now targets the new service, since mutating the old service is no longer observable.
- Binary dependencies: importing dao/query links gorm.io/gen (field, helper and internal packages) and gorm.io/datatypes into the application. No postgres, sqlserver or sqlite driver package is linked (`go list -deps .`).

## D-015 (2026-11-30) Custom home and lessons (Step 5.3 group 2)

- Same layout as D-014: `app/application/{customizehome,lesson}` (API, rules, repository port), `app/repositories/{customizeHomeRepository,lessonRepository}` (Gen), adapters in `app/compat/legacy/{customizeHome,lesson}.go`. `funcRouterInit` now receives the dependencies like the other routers.
- Session lookup stays in the adapters through the legacy `sessionServices.GetUserSession` (cookie id → users row) until the login/session group (5.3 group 4) migrates it. It is transport-side identity resolution, not business logic of these slices, and is listed in routeMapping as "session via legacy sessionServices (D-015)".
- Custom home: the ";" join/split format is a business rule in the service. Lookup is `First` by username (ORDER BY id LIMIT 1; with duplicates the first row is read and updated), no condition when the username is empty; not found → create on save, ServerError on get. Save on an existing row writes only non-zero fields, so an empty list never clears content. The request tag typo `binging` is kept, so `content` is not validated.
- Lessons: list conditions are the non-empty username/term/year (struct-condition semantics), no ORDER BY. Update requires a non-zero `ID` (ParamError otherwise, before the session check) and writes non-zero fields; update and delete do not check ownership (Q-004).

## D-016 (2026-12-01) Themes and theme permissions (Step 5.3 group 3, batch a3)

- Layout as D-014/D-015: `app/application/theme` (Config/permission JSON types identical to the legacy models, Repository port, Service), `app/repositories/themeRepository` (each method documents the legacy GORM call it replaces), `app/compat/legacy/theme.go` (8 adapters). The admin delete and grant flows keep the legacy order: existence check by row count (so duplicate ids fail), then First by id, then the operation.
- The stored JSON is byte-compatible because the marshaled types have the same fields, tags and order as the legacy models. The request forms embed the same struct shapes, so gin/validator behavior (including the ignored `required` on the struct-typed theme_config) is unchanged.
- Deliberately preserved legacy defects: lost grants after slice growth (Q-005, reproduced with a capacity-20 value slice whose element type has the legacy layout); duplicate student rows collapse to the last row's data on delete; default permission rows are created lazily by read endpoints (including for unknown student ids); the case-sensitivity mismatch (Q-006).
- The delete flow runs in one Gen transaction (`query.Transaction`) and rolls back on any error, as before. `AddDefaultThemePermission` is still called by legacy registration (userController/reg.go) through themeServices until group 4; the new service has its own equivalent (`ensureDefault`).

## D-017 (2026-12-01) Session lookup and user reads (Step 5.3 group 4, batch a5)

- `app/application/user` holds the User type (decrypted fields), the Repository port and the Service; `app/repositories/userRepository` reads users through Gen. Decryption is in the service and matches legacy DecryptUserKeyInfo: the key is always read first (a cache miss writes Redis), the JHPassword salt suffix is stripped, and malformed ciphertext panics as before.
- Cookie session handling is transport and lives in the compat layer: `app/compat/legacy/session.go` currentUser/clearSession reproduce sessionServices.GetUserSession/ClearUserSession (missing id → error; unknown user → delete id, save, error; the id is asserted as int). All migrated adapters now use it with user.Service; none imports sessionServices any more.
- Still legacy, by design for now: the CheckLogin/CheckAdmin/supplies/lost-and-found middlewares and unmigrated controllers call sessionServices.GetUserSession. They are rewired to the compat helper in Step 5.4, after all callers migrate.
- Temporary dependency B-002: the encryption key comes from legacy `app/config.GetEncryptKey` (Redis cache over the configs table), injected as `user.KeyProvider`. It moves when the system-config module migrates (remaining integrations / admin set routes).

## D-018 (2026-12-01) Login routes (Step 5.3 group 4, batch a6)

- Password, session and WeChat login run through user.Service (FindByUsername, Authenticate, GetByID, WechatOpenID, FindByWechatOpenID) and the compat session helpers (currentUser, setSession: MaxAge 7 days, Path=/api, id stored as int).
- Preserved legacy details: undergraduates and postgraduates (including NULL type, read as 0) are checked by the user center; every other type compares the local SHA-256 hash. User-center errors pass through as their apiException codes. Session login maps an invalid session to ServerError (not NotLogin), and its response omits `bind.oauth`. WeChat login omits `themePreference`, treats any lookup error as "user not found", and with an empty openID would read the lowest-id user. Duplicate usernames resolve to the lowest id.
- Temporary bridge B-003: the user-center Login and the WeChat Code2Session client are the legacy ones (`userCenterServices.Login`, `wechat.MiniProgram`), injected through `user.LoginPorts` in config/router/deps.go, until the external integrations migrate (group 7). The WeChat success path is still not gate-covered (G-1).
- The `cookie` harness perturbation now targets the compat setSession; the legacy sessionServices.SetUserSession is no longer on any migrated route.

## D-019 (2026-12-01) Registration and account lifecycle (Step 5.3 group 4, batch a7)

- user.Service gains RegisterStudent, DeleteAccount, ResetPassword, CreateAdmin, BindStatus; the external user-center calls (register, delete, repass) join B-003 in `user.Ports`. Registration's default theme permission now uses `theme.Service.EnsureDefault`; legacy themeServices.AddDefaultThemePermission has no routed caller left.
- Preserved details:
  - registration checks the username by a decrypting lookup, so the key is read;
  - the user center's ReactiveError is ignored (compared with ==, as before);
  - the user row is created even when the theme permission then fails, and an insert failure after the user center accepted returns ServerError;
  - WeChat registration rejects an openID already bound (an empty openID matches the lowest-id user), then writes the whole row back like GORM Save: UPDATE of all non-key columns, including an empty theme_preference over the DB default, with GORM's upsert fallback when no row changes;
  - password reset re-encrypts secrets with the new hash as salt and writes non-zero fields, matched on username and id;
  - account deletion leaves the session in place;
  - admin creation validates nothing and does not read the key;
  - bind status matches `student_id = ?` exactly (empty matches admin rows) and does not decrypt.
- Not gate-covered: the WeChat registration success path and its SaveAllColumns write, because Code2Session cannot succeed offline (G-1). The write is implemented as an explicit Select of every non-key column; GORM's own Save would be an upsert, which keeps 'auto' instead of writing ''.

## D-020 (2026-12-01) Account bindings (Step 5.3 group 4, batch a8)

- user.Service gains BindFunnelPassword (zf/oauth), SendYxyCode and LoginYxy. The circuit-breaker host pick, the funnel bind call, device-id generation and the three yxy calls join B-003 in `user.Ports`, wired to the unchanged legacy functions.
- Preserved details:
  - the funnel year parameter is `string(rune(year))`;
  - the plaintext password is set before the funnel call, and on success all secrets are encrypted and the whole row is written back, ignoring write errors;
  - yxy login performs three successive encrypt+Save write-backs (device id, uid, phone) with a decrypt between them;
  - a token failure maps to ServerError, while send and login failures pass through.
- Each write-back uses SaveAllColumns (D-019), which also covers GORM's upsert fallback when a Save changes nothing (USR-007 repeats a yxy login with identical values).
- With this batch every /api/user route runs on new code. The legacy userController, userServices (except DelPassword, still used by zf/library controllers), sessionServices (middlewares) and adminServices remain only for unmigrated callers and are removed in Step 5.4.

## D-021 (2026-12-09) Notices (Step 5.3 group 5, batch a9)

- `app/application/notice` (Service with PublisherOf, Create, Update, Delete, ListForAdmin, ListAll), `app/repositories/noticeRepository` (Gen), adapters in `app/compat/legacy/notice.go`. Image removal is injected (`notice.ImageRemover`); config/router/deps.go wires it to the legacy rule `os.Remove("./img/" + TrimPrefix(url, config.GetWebpUrlKey()))`, reading the key on every call (B-002).
- Preserved legacy details:
  - publisher mapping: zhforu/pfforu/mgsforu → `"For You" 工程`, admin type → `Admin`, others "" (an empty publisher lists every notice);
  - a missing session makes the publisher nil, and it is dereferenced at the same points as before (insert/list before the query; update/delete after the lookup), so the panic behavior is unchanged;
  - a non-string image field panics on the type assertion;
  - lookups use the legacy `LostAndFoundRecord{ID}` struct condition, which GORM resolves to the current table (`notices.id`); id 0 therefore adds no WHERE, so the lookup reads the lowest id, update fails with a missing WHERE, and delete ignores its error yet removes the images and succeeds;
  - update writes title and content including zero values;
  - lists are ordered by publish_time desc;
  - deleting with an empty image URL calls os.Remove("./img/"), which removes an empty ./img directory.
- Not gate-covered: actual image file removal. No scenario stores a notice image that exists under ./img; the webpUrlKey read and its Redis cache side effect are covered.

## D-022 (2026-12-09) Lost-and-found records (Step 5.3 group 5, batch a10)

- `app/application/lostfound` (Service: PublisherOf, PublicList, AdminList, Kinds, Create, Authorize, Update, Delete), `app/repositories/lostFoundRepository` (Gen), adapters in `app/compat/legacy/lostfound.go`. Updates are split into Authorize then Update, so that the image type assertion still happens after the ownership check, as in legacy.
- Preserved legacy details:
  - six named publisher accounts map to campus publishers, admin to `Admin`, others to "";
  - campus and kind are QueryUnescaped a second time; an unknown lost_or_found value counts as 寻物;
  - public lists filter on type only when it is given, while admin lists always filter on type (an unset type means false);
  - `Not("is_processed", true)` excludes NULL is_processed rows too; lists are ordered by publish_time desc, with GORM's own Limit/Offset handling of zero or negative page values;
  - total_page_num = ceil(count / page_size), so page_size 0 yields NaN/Inf and the legacy JSON-encoding failure;
  - id 0 lookups use no WHERE, and the id-0 update fails on the missing WHERE;
  - updates write all columns except id, type, publish_time and publisher, zero values included;
  - the image cleanup on update compares old images against (img2, img2, img3), a legacy bug kept as is;
  - delete marks the record processed, clears its images, then removes the three files, reading webpUrlKey each time.
- Image upload (POST /api/foru/upload_img) is a separate batch (a11): it is pure file handling.

## D-023 (2026-12-09) Image upload (Step 5.3 group 5, batch a11)

- `app/application/imageupload` holds the file pipeline, ported statement by statement from legacy UploadImg:
  - content sniffing on the first 512 bytes;
  - for PNG, rename to `<base>.png`, re-encode to `<base>.jpg` at quality 95, delete the `.png` and reopen the `.jpg`;
  - decode as JPEG and re-encode to `./img/<uuid>.jpg` at quality 40, then delete the temp file;
  - temp files are kept on failure, and `defer` closes only the first-opened handle.
- The compat adapter keeps transport behavior: the multipart parse error is ignored, a missing `img` field panics, and the upload is saved to ./tmp before conversion. It returns webpUrlKey + file name, with the key from legacy app/config (B-002). The file-name generator (uuid.NewString) is injected.
- The `file` harness perturbation now targets the new service.

## D-024 (2026-12-09) Supplies Q&A (Step 5.3 group 6, batch a12)

- Group 6 shares one application package, `app/application/supplies`, and one repository package, `app/repositories/suppliesRepository`, split into a file per area. This batch adds the identity rule (IdentityOf), QAService and the Q&A repository methods; adapters live in `app/compat/legacy/supplies.go`.
- Preserved legacy details:
  - identity is "学生事务大厅" for the student-affairs type and "Admin" for admin; any other type writes ServerError and yields a nil identity that callers dereference, so the panic points are unchanged;
  - the user list filters `publisher = ?` exactly, unordered; the super-admin list is ordered by publisher;
  - update and delete look the row up first (id 0 adds no WHERE) and then check ownership; a non-owner gets ServerError, not NotAdmin;
  - update writes title, content and a fresh publish_time, keeping the publisher.

## D-025 (2026-12-09) Supplies personal info (Step 5.3 group 6, batch a13)

- PersonalInfoService (Get, Save) in `app/application/supplies/personalinfo.go`, repository methods in `suppliesRepository/personalinfo.go`, adapters appended to `app/compat/legacy/supplies.go`. The encryption key comes from legacy app/config (B-002).
- Preserved legacy details:
  - a missing record returns an object holding only `student_id`, with no error; an empty student id reads the first row;
  - a found record always has its contact decrypted, so a stored empty contact panics in the legacy AES unpadding (SUP-003);
  - save encrypts the contact; GORM Save semantics are kept exactly. With an empty student_id (an admin) it is a plain INSERT, which fails on the second save with a duplicate key; otherwise an UPDATE of all non-key columns, falling back to INSERT ... ON DUPLICATE KEY UPDATE when no row changes (first save, or an identical re-save);
  - the admin lookup's identity check is kept, though it can only pass.

## D-026 (2026-12-09) Supplies (Step 5.3 group 6, batch a14)

- SupplyService (ListForUser, ListForAdmin, Insert, Update, Delete) in `app/application/supplies/supply.go`; repository methods in `suppliesRepository/supply.go`; adapters in `app/compat/legacy/supply.go`. The adapter keeps the legacy response shape: items grouped by name through a Go map, so the outer order is nondeterministic, exactly as in legacy, and the gate compares it with the `unordered` rule.
- Soft delete: generated `model.Supply` keeps `gorm.DeletedAt`, so Gen queries carry the same `deleted_at IS NULL` scope as legacy. The admin list uses Unscoped; delete uses a soft delete when the supply has a borrowed (3) or returned (4) record, otherwise an Unscoped hard delete. Pending (1) and rejected (2) records of the supply are then deleted.
- Preserved legacy details:
  - struct conditions skip zero values, so delete with id 0 reads the first supply and the first borrow record without any WHERE, and removes every pending or rejected record (SUP-014);
  - the image check on delete uses the caller's identity as organization;
  - the first borrow record is decrypted, so an empty contact panics;
  - update handles specs one by one, and earlier writes persist when a later spec fails. New specs assert the image without a nil check; existing specs nil-check, remove the old image if it changed, and overwrite name/spec/campus/stock/img with deleted_at cleared (the legacy Select("*") effect);
  - an existing spec without an id adds stock (`stock = stock + n`, Gen UpdateSimple).

## D-027 (2026-12-09) User borrowing (Step 5.3 group 6, batch a15)

- BorrowService (ListForUser, Applicant, Apply, Cancel) in `app/application/supplies/borrow.go`; repository methods in `suppliesRepository/borrow.go`; adapters in `app/compat/legacy/borrow.go`. `supplies.BorrowRecord` now carries every column.
- Preserved legacy details:
  - **Apply:** session, then personal info (not found → PersonalInfoNotFill; found → contact decrypted, so an empty contact panics), then body binding. The supply lookup is Unscoped, so soft-deleted supplies can be applied for. Then the stock check, then the pending/borrowed duplicate check: an existing record is decrypted, so an invalid stored contact panics. Then the insert with the contact re-encrypted and status 1.
  - **List:** status 1 lists `(… status 1 …) OR (… status 2 …)` ordered by apply_time desc; other statuses are ordered by borrow_time then apply_time desc. Each record's supply is looked up Unscoped in turn, and any failure fails the whole list.
  - **Cancel:** the looked-up record is decrypted; a non-owner or non-pending record gets ServerError.

## D-028 (2026-12-09) Admin borrow records (Step 5.3 group 6, batch a16)

- AdminBorrowService (Records, Check, BatchCheck, CancelReject, Return, BatchReturn, CancelReturn, Update) in `app/application/supplies/adminborrow.go`; repository in `suppliesRepository/adminborrow.go`; adapters in `app/compat/legacy/adminborrow.go`. Each service method follows the legacy suppliesServices function step by step.
- **Justified special SQL (runbook 5.4):** `AdminRecordPage` runs the legacy GORM chain unchanged on Gen's underlying connection (`UnderlyingDB().Session(NewDB)`), scanning into the generated `model.BorrowRecord`, which has the same column set. The chain is `Table("borrow_records").Select("borrow_records.*, supplies.*")` plus JOIN, struct conditions qualified with borrow_records, raw `status IN ?`, and ORDER BY clauses including `CASE WHEN DATE_ADD(borrow_time, INTERVAL 7 DAY) > NOW() …`. One chain serves both Count and Find. Gen's typed API cannot reproduce the scan behavior: same-named columns (id, name, campus, organization) are overwritten by the supply's values, and the handler then re-reads the real record by the remaining fields. SUP-020 covers it, and a gate mutation proves the route runs it.
- Preserved legacy details:
  - lookups decrypt contacts, and batch lookups reject duplicate ids through the count check;
  - stock adjustments run Unscoped on unsigned columns, so an underflow fails after the status update has already been written (partial write; existing SUP-022 steps);
  - a supply id of 0 adds no WHERE;
  - batch cancel resets every requested id per formal item and returns only the last operation's error;
  - update re-checks duplicates only when the supply changes, and re-encrypts the contact.

## D-029 (2026-12-09) Supplies import/export (Step 5.3 group 6, batch a17)

- ImportExportService (Import, ExportRows) in `app/application/supplies/importexport.go`; repository methods appended to `suppliesRepository/adminborrow.go`; adapters in `app/compat/legacy/supplyexcel.go`. The xlsx layout (styles, widths, merged title, header, cell values, time format, ./files/<uuid>.xlsx) is copied verbatim into the adapter as the export format. The service supplies the rows. The file URL prefix comes from legacy app/config (B-002).
- Preserved legacy details:
  - import creates missing personal info through the Save upsert path, and decrypts existing info (an empty contact panics);
  - non-formal kinds create a zero-stock supply when absent;
  - formal kinds require an existing non-deleted supply (otherwise ServerError without the cause), check stock, and deduct it with the soft-delete scope;
  - the record is inserted as borrowed (status 3), with apply and borrow time taken from two separate clock reads;
  - export filters by campus and organization (admin: all) and `status IN (3,4)` (equivalent to the legacy `status = 3 OR status = 4`), decrypts contacts, and reads each supply Unscoped.

## D-030 (2026-12-09) School bus admin and reproducible contract builds (Step 5.3 group 7, batch a18)

- `app/application/schoolbus`, `app/repositories/schoolBusRepository`, `app/compat/legacy/schoolbus.go`. Preserved: the `binging` tag typo leaves every field except line/id unvalidated; startTime must parse as 15:04:05; update writes non-zero fields only (type 0 keeps the old type) and prints the start time to stderr; updated_at is set by GORM's UpdatedAt convention in both the legacy and the generated model. The user-facing schoolBusController is not routed in legacy and is not migrated.
- Contract binaries are now built with `-buildvcs=false`. After the first commit (a022ec1), both binaries, including the frozen legacy tree that lives under `.refactor/` inside this repository, embedded the repository's VCS revision and `modified` flag. Binary hashes then changed with every commit although the code did not. Evidence bins.sha256 from 5.3-a18 on are not comparable with earlier ones; behavior comparisons are unaffected.

## D-031 (2026-12-09) System configuration and retirement of B-002 (Step 5.3 group 7, batch a19)

- `app/application/sysconfig.Store` reimplements legacy app/config:
  - **get:** Redis GET; on a miss, print(err), read the database, and write the value back to Redis with no TTL, even when it is empty;
  - **set:** Redis SET first, then INSERT, or a struct Updates by id (an empty value only refreshes update_time);
  - **check:** Redis EXISTS;
  - **delete:** Redis DEL plus the database delete.
  The configs repository and the Redis cache adapter (background context, errors ignored as in legacy) live in `app/repositories/sysconfigRepository`.
- Eight routes move to adapters in `app/compat/legacy/sysconfig.go`: /init, /encrypt, /systeminfo, /admin/set/{reset,encrypt,systeminfo}, /info, /func/bus/config. Preserved: /init writes ServerError yet still writes the success body; reset deletes the encrypt key and the three term keys only when cached, and checks the term deletion errors after all three; /info keeps the week calculation and read order.
- B-002 is retired for all migrated code: the user, personal-info, supplies and admin-borrow key providers, image removal, the upload URL prefix and the export file URL prefix now read through sysconfig.Store. The CheckInit/CheckUninit middlewares still call legacy app/config.GetInit until Step 5.4; both implementations share the same Redis keys and table.

## D-032 (2026-12-09) Academic system and library (Step 5.3 group 7, batch a20)

- `app/application/academic` (Service: Term, Room, LibraryCurrent, LibraryHistory) depends on three ports: Funnel (host selection plus the zf/room/library calls), Cache (Redis for room results) and Users (ForgetPassword). The adapters are in `app/compat/legacy/academic.go`.
- External HTTP clients are kept as integration adapters, not rewritten. `app/infrastructure/funnelClient` adapts the legacy funnelServices client and the circuit breaker, including their retries and breaker accounting, which the slow suite covers. This is the intended end state for third-party clients: they hold no business rules or persistence. Relocating their source out of `app/services` is a Step 5.4 cleanup.
- Preserved legacy details:
  - binding, then session, then host selection (an error passes through), then the call. On failure the service logs the legacy zap message, then clears the password only when the error equals NoThatPasswordOrWrong or OAuthNotUpdate. ZF/OAUTH clear the matching password; library failures clear LibPassword, although the library call uses the OAuth password. The cleared row is re-encrypted and written back, ignoring write errors;
  - room queries check the Redis cache after host selection: a hit that fails to decode as an array gives ServerError; a non-null result is cached for one hour, and a cache write error gives ServerError.
- `user.Service.ForgetPassword` and `Ports.InvalidCredential` were added for this batch.

## D-033 (2026-12-09) yxy integrations; Step 5.3 complete (Step 5.3 group 7, batch a21)

- `app/application/yxy` (Service: BusInfo, BusAnnouncement, CardBalance, CardRecords, ElecBalance, ElecRechargeRecords, ElecConsumptionRecords, Subscribe, Subscription) owns the rules:
  - binding and device-id checks;
  - campus normalization: anything but "mgs" becomes "zhpf";
  - page/page-size clamping for bus announcements;
  - which yxy errors unbind the account (NotBindCard clears device_id and yxy_uid; SessionExpired clears device_id only), and which errors pass through (otherwise ServerError);
  - the subscription rules: subscribe ignores the body and uses zhpf/20; a missing row is created with count 1, otherwise threshold is set and `count = count + 1` applies to every matching row; the get is FirstOrCreate with threshold 20 and count 0.
  The yxy error values are injected as `yxy.Errors`; the application layer never imports apiException.
- `app/repositories/yxyRepository` covers the unbind (users) and the subscriptions on Gen. The token cache is deleted only after a successful unbind (YXY-012). The yxy HTTP client and its own Redis caches (room 7 days, consumption until midnight, card auth token) stay as the integration adapter `app/infrastructure/yxyClient`, the same arrangement as funnel (D-032).
- With this batch all 103 routes run through `app/compat/legacy` adapters; no router imports a legacy controller. Still legacy: the middlewares (CheckLogin/CheckAdmin/CheckInit/... via sessionServices and app/config), the external HTTP clients' source location (app/services/{funnel,yxy,userCenter}Services), and the now-unreachable controllers/services. These are Step 5.4.

## D-034 (2026-12-09) gbc-template skeleton plan, batch S1: external service hosts loaded explicitly

- The owner asked for startup and layout to move onto the gbc-template skeleton; the plan is doc/refactor/plan-gbc-skeleton.md (batches S1–S4, before Step 5.4).
- S1 removes the last configuration reads that ran at Go package initialization. `yxyApi.YxyHost`, `funnelApi.FunnelHost` and `userCenterApi.UserCenterHost` stay as exported variables, so no call site changes, but are now set by each package's `Load()`. main.go calls the three `Load()`s first. Semantics are unchanged: read once at startup, so later edits to the watched config.yaml do not apply, as before. This lets S2 move configuration loading into `kernel.Bootstrap` and call `Load()` from `register.Boot`.

## D-035 (2026-12-09) gbc-template entry: command.Execute + register.Boot (skeleton batch S2)

- `main.go` follows the gbc-template entry: `command.Execute(register.Boot, register.Command, register.Server)` (time zone set first, as before). `kernel.Bootstrap` loads the configuration directory (`--config`, default `conf/`, unchanged for deployments started without arguments) and checks `app.name`. It then runs `register.Boot`: attach config, load external hosts, logger, Redis, database (with the schema version check), circuit breaker, WeChat. That is the legacy main.go order. Every boot function wraps the existing Init, so failures keep their legacy messages and exit codes, which the startup checks verify (8/8 no-runtime-DDL, 7/7 schema baseline, session fail-fast).
- `register.Server` is the compatible HTTP launcher, used as the default runner and as the `server` subcommand (`register.Command`). Middleware order, address validation, 2 s ReadHeaderTimeout, the single liveness probe and the 5 s graceful shutdown are moved unchanged from main.go. mygo `httpserver.StartHTTPServer` is not used (plan section 2).
- `config/config` no longer loads configuration in `init()`. The application calls `Attach()` after the kernel load; tests and tools that bypass the kernel call `Boot()`, which is equivalent to the old init. The two unit-test packages that relied on the old init now load it in TestMain.
- Accepted operator-visible changes, not part of the HTTP contract:
  - with a missing configuration directory, the process still exits 1, but the message is mygo's "引导加载配置错误: …" instead of "Config not found";
  - `command.Run` prints "命令[app]开始执行" on stdout at startup (and "执行成功" on exit) and writes the same to nlog; `command.output: false` in config.yaml turns the stdout lines off;
  - the binary gains cobra subcommands (`server`, `help`, `completion`) and the `--config` flag.
  The stdout banner was listed as an owner decision in the plan; it is implemented with mygo's default (output on) and can be switched off by configuration.
- Dependencies: github.com/spf13/cobra v1.10.1 (already required by mygo) is now a direct requirement and linked into the binary. The module graph gains cobra's documentation dependencies (go-md2man, blackfriday), which are not linked. `go mod tidy -diff` is empty.

## D-036 (2026-12-09) Routes and dependency assembly in register/ (skeleton batch S3)

- The legacy-route registration and the dependency assembly moved from `config/router` into the `register` package, the gbc-template location. `register.Route(engine)` replaces `router.Init`. The sub-routers are `route_system.go`, `route_user.go`, `route_func.go`, `route_admin.go` and `route_init.go`; the dependencies are in `register/deps.go`. `config/router` no longer exists, and `register.Server` calls `Route`. The `/api` prefix, the CheckInit/CheckUninit groups and every route's handler and middleware chain are unchanged: the static inventory matches S2 route for route.
- The route-inventory tools serve both layouts. `routeast` uses `register.Route` when present, otherwise `config/router.Init`. The `routedump` source targets this repository's layout, and `scripts/route_inventory.sh` rewrites it to `router.Init` for trees without `register/route.go`, i.e. the frozen legacy tree. Its static inventory is byte-for-byte the same as before the change.

## D-037 (2026-12-09) Cron registration and startup documentation; gbc-template skeleton complete (skeleton batch S4)

- `register/cron.go` provides the template's `CronWithHTTPServer` and `Cron` (both without jobs). `register/cmd.go` registers the `cron` subcommand (`crontab.CommandRegister(Cron)`), so tasks generated with `gbc cron` have their template location.
- Deviation from the template: `register.Server` starts the companion cron (`crontab.Run(CronWithHTTPServer)`) only when `CronWithHTTPServer` registers at least one job. mygo `crontab.Run` opens `./logs/cron.log` at start and calls `os.Exit(1)` on failure, so starting it unconditionally could crash deployments that log to stdout and have no ./logs directory. With no jobs today the HTTP process behaves exactly as in S3: no cron.log, no extra signal listener.
- github.com/robfig/cron/v3 v3.0.1 (the version mygo requires; already in the module graph) becomes a direct requirement and is linked into the binary.
- Startup notes in README.md: the default command, `server`, `--config`, `cron`, `help`, the `register/` file roles, the `gbc cron` workflow, cron.log, and `command.output`. The CI workflow (go get / build / test) needs no change; its commands pass locally. The repository `dockerfile` is a legacy placeholder whose CMD only runs `go build .` and never starts the service. It is not changed here: the deployable Dockerfile, using the gbc-template Dockerfile as reference, is Phase 7 work.
- With S1–S4 the startup and directory skeleton follow gbc-template (plan doc/refactor/plan-gbc-skeleton.md): `main.go` → `command.Execute`, `kernel.Bootstrap` configuration loading, and `register/` {boot, server, cmd, route*, deps, cron}. Kept as documented deviations: the compatible HTTP launcher instead of mygo httpserver, no template default routes (/api/health, /api/swagger.json; owner decision pending), and the conditional companion cron.

## D-038 (2026-12-09) Middlewares in the compatibility layer (Step 5.4, batch a1)

- The legacy guard middlewares are reimplemented in `app/compat/legacy/middleware.go` on the new application APIs: `RequireInit`/`RequireUninit` (`sysconfig.Store.Initialized`, same "True" comparison and cache fallback as `config.GetInit`), `RequireLogin` (session id presence only, no database read, as `CheckLogin`), and `RequireAdmin`/`RequireLostAndFoundAdmin`/`RequireSuppliesAdmin`, which share `checkUserType` built on `currentUser`: NotLogin with the error when there is no user, NotAdmin when the type is not allowed, and the same allowed type sets. `ErrHandler` and `HandleNotFound` moved unchanged. The `Require*` prefix avoids a clash with the existing `/admin/check` adapter `CheckAdmin`.
- The route comparator accepts middleware renames only through the reviewed one-to-one map `doc/refactor/middlewareMapping.csv`. Positions and counts are still compared exactly; a non-bijective map is an error, and each applied rename is printed. Negative check: a map with one wrong target produces 19 errors.
- Persistence audit: after this batch no route reaches `app/config`, `sessionServices` or `userServices`.

## D-039 (2026-12-09) Removal of unreachable legacy business code (Step 5.4, batch a2)

- 30 packages (~6,900 lines) deleted: every `app/controllers` package, `app/midwares`, `app/config`, and `app/services/{admin,announcement,applist,customizeHome,lesson,lostAndFoundRecord,notice,schoolBusSearchRecord,schoolBus,session,supplies,theme,user}Services`. Reachability was established with `go list -deps .`, plus a check that no package (tests and tools included) outside the deleted set imports them. The candidate binary after deletion is byte-identical to a1's (bins.sha256), which proves the deletion changed nothing that is linked. The frozen reference is untouched.
- Kept as the permanent transport boundary: `app/apiException`, `app/utils` (JSON envelope, AES helpers), `app/compat/legacy`.

## D-040 (2026-12-09) External HTTP clients relocated to app/infrastructure (Step 5.4, batch a3)

- `app/services/funnelServices`, `yxyServices` and `userCenterServices` move (git mv) into `app/infrastructure/funnelClient`, `yxyClient` and the new `userCenterClient`, next to the port adapters that already wrapped them. The request and response handling, retries, circuit-breaker accounting and Redis caches are unchanged. `app/services` no longer exists.
- Dead code dropped during the move: `yxyServices.Unbind` and `lowBatteryAlertSubscription.go`, the last first-party database writes outside the Gen repositories (already replaced by yxyRepository, D-033), plus `userCenterServices/old.go` and the user-center `FetchHandleOfGet` (no callers). Persistence audit result: no `database.DB` use remains outside `register/deps.go` (the Gen query entry) and `config/database`. `app/infrastructure` touches Redis only for the yxy caches and the room cache.
- The `external-call` perturbation now targets `app/infrastructure/yxyClient/electricityService.go`.
- Environment incident (not behavioral): the first a3 baseline failed one step (FUN-020, session PTTL 604798986 vs 603472878 ms) because the host entered Maintenance Sleep 20:19:14–20:31:47 mid-run (pmset log). Those binaries were byte-identical to a2's passing gate. The harness clock-jump detector did not flag the run as environment-invalid (exit 2, not 3); kept as an open harness item (H-1). Evidence: reports/5.4-a3/baseline-invalid-sleep. Subsequent runs hold a keep-awake assertion.

## D-041 (2026-12-09) Trailing comments on the remaining project functions (Step 5.4, batch a4)

- 87 functions and closures that were still uncommented get a trailing Chinese purpose comment on their closing-brace line: circuit breaker, fetch, the relocated clients, apiException, utils, and config/session, wechat, logger. Each text was checked against the function body. Comments are appended to existing lines only, so no line moves; the candidate binary is byte-identical to a3's gated binary, which is the batch's behavioral check. Generated `dao/` code is excluded (handled by the generator).
- Audit over every first-party package except generated `dao/` and the harness: 367 files, 2,922 functions, 0 missing.

## D-042 (2026-12-09) app/models retired (Step 5.4, batch a5)

- The legacy GORM model package duplicated `dao/model` and was only used as a credentials holder. The funnel client now takes `academic.Credentials` (same three fields), the liveness probe uses a local `probeAccount`, and `register/deps.go` builds `academic.Credentials`. `app/models` is deleted; no first-party package imports it.

## D-043 (2026-12-09) Step 5.4 complete

- Check results. No route reaches an old controller or service: app/controllers, app/services, app/midwares, app/config and app/models are gone. Routes run compat adapter → application service → Gen repository or infrastructure client. No duplicated business implementation remains. Every first-party package except generated dao/ passes the function-comment audit (0 missing). Regeneration is stable (verify_generated). The cumulative suite passed after each cleanup batch (a1–a5).
- Database access: Gen repositories only, plus the one justified raw query (D-028). Redis is used directly only by the sysconfig cache, the yxy client caches, the room cache and sessions.
- Kept on purpose as the permanent legacy transport boundary: app/compat/legacy, app/apiException, app/utils (JSON envelope, AES), config/api hosts, app/utils/circuitBreaker and fetch (used by the funnel client).
- Open: H-1 (the harness clock-jump detector missed a host Maintenance Sleep, D-040).

## D-044 (2026-12-09) Swagger generation and response-based verification (Step 6.1, batch b1)

- Plan: doc/refactor/plan-swagger.md. Annotations sit above the adapter factory functions in app/compat/legacy, and the general info is above `main` (`@BasePath /api`, relative `@Router` paths). The long description (envelope, Cookie session flow, init states, error-code table) is in doc/swagger/md/api.md through `@description.markdown`. Generated output: doc/swagger/swagger.{json,yaml} (`make swagger`, swag pinned at v1.16.6 through `go run …@v1.16.6`; that release reports its version string as v1.16.4 in version.go, so this is not a module mismatch).
- Envelope modeling: `legacy.Envelope` (doc-only, matches utils.JsonResponse) composed as `Envelope{data=X}`. Business errors are not written as `@Failure 200`; each operation's possible codes go in `x-error-codes` (JSON array). Login and roles go in `x-auth`, init state in `x-init-state` (both JSON strings). No securityDefinitions: Swagger 2.0 cannot model Cookie auth.
- Documented legacy quirk: business errors raised through the abort path (`AbortWithError` writes the 200 status before rendering) carry a JSON envelope body but `Content-Type: text/plain; charset=utf-8`. Only the 404 handler sends application/json. Reference and candidate are identical here.
- DTO change: `/api/info` data moved from `gin.H` to `systemInfoDTO`, with fields declared in JSON-key alphabetical order so the bytes are identical to the map output (gate passes).
- Accuracy check: `tests/contract/tools/swaggercheck` validates every documented operation against the candidate's real responses from a `-full-report` gate (`make verify-swagger`). The harness now records each step's method and path (report-only). Success data must match the schema exactly (no undocumented fields, no missing documented fields, correct types, null only with x-nullable). Non-1 codes must be listed. Documented codes or success schemas that no step exercises are reported as unverified. Negative check: a deliberately wrong spec (wrong type, removed field, extra field, removed code) gives 55 errors.
- Batch b1 documents the system group (/announcement, /applist, /info). Scenario SYS-002 gains "applist before init" so that the documented 200404 is observed.

## D-045 (2026-12-10) User group documented; guard sweeps and strict unverified handling (Step 6.1, batch b2)

- 13 user operations are annotated (registration ×2, login ×3, info, delete, reset password, theme, bind zf/oauth, yxy send-code/login). The `gin.H` user payloads became DTOs (`userInfoView`, `sessionUserView`, `wechatUserView`, `userData`/`sessionUserData`/`wechatUserData`, `themePreferenceData`) with fields in alphabetical JSON-key order, so the bytes are unchanged (gate passes). `Envelope.data` is `x-nullable` because many operations return `data: null` on success.
- Error-code lists were derived from code and corrected against observed behavior. The funnel binds cannot return 200506: `FetchHandleOfPost` turns transport and JSON failures into 200500. User-center and yxy paths do return 200506 for an invalid upstream body.
- New generated scenario file `tests/contract/scenarios/01_sweeps.yaml` (from the route inventory): every RequireInit route before init (100 steps, 200404), every /init route after init (3 steps, 200404), and every login- or role-guarded route without a session (92 steps, 200503). It covers all 103 routes, so later batches get their guard codes observed automatically.
- Targeted steps were added for user-center and yxy invalid bodies (200506), oauth bind invalid JSON/412/416, and yxy login invalid JSON. In the slow suite, LIF-001 now also calls bind/zf while the breaker is open (200527).
- swaggercheck changes: it reads several reports (`make verify-swagger` now runs the gate and the slow suite), skips steps with no HTTP response (connection cut at shutdown), reports one unverified item per error code, and fails on any unverified item that is not in `doc/refactor/swaggerUnverified.csv` (operation, item, reason) and on stale allowlist entries. Current allowlist: 8 items, 7 from coverage gap G-1 (WeChat exchange cannot be stubbed) and 1 oauth 200527 (same path verified on zf).

## D-046 (2026-12-10) Func query group documented (Step 6.1, batch b3)

- 21 operations are annotated: lesson ×4, zf classtable/score/midtermscore/exam/room, library current/history, electricity balance/record/consumption/subscription GET+POST, bus info/announcement/config, card balance/record.
- funnel results (zf, library) are passed through unchanged, and their shape is set by the upstream (object, array or null). They are documented with `RawEnvelope`, whose `data` has no type (only x-nullable), instead of inventing a schema. The yxy results have fixed shapes and are documented with documentation-only DTOs in `app/compat/legacy/funcdto.go`. Runtime output is unchanged (no code path uses those types), and swaggercheck checks the shapes against real responses.
- `GET /func/bus/config` documents both outcomes: 302 with a `Location` header (text/html body) when configured, and a 200 envelope with 200404 when not.
- New targeted scenarios: FUN-026 (missing fields, funnel 500, 412/416 per query, no-API after clearing, restoring bindings through bind/zf and bind/oauth between steps) and YXY-006 (record without yxy binding, consumption with the card not bound). Every documented code of the 21 operations is now observed, so the allowlist is unchanged (8 items from b2).

## D-047 (2026-12-10) Func content group documented; nullable list envelopes (Step 6.1, batch b4)

- 14 operations are annotated: home get/update, lost list and kind list, notices, supplies QA/list, personal info get/save, borrow apply/list/cancel, theme list/choose. Runtime output is unchanged. The `gin.H` and map payloads (lost page, supply groups, user themes) are documented with documentation-only DTOs in funcdto.go.
- List adapters that keep nil as nil emit `data: null`, which swaggercheck caught on the supplies list (SUP-001, campus with no supplies). swag cannot mark `Envelope{data=[]X}` as nullable, so each such list now has its own `XListEnvelope` with an x-nullable data array: applist, announcement, lesson, QA, lost kinds, notices, supply groups, card records, recharge records, usage records. Borrow records and home items are never null and keep `Envelope{data=[]X}`.
- Legacy panics: when a stored personal contact cannot be decrypted, apply-borrow returns HTTP 500 with an empty body (SUP-004). This is documented as `@Failure 500`. swaggercheck now accepts an empty-body 5xx when that status is documented; it is counted separately and never as a success validation.
- A missing `page_size` on /func/lost was expected to fail JSON serialization. It was observed to return 200500, and both the docs and a new LST-001 step say so.

## D-048 (2026-12-10) Admin/ForU/StuAC/init documented; Step 6.1 complete (batch b5)

- 52 operations are annotated: admin ×21, foru ×9, stuac ×19, plus `GET /init`, `POST /encrypt` and `POST /systeminfo`. All 103 legacy operations are now in doc/swagger, and each has `x-error-codes` and `x-init-state` (x-auth: login 43, admin 21, stuac 19, foru 9, public 11).
- `SetEncryptKey` and `SetSystemInfo` are mounted twice: under /admin/set (admin, initialized) and under the init group (public, uninitialized). One swag block cannot carry two x-auth/x-init-state pairs, so the init mounts are documented on two documentation-only functions in sysconfig.go (`setEncryptKeyBeforeInit`, `setSystemInfoBeforeInit`). Routing and runtime code are unchanged.
- `GET /init` keeps the legacy double write: when the write fails, the 200500 envelope is followed by a success envelope. This is described in the operation, not modeled as a code.
- `/admin/user/status` does not list 200501, because its query has no binding rules, so that code is unreachable.
- Legacy panics (empty-body HTTP 500) are documented as `@Failure 500` on upload_img, foru lost/notice insert and lost update, stuac supplies update/delete, student-info and supplies-import. Each one was observed by an existing scenario.
- New generated sweep SWP-004: a logged-in ordinary student calls every admin/foru/stuac route (49 routes, taken from the spec's x-auth) and gets 200502. New targeted scenarios: ADM-043 (init-mount 200500 with the configs table renamed before init), SUP-030 (batch check with a rejected record 200522; invalid JSON 200501 on batch return, cancel return, QA/supplies update) and LST-030 (ForU list and update 200501). Every documented code is observed; the allowlist is still the 8 b2 items (WeChat G-1 and oauth 200527).
- api.md now names the open pre-initialization routes (`/init`, `/encrypt`, `/systeminfo`). Earlier it said `/init/*`, which does not exist.

## D-049 (2026-12-10) Owner decision: fix Q-004 and Q-005; approved behavior changes in the harness

- Owner decision (2026-12-10): fix Q-004 and Q-005 the way the implementer proposes.
- Q-004 fix (minimal visible change): lesson update and delete now match `id AND username = caller` in the repository. Another user's lesson, or an unknown id, is left untouched and the response is still success, the same as legacy's answer for unknown ids. Update no longer reassigns a lesson to the caller. Delete now resolves the session user first and returns 200503 when that user no longer exists; legacy deleted without reading the session.
- Q-005 fix: the grant loop records slice indexes instead of pointers into a slice that may grow, so every listed existing student is granted. The capacity-20 construction that reproduced the loss is removed. Unchanged: request order, duplicates, invalid-id reporting, the last-row-wins choice for duplicate permission rows, and the error paths.
- Harness: a step may now carry `approvedChange {id, legacy, candidate, candidateSQL}`. The ID must be listed in `doc/refactor/approvedChanges.csv` (id, decision, summary). The frozen binary is checked against `legacy` and the candidate against `candidate` plus SQL run on the candidate database. Byte-level and state comparison are skipped for that step only. The loader rejects unregistered IDs, missing expectations, and any normal step after an approved-change step, because state can differ from that point. The report counts `approvedChangeSteps`. `expect` gains `contains` for non-envelope bodies.
- Scenarios: the cross-user steps moved from FUN-010 into FUN-011 (4 approved-change steps with SQL proof). THM-003's first grant no longer triggers slice growth, so both sides stay identical; the growth case is THM-005 (approved change; the candidate grants 21 of 21). Negative check: with the frozen legacy binary as candidate, every approved-change check fails (1 of 21 grants saved; the lesson is reassigned to the other user and then deleted).

## D-050 (2026-12-10) Owner decision: Swagger UI only outside production, no /api/health (Step 6.2)

- Owner decisions (2026-12-10): no `/api/health`; production does not expose the docs for now. The mount path is the proposed `/api/swagger/*`. No publication target was named, so the default is the CI build artifact plus the committed doc/swagger.
- `register/route_docs.go` mounts gin-swagger v1.6.1 (with swaggo/files v1.0.1 and swaggo/swag v1.16.6 as runtime dependencies) at `GET /api/swagger/*any`, only when the raw `app.env` is exactly `dev` or `test`. mygo's `AppEnv()` is not used because it maps an unset or unknown value to dev. An unloaded config (routedump) also means disabled. The route sits on the engine, outside the init-state guards, and is not a business route. Production and legacy keep 200404 on these paths.
- `make swagger` now also writes doc/swagger/docs.go (generated, package `swagger`, imported by the docs route). New targets: `make verify-swagger-generated` (regenerate, then require no tracked diff and no untracked files in doc/swagger) and `make verify-swagger-coverage` (routedump against the spec: 103 routes, 0 missing, 0 surplus; only `GET /api/swagger/*any` is a named helper exclusion). `verify-swagger` now starts with the coverage check.
- CI (.github/workflows/go.yml) gains a `swagger` job: generation check, coverage check, and upload of swagger.json, swagger.yaml and api.md as artifact `swagger-<sha>`. `go test ./...` now includes register/route_docs_test.go: env matrix, unloaded config, and mounted/unmounted responses.
- DOC-001 (approved change DOCS-UI) shows that the candidate in the test environment serves the spec and UI (checked by content, not just status), and that the same session cookie still authenticates `/api/user/info`. Before the content check was added, a stale candidate binary passed on status alone (the 200404 envelope is also HTTP 200). That gap was closed and the stale binary now fails.
- api.md documents access, the cookie flow, the single source of truth, and Apifox import of the generated spec.

## D-051 (2026-12-10) Step 7.1 acceptance gate: harness and gap closures, CI without dependency mutation

- H-1 fixed: the harness compares wall-clock and monotonic elapsed time for every step and for the whole run, and marks the run environment-invalid (exit 3) when they differ by more than 2 s. macOS stops the monotonic clock during sleep, which is why the D-040 Maintenance Sleep went unnoticed. tests/contract/harness/stall_test.go includes that case.
- G-5 closed: the new `concurrent` step sends a batch of requests in parallel on each side and compares responses as a sorted multiset; state is compared as usual and stub calls are merged in sorted order. CON-001 (20 approvals, then 20 returns, on one supply) and CON-002 (10 subscription bumps) pass. A read-modify-write mutant of the subscription counter is detected (legacy count 11, mutant 2), so the scenarios prove that the candidate kept legacy's atomic SQL expressions (`stock = stock - ?`, `count = count + 1`).
- G-6 and G-8 are closed by the owner decisions already recorded in D-008 (log format change accepted; the baseline schema is legacy AutoMigrate).
- G-1 remains not differentially verified: the WeChat SDK's host is fixed. tests/unit/compatlegacy/wechat_test.go drives both success branches through the injected code-to-openID port and compares the bytes with the frozen legacy literal; a field-swap mutation fails it. A differential run needs a Linux container setup with a test CA and a TLS-intercepting stub. This is an owner decision.
- routeast now follows same-package helper functions and records session helpers and application-service calls, so routeMapping.csv is complete: 103 rows, no empty cell ("none" means extracted and empty), doc_operation taken from the spec, latest_evidence reports/7.1. Inventory comparators are unaffected, because they check only that a contract exists.
- `make verify-refactor` is now the single aggregate: route inventory, verify-swagger, no-runtime DDL, schema baseline, generated code, Swagger generation and comments. Sensitivity runs separately (about 15 minutes). CI replaces `go get .` with `go mod download` + `go mod verify`, adds gofmt, vet, the release build, the harness and deploy/sql modules, the comment audit and a `contract-gate` job (`make verify-refactor`, full history for the frozen 5e35679 build), and gains `workflow_dispatch`. All commands pass locally; the workflow has not yet run on GitHub.
- Acceptance matrix: doc/refactor/acceptance-7.1.md.

## D-052 (2026-12-12) Owner decision: accept unit-level evidence for G-1

- Owner decision (2026-12-12): accept the unit-level evidence for the WeChat success path (G-1); do not build the Linux container setup with a TLS-intercepting stub.
- Evidence relied on: tests/unit/compatlegacy/wechat_test.go (both success branches through the injected code-to-openID port, byte comparison with the frozen legacy literal, cookie attributes, upper-casing, default theme permission; a field-swap mutation fails it). The failure branches stay covered by the differential gate (USR-003). The 7 G-1 items in doc/refactor/swaggerUnverified.csv stay allowlisted and now cite D-052.
- Residual risk accepted by the owner: differences that only appear with a real Code2Session response (for example SDK-level decoding) are not compared between the binaries.

## D-053 (2026-12-12) Owner decision: run CI on refactor branches

- Owner decision (2026-12-12): add a push trigger for `refactor/**` so the updated workflow (build, swagger, contract-gate) runs on the refactor branch without a PR. `workflow_dispatch` alone cannot be used from this branch because the default branch's workflow does not declare it yet.
- The run happens on the fork the branch is pushed to (FicrousWAY/WeJH-Go) and needs Actions enabled there.

## D-054 (2026-12-12) Step 7.2: rollback rehearsal and delivery

- The harness gains `-rehearse-rollback`: one database and one Redis are used in turn by the candidate (dbmigrate schema, DML-only account), the frozen legacy binary (attached to the same data; AutoMigrate at start) and the candidate again. `Side.setup` was split into `writeConfig` plus `attach` so that a side can join existing data without dropping it.
- The rehearsal checks: startup on the other build's data; that the business schema is unchanged by legacy AutoMigrate; no startup writes; `schema_migrations` untouched; candidate-issued sessions valid on legacy and back; byte-identical reads across each switch (with content checks proving the other side's writes are visible); writes after each switch; graceful stop. Result: 18/18 pass (reports/7.2/rehearsal).
- Operator documentation: doc/refactor/operations.md. Final report against the definition of done: doc/refactor/final-report.md.
- Not rehearsed: legacy with a DML-only account (legacy always had DDL rights); a production data copy (D-008); the memory session driver for rollback (not viable for legacy logins, G-7).

## D-055 (2026-12-12) Owner decision: port the upstream busconfig route and use upstream main as the reference

- Trigger: the route check against zjutjh/WeJH-Go `main` (reports/route-check) found `POST /api/admin/set/busconfig`, added upstream in 6c9d098 (PR #119, merged 2026-11-04) after the freeze at 5e35679. Owner decision (2026-12-12): port it.
- Port: `sysconfig.Store.SetBusConfigURL` (the same `set` as every config key: Redis first, then upsert of `busConfigUrlKey`, as legacy `setConfig`) and `legacy.SetBusConfig`, which copies upstream's validation exactly (`url` required; parsed URL must have a host and an http/https scheme, otherwise 200501; write failure 200500). It is registered under `/api/admin/set` behind RequireInit and RequireAdmin, as upstream does, and documented in Swagger (104 operations).
- Reference: `scripts/build_contract_bins.sh` now builds the reference legacy binary from upstream main 92391c721bbe645e9576691cecd1cfb50adbb7be. Because that commit is not in the fork, the script fetches exactly that commit from the original repository when it is missing. `doc/refactor/routeContracts.json` is upstream main's inventory (104 routes); the inventory baseline is reports/route-check/routes-upstream-main. The baseline migration is unchanged, because PR #119 changes no model.
- Tests: ADM-044 (from the route-check scenario, plus a 200500 step with the configs table renamed); SWP-001/003/004 include the route. `scripts/gen_route_mapping.py` now keeps existing route ids (new routes get the next free id: busconfig is R104), so ids cited in older log entries stay valid.
- Upstream `dev` (10e0738) changes only funnel internals, is not merged into main, and was not ported.

## D-056 (2026-12-30) Owner request: simplify the architecture, decouple modules, reduce latency

Owner request (2026-12-30): re-check the project against the original requirements, optimize the architecture, remove redundant logic and frameworks, decouple the modules, and keep query and overall cost as low as possible because response time matters. The runbook excludes such work from the compatibility refactor itself, so this is a separate change on top of it. Every non-negotiable requirement still applies: responses, codes, cookies, database, Redis, file and outbound-call effects stay identical to upstream main, and the differential gate decides.

### Query cost
- Migration 000002 adds ten lookup indexes (`doc/refactor/approvedSchema.csv`). Legacy text columns are `longtext` without indexes, so login and every per-user query scanned whole tables. Indexes only: no column, constraint or uniqueness change. `RequiredSchemaVersion` is 2. An index on `borrow_records.supplies_id` was measured and rejected, because the optimizer then chose a worse plan for the admin list.
- `dbmigrate check` compares with the schema at the recorded version (the baseline when unversioned); `adopt` records the newest version that matches (1 for a legacy database), and `up` then applies 000002.
- Connection settings (config/database): client-side parameter interpolation (one round trip per statement instead of PREPARE + EXECUTE), no implicit transaction around single statements (explicit transactions are unchanged), up to 100 idle connections instead of 2, and at most 100 open connections (legacy had no limit and exhausted MySQL under 32 concurrent exports).
- The 000002 indexes changed the row order of two queries that had no ORDER BY (admin records filtered by status, export). They now order by primary key explicitly, which is the order legacy returned in practice.
- Repeated queries removed: borrow lists load all supplies with one query; the admin list resolves its records with one UNION ALL query that keeps legacy's per-row condition, order and LIMIT 1; batch approval and return no longer re-read what they just read; supply deletion reads the borrow records once; the theme list reads the permission row once; binding yxy writes the user row once instead of three times.

### Redis and session cost
- One MGET per request reads the initialization flag and the encryption key; the key then travels in the request context, so decrypting N records no longer costs N reads. `/api/info` reads its nine values with one MGET.
- config/session/store.go replaces redigo + redistore with a store on the application's go-redis client. Keys, gob encoding, signing, TTL and cookies are the same, so sessions are shared with legacy in both directions (rollback rehearsal). redistore sent a PING before every command.

### Waiting for external services
- app/infrastructure/httpclient is the only HTTP client (15 s timeout, no redirects, proxy from the environment, cookies kept across funnel retries, as legacy) and keeps up to 100 idle connections per host instead of 2. Errors and logs no longer contain the request URL, which can hold account identifiers.
- The yxy "silent login" after a card balance or card record query runs in the background. Its result was always ignored; the outbound request is still sent and is compared by the harness (sensitivity case `background-call`). Shutdown waits for it within the 5 s limit.

### Structure
- Adapters share one set of protocol helpers (app/compat/legacy/respond.go). The guard loads the current user once per request and admin handlers reuse it; the second authorization check inside admin handlers could never fail and is gone.
- No global clients or configuration: `register.Resources` holds the connections and external clients, and `Route(r, res)` passes them on. app/apiException holds only error values and no longer depends on gin.
- The users table belongs to the user module. Theme, theme preference and yxy unbinding go through it. The circuit breaker is part of the funnel client.
- tests/unit/architecture enforces the import direction, the independence of application modules, one repository per table, and that `*gin.Context` never enters the application layer.
- The last rule fixes a real defect that predates this change: `*gin.Context` was passed as `context.Context`. gin reuses that object, and a database transaction can still read it after the request ends. The race detector reported it on the full gate; handlers now pass an immutable request context, and the race-enabled gate is clean.
- Removed: app/utils/{fetch,circuitBreaker,stateCode}, config/{api,circuitBreaker,config,wechat}, themepreference packages, and the modules silenceper/wechat, boj/redistore, gomodule/redigo, bytedance/gopkg, gomemcache, fatih/structs and tidwall/*. The WeChat SDK was used for one GET request; app/infrastructure/wechatClient replaces it. Its success and error decoding is unit-tested, because the real service is unreachable from the harness (G-1 stays accepted by D-052, now with our own decoding).
- Kept: the empty cron registration, because it belongs to the gbc-template skeleton the owner approved (S4, D-037).
- Behavior visible to operators only: configuration is read once (the file watcher had no effect), `wechat.driver` is no longer read, and a missing `biz.zf_circuit.duration` now stops startup with a message instead of a panic.

### Verification tooling
- The harness runs in parallel shards (`-shards`, own ports, databases and Redis pair per shard), so the full gate takes about 40 s and the slow suite about 70 s. `-bench` measures one build and reads MySQL and Redis server counters.
- `approvedSchema.csv` lists the only schema differences the gate accepts; each must exist on the candidate and be absent on legacy.
- New scenarios SUP-031 and SUP-032 cover the batched queries: 230 records, exact duplicates, soft-deleted, missing and id-0 supplies, NULL times, case-insensitive matching, and stock running out half-way through a batch. Sensitivity grew from 8 to 12 cases.

## D-057 (2026-12-30) Owner decision: fix Q-007, keep the session on database errors

- Owner decision (2026-12-30): fix Q-007 as proposed.
- Fix (`currentUser` in app/compat/legacy/respond.go): the session id is deleted only when the repository reports `user.ErrNotFound`. Any other lookup error ends the request but leaves the session, so the next request works once the database recovers. The change applies to every route that loads the user, including the admin guards and session login.
- Unchanged: the response in both cases (200503; 200500 on `/api/user/login/session`), and clearing the session of a user who no longer exists (USR-030 still compares that state with legacy).
- After an error the candidate also sends no `Set-Cookie` header, because it no longer rewrites the session.
- Harness: approved change `Q-007`. The two steps around each `users` outage in USR-004, USR-005 and USR-006 now assert both sides separately, and USR-004 gained two steps for a user who really disappears (8 steps in total). Sensitivity cases `session-kept` (old behavior restored) and `session-cleared` (never cleared) cover both directions. tests/unit/compatlegacy/session_test.go checks the same sequence without a database and fails with the old condition.
