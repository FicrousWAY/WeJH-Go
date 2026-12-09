#!/usr/bin/env bash
# Step 5.1 checks for GORM Gen output (dao/model, dao/query), on a disposable database built only from
# deploy/sql migrations.
#   scripts/verify_generated.sh <report-dir>
# 1. the committed/working-tree dao/ equals a fresh generation (clean generation reproduces output)
# 2. two consecutive generations are byte-identical
# 3. generation does not change the schema (no DDL)
# 4. generated column metadata equals the database schema
# 5. output builds and vets, is gofmt-clean and every generated function has a Chinese trailing comment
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
DSN='root:contract@tcp(127.0.0.1:13306)/wejh_gen_dev'
hashes() { find dao -type f -name '*.go' | sort | xargs shasum -a 256; }
schema() { q "SELECT table_name, column_name, column_type, is_nullable, IFNULL(column_default,'<NULL>'), extra, column_comment FROM information_schema.columns WHERE table_schema='wejh_gen_dev' ORDER BY 1,2; SELECT table_name, index_name, column_name FROM information_schema.statistics WHERE table_schema='wejh_gen_dev' ORDER BY 1,2,3"; }

scripts/contract_env.sh up >/dev/null
(cd deploy/sql && go build -o "$repo/.refactor/bin/dbmigrate" ./cmd/dbmigrate)
q "DROP DATABASE IF EXISTS wejh_gen_dev; CREATE DATABASE wejh_gen_dev DEFAULT CHARACTER SET utf8mb4"
"$repo/.refactor/bin/dbmigrate" -dsn "$DSN" up > "$out/dbmigrate.txt" 2>&1 || fail "dbmigrate up"

[ -d dao ] && hashes > "$out/hashes-before.txt" || : > "$out/hashes-before.txt"
schema > "$out/schema-before.txt"
go run ./cmd/gen -dsn "$DSN" > "$out/gen-1.log" 2>&1 || fail "generation 1 (see gen-1.log)"
hashes > "$out/hashes-1.txt"
go run ./cmd/gen -dsn "$DSN" > "$out/gen-2.log" 2>&1 || fail "generation 2 (see gen-2.log)"
hashes > "$out/hashes-2.txt"
schema > "$out/schema-after.txt"

if [ -s "$out/hashes-before.txt" ]; then
  cmp -s "$out/hashes-before.txt" "$out/hashes-1.txt" || fail "dao/ differs from a fresh generation (regenerate with make gen; never edit generated files)"
  pass "dao/ equals a fresh generation ($(wc -l < "$out/hashes-1.txt" | tr -d ' ') files)"
fi
cmp -s "$out/hashes-1.txt" "$out/hashes-2.txt" || fail "two generations differ"
pass "two consecutive generations are byte-identical"
cmp -s "$out/schema-before.txt" "$out/schema-after.txt" || fail "generation changed the schema"
pass "generation did not change the schema"
go run ./tests/contract/tools/genmeta -dsn "$DSN" > "$out/genmeta.txt" 2>&1 || fail "generated metadata differs from the schema (see genmeta.txt)"
pass "generated metadata equals the schema: $(tail -1 "$out/genmeta.txt")"
go build ./... || fail "build"
go vet ./dao/... ./cmd/gen || fail "vet"
[ -z "$(gofmt -l dao cmd/gen)" ] || fail "gofmt"
go run ./tests/contract/tools/funccomment -summary dao cmd/gen > "$out/funccomment.txt" 2>&1 || fail "missing generated Chinese comments (see funccomment.txt)"
pass "build, vet, gofmt and Chinese comments: $(tail -1 "$out/funccomment.txt")"
q "DROP DATABASE IF EXISTS wejh_gen_dev"
echo "ALL PASS" | tee -a "$out/summary.txt"
