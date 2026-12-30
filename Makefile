build:
	go build -o wejh

build-linux:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o wejh

# ---- Refactor verification gates (see doc/claudeCodeRefactor.en.md) ----
# The gates share one set of fixture containers (contract_env.sh up recreates them) and later gates reuse
# state written by earlier ones, so they must never run in parallel, even under `make -j`.
.NOTPARALLEL:
# Reports go to .refactor/runs/<target>-<timestamp>/ unless REPORT is given.
STAMP := $(shell date +%Y%m%d-%H%M%S)

# Frozen legacy binary vs candidate binary on Docker MySQL/Redis fixtures; all 103 routes must be covered.
verify-legacy-equivalence:
	scripts/verify_legacy_equivalence.sh $(or $(REPORT),.refactor/runs/equivalence-$(STAMP)) -require-full-coverage

# Slow suite (timeouts, transport errors, breaker/probe recovery, shutdown timing; a few minutes); not part of the per-batch gate.
verify-legacy-slow:
	scripts/contract_env.sh up
	scripts/build_contract_bins.sh >/dev/null
	cd tests/contract/harness && go build -o ../../../.refactor/bin/harness .
	cd deploy/sql && go build -o ../../.refactor/bin/dbmigrate ./cmd/dbmigrate
	.refactor/bin/harness -shards 4 -ref .refactor/bin/legacy.bin -cand .refactor/bin/candidate.bin -out $(or $(REPORT),.refactor/runs/slow-$(STAMP)) -probe-duration 10s -scenarios 'tests/contract/scenarios-slow/*.yaml'

# Step 4.1 checks for deploy/sql/migrations on disposable databases (run after one equivalence gate run,
# which writes the legacy fixture config it reuses).
verify-schema-baseline:
	scripts/verify_schema_baseline.sh $(or $(REPORT),.refactor/runs/schema-$(STAMP))

# Step 4.2 checks: no runtime DDL (DML-only account, schema unchanged by startup) and clear refusal of
# missing/mismatched/dirty schema versions. Run after verify-legacy-equivalence.
verify-no-runtime-ddl:
	scripts/verify_no_runtime_ddl.sh $(or $(REPORT),.refactor/runs/no-ddl-$(STAMP))

# Regenerate dao/model and dao/query from a disposable database built by deploy/sql migrations (Step 5.1).
gen:
	scripts/contract_env.sh up
	cd deploy/sql && go build -o ../../.refactor/bin/dbmigrate ./cmd/dbmigrate
	docker exec wejh-contract-mysql mysql -uroot -pcontract -e "DROP DATABASE IF EXISTS wejh_gen_dev; CREATE DATABASE wejh_gen_dev DEFAULT CHARACTER SET utf8mb4" 2>/dev/null
	.refactor/bin/dbmigrate -dsn 'root:contract@tcp(127.0.0.1:13306)/wejh_gen_dev' up
	go run ./cmd/gen -dsn 'root:contract@tcp(127.0.0.1:13306)/wejh_gen_dev'

# Step 5.1 checks: fresh generation equals dao/, determinism, no DDL, metadata vs schema, build, comments.
verify-generated:
	scripts/verify_generated.sh $(or $(REPORT),.refactor/runs/generated-$(STAMP))

# Proves the harness fails on deliberate response/DB/Redis/external-call/Cookie/file/status changes.
verify-harness-sensitivity:
	scripts/perturbation_check.sh $(or $(REPORT),.refactor/runs/perturb-$(STAMP))

# Static AST route inventory reconciled with the runtime Gin registration for the candidate tree.
verify-route-inventory:
	scripts/route_inventory.sh . $(or $(REPORT),.refactor/runs/routes-$(STAMP))

# AST audit of trailing Chinese purpose comments on every project-owned function and closure.
# Fails until the Step 5.4 sweep annotates the legacy code.
verify-function-comments:
	go run ./tests/contract/tools/funccomment -summary $$(ls -d app config cmd register dao tests main.go 2>/dev/null)

# Step 7.1 aggregate gate; exits non-zero if any gate fails. verify-swagger runs the route coverage check, the full
# differential gate, the slow suite and the response-based doc check; no-runtime-ddl and schema-baseline reuse the
# fixture state it leaves. Each gate writes its own report under .refactor/runs/ (do not pass one REPORT for all).
# The harness sensitivity check (verify-harness-sensitivity, about two minutes) is run separately.
verify-refactor: verify-route-inventory verify-swagger verify-no-runtime-ddl verify-schema-baseline verify-generated verify-swagger-generated verify-function-comments

# ---- Swagger (Phase 6; doc/refactor/plan-swagger.md) ----
SWAG := go run github.com/swaggo/swag/cmd/swag@v1.16.6

# Regenerate doc/swagger/swagger.{json,yaml} from the annotations (pinned swag; never edit the output by hand).
swagger:
	$(SWAG) init -g main.go -d ./,./app/compat/legacy --exclude ./dao,./tests,./.refactor --md doc/swagger/md -o doc/swagger --outputTypes go,json,yaml

# Gate and slow suite with full per-step observations, then validate every documented operation against the real
# candidate responses of both runs (the slow suite reaches states such as an open circuit breaker).
# Step 6.2: regenerating from the annotations must reproduce the committed doc/swagger exactly
# (tracked files unchanged and no new untracked files).
verify-swagger-generated: swagger
	git diff --exit-code -- doc/swagger
	git ls-files --others --exclude-standard -- doc/swagger > .refactor/swagger-untracked.txt
	test ! -s .refactor/swagger-untracked.txt

# Step 6.2: every registered business route has exactly one documented operation (named helper routes excluded).
verify-swagger-coverage:
	go run ./tests/contract/tools/routedump 2>/dev/null > .refactor/swagger-routes.jsonl
	go run ./tests/contract/tools/swaggercheck -spec doc/swagger/swagger.json -routes .refactor/swagger-routes.jsonl

verify-swagger: verify-swagger-coverage
	scripts/verify_legacy_equivalence.sh $(or $(REPORT),.refactor/runs/swagger-$(STAMP)) -require-full-coverage -full-report
	scripts/verify_legacy_equivalence.sh $(or $(REPORT),.refactor/runs/swagger-$(STAMP))/slow -scenarios 'tests/contract/scenarios-slow/*.yaml' -probe-duration 10s -full-report
	go run ./tests/contract/tools/swaggercheck -spec doc/swagger/swagger.json -report $(or $(REPORT),.refactor/runs/swagger-$(STAMP))/report.json,$(or $(REPORT),.refactor/runs/swagger-$(STAMP))/slow/report.json

.PHONY: swagger verify-swagger verify-swagger-generated verify-swagger-coverage build build-linux gen verify-generated verify-no-runtime-ddl verify-schema-baseline verify-legacy-slow verify-legacy-equivalence verify-harness-sensitivity verify-route-inventory verify-function-comments verify-refactor
