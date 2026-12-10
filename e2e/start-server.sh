#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
SANDBOX="$ROOT/e2e/.sandbox"
PORT="${OMNIX_E2E_PORT:-8791}"

# 每次运行都重建沙盒，使用独立数据库与端口，不触碰开发或生产数据。
rm -rf "$SANDBOX"
mkdir -p "$SANDBOX"
cp -r "$ROOT/templates" "$ROOT/static" "$SANDBOX/"

(cd "$ROOT" && go build -o "$SANDBOX/omnix" .)
(cd "$SANDBOX" && OMNIX_DB="$SANDBOX/omnix.db" ./omnix init-admin admin adminpw123 >/dev/null)

export OMNIX_DB="$SANDBOX/omnix.db"
export OMNIX_ADDR="127.0.0.1:$PORT"
export OMNIX_SECRET="e2e-secret"
cd "$SANDBOX"
exec ./omnix
