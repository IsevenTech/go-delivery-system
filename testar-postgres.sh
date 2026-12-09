#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")"

BASE_URL="${BASE_URL:-http://localhost:8080}"
CUSTOMER="Teste PostgreSQL $(date +%Y%m%d%H%M%S)"

printf 'A criar pedido de teste...\n'
curl --fail --silent --show-error -X POST "$BASE_URL/orders" \
  -H 'Content-Type: application/json' \
  -d "{\"customer\":\"$CUSTOMER\",\"address\":\"Dublin 1\"}"
printf '\n\nA consultar pedidos gravados no PostgreSQL...\n'
docker exec go-delivery-postgres psql -U delivery -d delivery -c "SELECT id, customer, address, status FROM orders ORDER BY id DESC LIMIT 10;"
