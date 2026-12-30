#!/usr/bin/env bash
# Disposable fixtures for the legacy-equivalence harness.
#   scripts/contract_env.sh up     start MySQL (13306) and one Redis pair per parallel harness instance
#                                  (ref 16379+10n, cand 16380+10n, n = 0..CONTRACT_INSTANCES-1, default 4)
#   scripts/contract_env.sh down   remove the containers (all data is on tmpfs and is discarded)
# Images are pinned by digest (see doc/refactor/decisions.md D-002). Nothing here touches a real environment.
set -euo pipefail

DOCKER="${DOCKER:-$(command -v docker || echo /Applications/Docker.app/Contents/Resources/bin/docker)}"
MYSQL_IMAGE="mysql:lts@sha256:1f2ca53a9e94ff9f1f313099fa7dc7fb2f72e180ca5b2ef83574031e451bbbf1"  # MySQL 9.7.4 LTS (D-008)
REDIS_IMAGE="redis:latest@sha256:ace7d4c03a63942082252ac7fbcd507d3e76347a79ea1dbc754894beedc5fc21"  # Redis 8.12.0 (D-008)

INSTANCES="${CONTRACT_INSTANCES:-4}"

containers() { "$DOCKER" ps -aq --filter name='^wejh-contract-'; }

up() {
  containers | xargs "$DOCKER" rm -f >/dev/null 2>&1 || true
  "$DOCKER" run -d --name wejh-contract-mysql -p 127.0.0.1:13306:3306 \
    -e MYSQL_ROOT_PASSWORD=contract --tmpfs /var/lib/mysql:rw "$MYSQL_IMAGE" \
    --character-set-server=utf8mb4 --collation-server=utf8mb4_0900_ai_ci >/dev/null
  for n in $(seq 0 $((INSTANCES - 1))); do
    suffix=""; [ "$n" -gt 0 ] && suffix="-$n"
    "$DOCKER" run -d --name "wejh-contract-redis-ref$suffix" -p "127.0.0.1:$((16379 + 10 * n)):6379" "$REDIS_IMAGE" redis-server --save "" --appendonly no >/dev/null
    "$DOCKER" run -d --name "wejh-contract-redis-cand$suffix" -p "127.0.0.1:$((16380 + 10 * n)):6379" "$REDIS_IMAGE" redis-server --save "" --appendonly no >/dev/null
  done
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
  containers | xargs "$DOCKER" rm -f >/dev/null 2>&1 || true
  echo "contract fixtures removed"
}

case "${1:-}" in
  up) up ;;
  down) down ;;
  *) echo "usage: $0 up|down" >&2; exit 2 ;;
esac
