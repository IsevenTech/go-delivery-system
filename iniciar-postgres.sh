#!/bin/bash
set -euo pipefail

cd "$(dirname "$0")"

if ! command -v docker >/dev/null 2>&1; then
  echo "ERRO: Docker não foi encontrado no PATH. Abra o Docker Desktop e tente novamente."
  exit 1
fi
if ! command -v go >/dev/null 2>&1; then
  echo "ERRO: Go não foi encontrado. Instale Go 1.23 ou superior."
  exit 1
fi

echo "[1/3] A iniciar PostgreSQL no Docker..."
docker compose up -d

export DATABASE_URL="postgres://delivery:delivery123@localhost:5432/delivery?sslmode=disable"

echo "[2/3] A preparar dependências Go..."
go mod tidy

echo "[3/3] A iniciar API com PostgreSQL..."
echo "Quando aparecer 'ARMAZENAMENTO ACTIVO: PostgreSQL', a ligação está confirmada."
go run ./cmd/api
