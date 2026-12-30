#!/usr/bin/env bash
# Step 4.2 checks: the candidate never runs DDL and refuses incompatible schemas.
#   scripts/verify_no_runtime_ddl.sh <report-dir>
# Run after scripts/verify_legacy_equivalence.sh (it reuses the candidate binary, its fixture config and
# the SQL-built schema wejh_contract_cand with the DML-only account). Exit non-zero on any failure.
set -euo pipefail
repo="$(cd "$(dirname "$0")/.." && pwd)"
out="${1:?usage: $0 <report-dir>}"
mkdir -p "$out"
cd "$repo"
D="${DOCKER:-$(command -v docker || echo /Applications/Docker.app/Contents/Resources/bin/docker)}"
q() { "$D" exec wejh-contract-mysql mysql -uroot -pcontract --default-character-set=utf8mb4 -N --raw -e "$1" 2>/dev/null; }
fail() { echo "FAIL: $*" | tee -a "$out/summary.txt"; exit 1; }
pass() { echo "PASS: $*" | tee -a "$out/summary.txt"; }
: > "$out/summary.txt"
cand_cfg="$repo/.refactor/contract-work/cand/conf/config.yaml"
[ -f "$cand_cfg" ] || fail "run scripts/verify_legacy_equivalence.sh first"
schema() { q "SELECT table_name, column_name, column_type, is_nullable, IFNULL(column_default,'<NULL>'), extra, column_comment FROM information_schema.columns WHERE table_schema='$1' ORDER BY 1,2; SELECT table_name, index_name, column_name FROM information_schema.statistics WHERE table_schema='$1' ORDER BY 1,2,3"; }

# 1. Static: no schema-mutating GORM calls in candidate runtime code (tests, deploy tooling and the frozen
#    reference under .refactor are excluded by construction).
grep -rnE 'AutoMigrate|\.Migrator\(\)|CreateTable\(|DropTable\(' app config register main.go | grep -vE '^[^:]+:[0-9]+:[[:space:]]*//' > "$out/static-search.txt" || true
if [ -s "$out/static-search.txt" ]; then
  fail "schema-mutating calls found in runtime code (see static-search.txt)"
fi
pass "no AutoMigrate/Migrator/CreateTable/DropTable in app, config, register or main.go"

# 2. The candidate's runtime account cannot run DDL.
grep -q 'username: wejh_cand_dml' "$cand_cfg" || fail "candidate config does not use the DML-only account"
q "SHOW GRANTS FOR 'wejh_cand_dml'@'%'" > "$out/grants.txt"
grep -q 'SELECT, INSERT, UPDATE, DELETE ON `wejh_contract_cand`' "$out/grants.txt" || fail "unexpected grants"
grep -qiE 'CREATE|ALTER|DROP|INDEX|ALL PRIVILEGES' "$out/grants.txt" && fail "DML account has DDL privileges"
pass "candidate runs as wejh_cand_dml with SELECT, INSERT, UPDATE, DELETE only"

start_cand() { # $1 work dir; prints pid
  (cd "$1" && exec env HTTP_PROXY=http://127.0.0.1:9 HTTPS_PROXY=http://127.0.0.1:9 NO_PROXY=127.0.0.1 "$repo/.refactor/bin/candidate.bin" > process.log 2>&1) &
  echo $!
}

# 3. Startup on a compatible schema changes nothing.
w="$repo/.refactor/ddl-work/ok"; mkdir -p "$w/conf" "$w/img"; cp "$cand_cfg" "$w/conf/config.yaml"
schema wejh_contract_cand > "$out/schema-before.txt"
pid=$(start_cand "$w"); sleep 3
kill -0 "$pid" 2>/dev/null || { cat "$w/process.log" > "$out/ok-process.log"; fail "candidate did not stay up on a compatible schema"; }
kill -TERM "$pid"; wait "$pid" 2>/dev/null || true
schema wejh_contract_cand > "$out/schema-after.txt"
cmp -s "$out/schema-before.txt" "$out/schema-after.txt" || fail "schema changed during candidate startup"
pass "candidate started on the SQL-built schema with DDL denied; schema identical before/after"

# 4. Incompatible schemas give a clear startup error (root account, so only the version check can fail).
incompatible() { # $1 name, $2 setup SQL, $3 expected message
  local db="ddl_$1" w="$repo/.refactor/ddl-work/$1"
  q "DROP DATABASE IF EXISTS $db; CREATE DATABASE $db DEFAULT CHARACTER SET utf8mb4"
  [ -n "$2" ] && q "$2"
  mkdir -p "$w/conf" "$w/img"
  sed -e "s/database: wejh_contract_cand/database: $db/" -e 's/username: wejh_cand_dml/username: root/' -e 's/password: "contract-dml"/password: "contract"/' "$cand_cfg" > "$w/conf/config.yaml"
  local p; p=$(start_cand "$w")
  for _ in $(seq 1 50); do kill -0 "$p" 2>/dev/null || break; sleep 0.2; done
  if kill -0 "$p" 2>/dev/null; then kill -TERM "$p"; fail "$1: candidate kept running on an incompatible schema"; fi
  wait "$p" 2>/dev/null && fail "$1: candidate exited 0"
  grep -h 'Database schema check failed' "$w/process.log" "$w/logs/app.log" 2>/dev/null > "$out/$1.txt" || true
  grep -q "$3" "$out/$1.txt" || fail "$1: expected message '$3' not found"
  q "DROP DATABASE IF EXISTS $db"
  pass "$1: startup refused with '$3'"
}
incompatible no_version "" "cannot read schema_migrations"
required=$(sed -n 's/^const RequiredSchemaVersion = //p' config/database/database.go)
for v in $((required - 1)) $((required + 1)); do  # a database that still needs `dbmigrate up`, and one that is too new
  incompatible "version_$v" "CREATE TABLE ddl_version_$v.schema_migrations (version bigint NOT NULL PRIMARY KEY, dirty tinyint(1) NOT NULL); INSERT INTO ddl_version_$v.schema_migrations VALUES ($v, 0)" "version $v does not match the version $required"
done
incompatible dirty "CREATE TABLE ddl_dirty.schema_migrations (version bigint NOT NULL PRIMARY KEY, dirty tinyint(1) NOT NULL); INSERT INTO ddl_dirty.schema_migrations VALUES ($required, 1)" "is dirty"
incompatible empty_version "CREATE TABLE ddl_empty_version.schema_migrations (version bigint NOT NULL PRIMARY KEY, dirty tinyint(1) NOT NULL)" "has no version row"

# 5. A malformed listen address is refused at startup instead of binding an unexpected port.
w="$repo/.refactor/ddl-work/bad_addr"; mkdir -p "$w/conf" "$w/img"
sed -e 's/addr: ":18082"/addr: "18082"/' "$cand_cfg" > "$w/conf/config.yaml"
grep -q 'addr: "18082"' "$w/conf/config.yaml" || fail "could not prepare the bad_addr config"
p=$(start_cand "$w")
for _ in $(seq 1 50); do kill -0 "$p" 2>/dev/null || break; sleep 0.2; done
if kill -0 "$p" 2>/dev/null; then kill -TERM "$p"; fail "bad_addr: candidate kept running"; fi
grep -q 'Invalid http_server.addr' "$w/logs/app.log" 2>/dev/null || fail "bad_addr: expected 'Invalid http_server.addr' in the log"
pass "bad_addr: http_server.addr \"18082\" refused at startup"
echo "ALL PASS" | tee -a "$out/summary.txt"
