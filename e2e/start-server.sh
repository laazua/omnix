#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
SANDBOX="$ROOT/e2e/.sandbox"
PORT="${OMNIX_E2E_PORT:-8791}"

# 每次运行都重建沙盒，使用独立数据库与端口，不触碰开发或生产数据。
rm -rf "$SANDBOX"
mkdir -p "$SANDBOX/web"
cp -r "$ROOT/web/dist" "$SANDBOX/web/dist"
cp "$ROOT/e2e/actions.json" "$SANDBOX/actions.json"

(cd "$ROOT" && go build -o "$SANDBOX/omnix" ./cmd/omnix)
(cd "$SANDBOX" && OMNIX_DB="$SANDBOX/omnix.db" OMNIX_ADMIN_PASSWORD="Str0ng!Pass1" ./omnix init-admin admin >/dev/null)

export OMNIX_DB="$SANDBOX/omnix.db"
export OMNIX_ADDR="127.0.0.1:$PORT"
export OMNIX_SECRET="e2e-secret"
export OMNIX_ENCRYPTION_KEY="MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY="
export OMNIX_CLOUD_MODE="sandbox"
export OMNIX_ACTIONS="$SANDBOX/actions.json"
cd "$SANDBOX"
exec ./omnix
