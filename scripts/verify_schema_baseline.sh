#!/usr/bin/env bash
# Checks for the SQL migrations (000001 baseline = legacy AutoMigrate schema, 000002 = lookup indexes), run only against disposable fixture databases.
#   scripts/verify_schema_baseline.sh <report-dir>
# Prerequisite: Docker. Builds the frozen legacy binary and lets it AutoMigrate a disposable schema
# (the legacy reference), then verifies deploy/sql/migrations against it. Exit non-zero on any failure.
set -euo pipefail
repo="$(cd "$(dirname "$0")/.." && pwd)"
out="${1:?usage: $0 <report-dir>}"
mkdir -p "$out"
cd "$repo"
D="${DOCKER:-$(command -v docker || echo /Applications/Docker.app/Contents/Resources/bin/docker)}"
q() { "$D" exec wejh-contract-mysql mysql -uroot -pcontract --default-character-set=utf8mb4 -N --raw -e "$1" 2>/dev/null; }
dsn() { echo "root:contract@tcp(127.0.0.1:13306)/$1"; }
fail() { echo "FAIL: $*" | tee -a "$out/summary.txt"; exit 1; }
pass() { echo "PASS: $*" | tee -a "$out/summary.txt"; }
: > "$out/summary.txt"

scripts/contract_env.sh up >/dev/null
scripts/build_contract_bins.sh >/dev/null
(cd deploy/sql && go build -o "$repo/.refactor/bin/dbmigrate" ./cmd/dbmigrate)
M="$repo/.refactor/bin/dbmigrate"
latest=$(sed -n 's/^const RequiredSchemaVersion = //p' config/database/database.go)  # version required by the application
indexes() { q "select table_name, index_name, group_concat(column_name, ':', ifnull(sub_part,''), ':', collation order by seq_in_index) from information_schema.statistics where table_schema='$1' and table_name<>'schema_migrations' group by 1,2 order by 1,2"; }

# 1. Legacy reference schema: the frozen binary AutoMigrates an empty disposable schema, then exits.
work="$repo/.refactor/schema-work"; command rm -rf "$work"; mkdir -p "$work"
q "DROP DATABASE IF EXISTS bl_legacy; CREATE DATABASE bl_legacy DEFAULT CHARACTER SET utf8mb4"
sed -e 's/name: wejh_contract_ref/name: bl_legacy/' "$repo/.refactor/contract-work/ref/config.yaml" > "$work/config.yaml" 2>/dev/null \
  || fail "run the equivalence gate once first (needs .refactor/contract-work/ref/config.yaml)"
grep -q 'name: bl_legacy' "$work/config.yaml" || fail "could not point legacy config at bl_legacy"
(cd "$work" && exec env HTTP_PROXY=http://127.0.0.1:9 HTTPS_PROXY=http://127.0.0.1:9 NO_PROXY=127.0.0.1 "$repo/.refactor/bin/legacy.bin" > legacy.log 2>&1) &
legacy_pid=$!
for _ in $(seq 1 100); do [ "$(q "select count(*) from information_schema.tables where table_schema='bl_legacy'")" = "18" ] && break; sleep 0.2; done
sleep 1; kill -TERM "$legacy_pid" 2>/dev/null || true; wait "$legacy_pid" 2>/dev/null || true
[ "$(q "select count(*) from information_schema.tables where table_schema='bl_legacy'")" = "18" ] || fail "legacy AutoMigrate did not create 18 tables"
pass "legacy AutoMigrate created 18 business tables in bl_legacy"

# 2. Fresh schema from SQL equals the legacy schema; up is idempotent.
q "DROP DATABASE IF EXISTS bl_fresh; CREATE DATABASE bl_fresh DEFAULT CHARACTER SET utf8mb4"
"$M" -dsn "$(dsn bl_fresh)" up > "$out/fresh-up.txt" 2>&1 || fail "up on fresh database"
grep -q "version=$latest dirty=false" "$out/fresh-up.txt" || fail "fresh database not at version $latest"
"$M" -dsn "$(dsn bl_fresh)" up > "$out/fresh-up-again.txt" 2>&1 || fail "second up"
grep -q "version=$latest dirty=false" "$out/fresh-up-again.txt" || fail "second up changed the version"
pass "fresh database migrated to version $latest; second up is a no-op"
"$M" -dsn "$(dsn bl_fresh)" check > "$out/check-fresh.txt" 2>&1 || fail "fresh database differs from migrations at version $latest"
"$M" -dsn "$(dsn bl_legacy)" check > "$out/check-legacy.txt" 2>&1 || fail "legacy AutoMigrate schema differs from the baseline migration (see check-legacy.txt)"
pass "legacy AutoMigrate schema equals the baseline migration (business tables, columns, defaults, comments, indexes, collation)"

# 3. Existing database with data: seed the legacy-created schema with representative rows (soft delete,
#    nullable borrow/return times, encrypted contact, config/init data, CJK text), copy it, adopt the copy.
q "INSERT INTO bl_legacy.configs (\`key\`, \`value\`, update_time) VALUES ('initKey','True','2024-01-01 00:00:00'),('encryptKey','contractfixture1','2024-01-01 00:00:00');
   INSERT INTO bl_legacy.users (username, type, student_id, jh_password, create_time, theme_preference) VALUES ('admin',3,'','x','2024-01-02 03:04:05.123','auto'),('202301010101',0,'202301010101','y','2024-01-02 03:04:05.456','dark');
   INSERT INTO bl_legacy.supplies (name, kind, spec, campus, organization, stock, borrowed, img, deleted_at) VALUES ('西装','正装','S',2,'学生事务大厅',5,0,'',NULL),('旧西装','正装','XL',2,'学生事务大厅',0,2,'','2025-01-01 00:00:00.789');
   INSERT INTO bl_legacy.borrow_records (name, student_id, contact, campus, supplies_id, count, organization, apply_time, borrow_time, return_time, status) VALUES ('张三','202301010101','enc',2,1,1,'学生事务大厅','2025-02-01 10:00:00',NULL,NULL,1),('李四','202301010102','enc',2,2,2,'学生事务大厅','2025-01-03 09:00:00','2025-01-04 09:00:00','2025-01-10 09:00:00',4);
   INSERT INTO bl_legacy.personal_infos (student_id, name, contact) VALUES ('202301010101','张三','enc');
   INSERT INTO bl_legacy.announcements (title, content, publish_time) VALUES ('标题', REPEAT('长文本',2000), '2024-01-01 00:00:00');"
q "DROP DATABASE IF EXISTS bl_existing; CREATE DATABASE bl_existing DEFAULT CHARACTER SET utf8mb4"
"$D" exec wejh-contract-mysql sh -c 'mysqldump -uroot -pcontract --default-character-set=utf8mb4 --set-gtid-purged=OFF bl_legacy 2>/dev/null | mysql -uroot -pcontract --default-character-set=utf8mb4 bl_existing 2>/dev/null'
[ "$(q "select count(*) from information_schema.tables where table_schema='bl_existing'")" = "18" ] || fail "copy of the seeded legacy database failed"
"$M" -dsn "$(dsn bl_existing)" up > "$out/up-existing.txt" 2>&1 && fail "up on an existing unversioned database must be refused"
grep -q 'use `adopt` instead of `up`' "$out/up-existing.txt" || fail "up refusal message missing"
[ "$(q "select count(*) from information_schema.tables where table_schema='bl_existing' and table_name='schema_migrations'")" = "0" ] || fail "refused up created a version table"
pass "up on an existing unversioned database refused (points to adopt), database left unversioned"
tables=$(q "select group_concat(concat('bl_existing.',table_name)) from information_schema.tables where table_schema='bl_existing'")
rows=$(q "select (select count(*) from bl_existing.users)+(select count(*) from bl_existing.supplies)+(select count(*) from bl_existing.borrow_records)+(select count(*) from bl_existing.configs)+(select count(*) from bl_existing.personal_infos)+(select count(*) from bl_existing.announcements)")
before=$(q "CHECKSUM TABLE $tables" | sort)
"$M" -dsn "$(dsn bl_existing)" adopt > "$out/adopt.txt" 2>&1 || fail "adopt of an equivalent existing database"
grep -q 'version=1 dirty=false' "$out/adopt.txt" || fail "adopt did not record version 1"
after=$(q "CHECKSUM TABLE $tables" | sort)
[ "$before" = "$after" ] || fail "data changed during adopt"
echo "$after" > "$out/adopt-checksums.txt"
"$M" -dsn "$(dsn bl_existing)" adopt > "$out/adopt-again.txt" 2>&1 && fail "second adopt should be refused"
pass "existing database copy (~$rows rows) adopted at version 1 with identical table checksums; re-adopt refused"

# 3b. The adopted copy is upgraded in place: only indexes are added, data and columns stay identical, and it ends up
#     with the same indexes as a fresh database.
"$M" -dsn "$(dsn bl_existing)" up > "$out/up-adopted.txt" 2>&1 || fail "up on the adopted database"
grep -q "version=$latest dirty=false" "$out/up-adopted.txt" || fail "adopted database not at version $latest"
[ "$before" = "$(q "CHECKSUM TABLE $tables" | sort)" ] || fail "data changed during the upgrade"
indexes bl_fresh > "$out/indexes-fresh.txt"; indexes bl_existing > "$out/indexes-upgraded.txt"
cmp -s "$out/indexes-fresh.txt" "$out/indexes-upgraded.txt" || fail "upgraded and fresh databases have different indexes"
"$M" -dsn "$(dsn bl_existing)" check > "$out/check-upgraded.txt" 2>&1 || fail "upgraded database differs from migrations"
pass "adopted copy upgraded to version $latest with identical table checksums and the same indexes as a fresh database"

# 4. Drifted existing database is refused and left unversioned.
q "DROP DATABASE IF EXISTS bl_drift; CREATE DATABASE bl_drift DEFAULT CHARACTER SET utf8mb4"
"$D" exec wejh-contract-mysql sh -c 'mysqldump -uroot -pcontract --default-character-set=utf8mb4 --set-gtid-purged=OFF bl_legacy 2>/dev/null | mysql -uroot -pcontract --default-character-set=utf8mb4 bl_drift 2>/dev/null'
q "ALTER TABLE bl_drift.users MODIFY create_time datetime NULL"
"$M" -dsn "$(dsn bl_drift)" adopt > "$out/adopt-drift.txt" 2>&1 && fail "drifted database was adopted"
grep -q 'users.create_time' "$out/adopt-drift.txt" || fail "drift not reported"
[ "$(q "select count(*) from information_schema.tables where table_schema='bl_drift' and table_name='schema_migrations'")" = "0" ] || fail "drifted database received a version table"
pass "drifted database (users.create_time datetime(3)->datetime) refused and left unversioned"

# 5. Edited migrations are rejected by the checksum manifest.
tmp="$repo/.refactor/schema-work/tamper"; command rm -rf "$tmp"; mkdir -p "$tmp"
cp -R deploy/sql/. "$tmp/"
printf '\n-- edited\n' >> "$tmp/migrations/000001_baseline.up.sql"
(cd "$tmp" && go build -o tamper.bin ./cmd/dbmigrate)
"$tmp/tamper.bin" -dsn "$(dsn bl_fresh)" version > "$out/tamper.txt" 2>&1 && fail "edited migration was accepted"
grep -q 'does not match SHA256SUMS' "$out/tamper.txt" || fail "checksum error not reported"
pass "edited migration rejected by SHA256SUMS"

q "DROP DATABASE IF EXISTS bl_legacy; DROP DATABASE IF EXISTS bl_fresh; DROP DATABASE IF EXISTS bl_existing; DROP DATABASE IF EXISTS bl_drift"
echo "ALL PASS" | tee -a "$out/summary.txt"
