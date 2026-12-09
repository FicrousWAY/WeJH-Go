#!/usr/bin/env bash
# Disposable fixtures for the legacy-equivalence harness.
#   scripts/contract_env.sh up     start MySQL (13306) and two Redis instances (16379 ref, 16380 cand)
#   scripts/contract_env.sh down   remove the containers (all data is on tmpfs and is discarded)
# Images are pinned by digest (see doc/refactor/decisions.md D-002). Nothing here touches a real environment.
set -euo pipefail

DOCKER="${DOCKER:-$(command -v docker || echo /Applications/Docker.app/Contents/Resources/bin/docker)}"
MYSQL_IMAGE="mysql:lts@sha256:1f2ca53a9e94ff9f1f313099fa7dc7fb2f72e180ca5b2ef83574031e451bbbf1"  # MySQL 9.7.4 LTS (D-008)
REDIS_IMAGE="redis:latest@sha256:ace7d4c03a63942082252ac7fbcd507d3e76347a79ea1dbc754894beedc5fc21"  # Redis 8.12.0 (D-008)

up() {
  "$DOCKER" rm -f wejh-contract-mysql wejh-contract-redis-ref wejh-contract-redis-cand >/dev/null 2>&1 || true
  "$DOCKER" run -d --name wejh-contract-mysql -p 127.0.0.1:13306:3306 \
    -e MYSQL_ROOT_PASSWORD=contract --tmpfs /var/lib/mysql:rw "$MYSQL_IMAGE" \
    --character-set-server=utf8mb4 --collation-server=utf8mb4_0900_ai_ci >/dev/null
  "$DOCKER" run -d --name wejh-contract-redis-ref -p 127.0.0.1:16379:6379 "$REDIS_IMAGE" redis-server --save "" --appendonly no >/dev/null
  "$DOCKER" run -d --name wejh-contract-redis-cand -p 127.0.0.1:16380:6379 "$REDIS_IMAGE" redis-server --save "" --appendonly no >/dev/null
  for _ in $(seq 1 90); do
    if "$DOCKER" exec wejh-contract-mysql mysqladmin -uroot -pcontract --silent ping >/dev/null 2>&1 &&
       "$DOCKER" exec wejh-contract-mysql mysql -uroot -pcontract -e 'SELECT 1' >/dev/null 2>&1; then
      echo "contract fixtures ready"
      return 0
    fi
    sleep 1
  done
  echo "MySQL did not become ready" >&2
  return 1
}

down() {
  "$DOCKER" rm -f wejh-contract-mysql wejh-contract-redis-ref wejh-contract-redis-cand >/dev/null 2>&1 || true
  echo "contract fixtures removed"
}

case "${1:-}" in
  up) up ;;
  down) down ;;
  *) echo "usage: $0 up|down" >&2; exit 2 ;;
esac
