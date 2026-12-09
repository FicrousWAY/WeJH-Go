# Step 0.2 attempt a1 — pinned upstream sources and default differences

Captured 2026-10-29 (Asia/Singapore). Sources were shallow-fetched at exact commits into `.refactor/upstream/` (git-ignored, outside the Go module build via the leading dot).

## Source identities

| Repo | Pinned commit | Remote HEAD at capture | Notes |
| --- | --- | --- | --- |
| zjutjh/gbc | 7a54e3d9ee08fa9e2b6c8b9eb554b65ac41d0129 | same | `git ls-remote` HEAD matched |
| zjutjh/mygo | dcf0370990a8104af063f0a9a367b74c675264be | same | latest tag v1.6.11 = e0313d7; `git diff --stat v1.6.11 HEAD` = 2 files (jwt/middleware/auth.go, kit/code.go), 2+/1- |
| zjutjh/gbc-template | 7c5ff371b99f98ed2581d8b2043fcfb0a307e9ca | same | go.mod: go 1.24.7, gin 1.11.0, mygo v1.6.11, gen v0.3.26, gorm 1.31.0 |

## Verified CLI/API signatures (read from source, not invented)

- `gbc new {app} [path]` (`cmd/project_create.go`, `cobra.RangeArgs(1, 2)`) runs `git clone git@github.com:zjutjh/gbc-template.git` (SSH, `config/gbc.go`) and then upgrades mygo.
- `gbc api <key>` with `--body --query --header --uri` (`cmd/template_api.go`).
- `gbc codegen` with `--store-dir register/generate`, `--algorithm`, `--build-tags` (`cmd/business_code_gen.go`): business status registration only. No ORM or Swagger command exists.
- Template generator `cmd/gen/generate.go`: `command.Execute(register.Boot, ...)` → `gen.NewGenerator(OutPath ./dao/query, WithDefaultQuery|WithQueryInterface)` → `UseDB(ndb.Pick())` → tinyint→int8 map → `GenerateModel` with `soft_delete.DeletedAt` milli → `ApplyBasic` → `Execute`. It boots the whole app (config, DB); the legacy-compatible generator must not copy that boot dependency, tinyint map or milli soft delete.
- mygo `reply.Reply`: HTTP 200, `{code, message, data}`, `ctx.Abort()`. Legacy uses `{code, msg, data}` → must not be used on legacy routes.

## Default differences that affect compatibility (mygo vs legacy)

| Area | Legacy (5e35679) | mygo dcf0370 default | Consequence |
| --- | --- | --- | --- |
| Engine middleware | `gin.Default()` (Logger + Recovery → plain 500), `cors.Default()`, `ErrHandler` | `gin.New()` + `requestid.New()` + custom logger + `RecoveryWithWriter(recoveryHandler)` | requestid adds an `X-Request-ID` response header; panic response body differs. Not adoptable as-is on legacy routes. |
| Server | `server.port` config, `ReadHeaderTimeout: 2s`, 5 s shutdown | `http_server.addr` default `:8888`, no ReadHeaderTimeout, 10 s shutdown wait | Must keep legacy values. |
| DB | DSN `loc=Local`, `parseTime=True`, `TranslateError` false, AutoMigrate at start | DSN `loc=Local` (configurable), `TranslateError: true`, `SkipDefaultTransaction: false`, `PrepareStmt: false`, logger Warn | TranslateError changes error identity (e.g. duplicate key) — must be set false or verified per use case. |
| Session | gin-contrib/sessions redis store (gob, key `id` int, secret `secret`), `Path=/api`, `MaxAge=7d` | mygo session package (separate config/redistore) | Keep gin-contrib/sessions unless an isolated migration proves equivalence. |
| Swagger | none (handwritten `doc/apis`) | native CM metadata, envelope `code/message/data` | Default documentation choice stays swaggo. |

## Reference scaffold

`gbc new` was **not executed**: it clones over SSH from the moving `main` and then upgrades mygo to latest, which would not be a pinned reference. The pinned `gbc-template` checkout at 7c5ff37 is used as the reference scaffold (it is exactly the tree `gbc new` clones). No application file, schema or behavior changed in this step.
