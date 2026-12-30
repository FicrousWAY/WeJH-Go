# Operations: release, rollback and recovery (Step 7.2)

This is the operator's reference for moving production from the legacy build (the original repository's main, zjutjh/WeJH-Go 92391c7; D-055) to the
refactored build, and back if needed. Nothing here was executed against production; every procedure below was
rehearsed on disposable Docker MySQL/Redis fixtures (evidence: `doc/refactor/reports/q-007/rollback.txt`).

## 1. What changes for operators

| Topic | Legacy (upstream main 92391c7) | Refactored build |
| --- | --- | --- |
| Binary start | `./wejh` (runs the HTTP server) | `./wejh` (default command is the HTTP server; `./wejh server` is the same, `./wejh cron` runs the cron jobs alone) |
| Config file | `./config.yaml` | `./conf/config.yaml` (mygo format; key mapping in decisions.md D-008; `--config` selects another directory) |
| Schema | created/altered by GORM AutoMigrate at every start | owned by `deploy/sql/migrations`; the app never runs DDL and refuses to start on a missing, dirty or mismatched schema version |
| Schema version | none | 2: 000001 is the legacy schema, 000002 adds 10 lookup indexes and no column (D-056). The app refuses any other version |
| MySQL connections | no upper limit, 2 idle | at most 100 per instance, up to 100 idle (`db.max_open_conns`, `db.max_idle_conns`); keep instances × limit below `max_connections` (default 151) |
| Database account | had DDL rights (runs AutoMigrate at start) | DML only (`SELECT, INSERT, UPDATE, DELETE`) is enough |
| Logs | WeJH-SDK zap, `log.loggerDir`/`log.name` | nlog JSON lines at `log.filename` (D-010) |
| JSON encoder | README release build used `-tags jsoniter` | default `encoding/json` (D-008); responses are byte-identical in the gate |
| Swagger UI | none | `/api/swagger/*` only when `app.env` is exactly `dev` or `test` (D-050); production keeps 200404 there |
| Session store | Redis, cookie `wejh-session`, store secret unchanged | same keys, encoding, name and secret: sessions are shared in both directions |
| Removed settings | `wechat.driver` (memory/redis) | not read any more: the only WeChat call is code2Session, which uses no cache |
| Config reload | file watched, but no setting was re-read | read once at start; restart after a change |

Pinned versions: Go 1.24.7, Gin 1.11.0, GORM 1.31.0, GORM Gen 0.3.26, gin-contrib/sessions 1.0.4, mygo 1.6.11,
golang-migrate 4.19.1 (dbmigrate only), swaggo/swag 1.16.6, gin-swagger 1.6.1. Tested database servers: MySQL 9.7.4 LTS,
Redis 8.12.0 (D-008). The production MySQL version and time zone were never provided (Q-002); check them before release.

## 2. Release (legacy → refactored)

1. **Back up** (section 5) and keep the legacy binary, its `config.yaml` and the working directory untouched.
2. **Build**: `make build-linux` (CGO disabled, linux/amd64, default tags). Build the migration tool:
   `cd deploy/sql && go build -o dbmigrate ./cmd/dbmigrate`.
3. **Adopt the existing schema** (no DDL is executed): `dbmigrate -dsn 'USER:PASS@tcp(HOST:3306)/DB' check`, then
   `dbmigrate -dsn ... adopt`. Adopt compares the live business tables with the migrations in a scratch database
   `<DB>__wejh_baseline_check` and records the version only if they are identical; otherwise it changes nothing and
   prints the differences. Fresh databases use `up` instead. Use an account with DDL rights for this step only.
   **Then run `dbmigrate -dsn ... up`**: adopt records version 1 (the legacy schema) and `up` applies 000002, which adds
   10 indexes with `ALGORITHM=INPLACE, LOCK=NONE` (reads and writes continue; no data or column changes). It can run
   while legacy still serves traffic, because legacy works unchanged on the indexed schema (rehearsal phase B). Expect the
   duration to grow with the `users`, `lessons` and `borrow_records` tables; pick a quiet period.
4. **Runtime account**: grant the application account `SELECT, INSERT, UPDATE, DELETE` on the database.
5. **Configure**: convert `config.yaml` to `conf/config.yaml` with the D-008 table. Set `app.env: prod` explicitly
   (an unset value is treated as non-production by mygo, but the docs route only opens for exactly `dev`/`test`).
6. **Start** the new binary from the same working directory, so that `./tmp`, `./img` and `./files` are shared (section 6).
7. **Verify**: `POST /api/info` returns code 1; an existing logged-in browser session still works (`POST /api/user/info`).

## 3. Rollback (refactored → legacy)

Rehearsed (`reports/q-007/rollback.txt`, all 18 checks pass):

1. Stop the refactored binary (SIGTERM; in-flight requests get the 5 s grace period, LIF-003/004).
2. Start the legacy binary with its original `./config.yaml` in the same working directory, with the account it used
   before (the rehearsal used a DDL-capable account, as legacy always had; a DML-only account was not tested for
   legacy). Legacy runs AutoMigrate at startup; on the migrated schema it changed **no** business column or index,
   wrote no data, and left `schema_migrations` as it was.
3. Users stay logged in: a session cookie issued by the refactored build was accepted by legacy, and the reverse.
4. Everything written by the refactored build (lessons, theme preference, announcements, borrow applications) was
   read back by legacy byte for byte. Responses to the same requests were identical before and after the switch.

There is **no automatic DDL rollback**: migrations have no down files. Rolling back the application does not need one:
version 2 differs from the legacy schema only by added indexes, and legacy starts and runs on it without changing them.
If a future migration changes columns, rolling back past it means restoring the backup.

## 4. Roll forward again (legacy → refactored)

Start the refactored binary again; no migration step is needed if legacy ran in between, because legacy's AutoMigrate
leaves the schema (including the 000002 indexes) and `schema_migrations` unchanged (rehearsal phase C). The candidate's version check
passes, and data written by legacy is served identically.

## 5. Backup and restore

- Before release: `mysqldump --single-transaction --routines --triggers DB > wejh-DB-<date>.sql` (this includes
  `schema_migrations` after adopt). Keep the legacy binary and `config.yaml`.
- Redis holds sessions and caches (system config, rooms, yxy tokens, electricity records). Losing it logs every user
  out and refills caches from MySQL/upstream; a snapshot (`BGSAVE`, then copy `dump.rdb`) keeps sessions.
- Restore: stop the app, restore the dump into an empty database, start the binary that matches the restored
  schema version (`dbmigrate version`).

## 6. File mounts and working directory

Both builds use the same relative paths under the working directory; mount them persistently:

| Path | Content |
| --- | --- |
| `./tmp/` | upload staging (`POST /api/foru/upload_img`) |
| `./img/` | converted images, served through the `jpgUrl` prefix; notice deletion removes files here |
| `./files/` | Excel exports (`GET /api/stuac/supplies-borrow/supplies-export`), served through the `fileUrl` prefix |
| `./logs/` (or `log.filename`) | application logs |
| `./conf/config.yaml`, `./config.yaml` | refactored and legacy configuration; both can stay side by side for rollback |

## 7. Background work and probes

- The ZF circuit-breaker liveness probe runs at startup and then every `biz.zf_circuit.duration`
  (legacy `zfCircuit.duration`). It calls the funnel class-table API with the configured probe account; after more than
  50 funnel errors the breaker opens (200527) until a probe succeeds (LIF-001).
- The HTTP server also starts the companion cron jobs when any are configured; `./wejh cron` runs them alone.
- After a successful campus-card query the yxy session is refreshed in the background (legacy made the user wait for it).
  Its result is ignored, as before.
- Shutdown on SIGTERM waits up to 5 s for in-flight requests and background refreshes, and exits 0.

## 8. Known limitations

- Memory session driver: with `session.driver: memory`, every restart logs all users out. Legacy login fails with
  200500 under that driver anyway (G-7), so production must keep the Redis driver.
- The rehearsal used disposable fixtures, not a production data copy (owner decision D-008, G-8).
- The WeChat Code2Session success path is covered by unit tests only (owner decision D-052).
- While the database is unavailable, logged-in requests answer "not logged in" (200503), as legacy does. Sessions are
  kept, so users continue without a new login once it recovers (D-057); legacy cleared them, and does so again after a
  rollback.
