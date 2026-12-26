#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")"
export PATH="/usr/local/go/bin:$PATH"

PORT="${1:-8787}"

echo "🔨 Compilando CientificEditor (Go)..."
go build -o CientificEditor ./cmd/CientificEditor

echo "🌐 Iniciando CientificEditor en modo browser (puerto ${PORT})..."
exec ./CientificEditor --browser --port "${PORT}"
