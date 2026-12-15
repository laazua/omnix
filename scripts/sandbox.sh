#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
SANDBOX="$ROOT/.sandbox-cloud"
PORT="${OMNIX_SANDBOX_PORT:-8792}"
ADDR="${OMNIX_SANDBOX_ADDR:-0.0.0.0:$PORT}"
BASE="http://127.0.0.1:$PORT"
ADMIN_USER="${OMNIX_SANDBOX_ADMIN_USER:-admin}"
ADMIN_PASSWORD="${OMNIX_SANDBOX_ADMIN_PASSWORD:-admin123}"

mkdir -p "$SANDBOX"
cp -r "$ROOT/web/dist" "$SANDBOX/web"
cat > "$SANDBOX/actions.json" <<'JSON'
{
  "actions": [
    {
      "id": "open-console",
      "name": "打开控制台",
      "resource_type": "云主机",
      "provider": "",
      "connector": "deeplink",
      "url_template": "https://console.example.com/{provider}/{external_id}"
    }
  ]
}
JSON

(cd "$ROOT" && go build -o "$SANDBOX/omnix" ./cmd/omnix)

export OMNIX_DB="$SANDBOX/omnix.db"
export OMNIX_ADDR="$ADDR"
export OMNIX_SECRET="${OMNIX_SANDBOX_SECRET:-sandbox-secret}"
export OMNIX_ACTIONS="$SANDBOX/actions.json"
export OMNIX_CLOUD_MODE="sandbox"
export OMNIX_ENCRYPTION_KEY="${OMNIX_SANDBOX_ENCRYPTION_KEY:-sandbox-encryption-key}"

if [ ! -f "$OMNIX_DB" ]; then
  (cd "$SANDBOX" && OMNIX_ADMIN_PASSWORD="$ADMIN_PASSWORD" ./omnix init-admin "$ADMIN_USER" >/dev/null)
fi

cd "$SANDBOX"
./omnix >"$SANDBOX/omnix.log" 2>&1 &
PID=$!
trap 'kill $PID 2>/dev/null || true' EXIT
trap 'kill $PID 2>/dev/null || true; exit 0' INT TERM

for i in $(seq 1 80); do
  curl -fsS "$BASE/login" >/dev/null 2>&1 && break
  sleep 0.2
done

COOKIE="$SANDBOX/cookies.txt"
curl -sS -c "$COOKIE" -b "$COOKIE" -H 'Content-Type: application/json' \
  -d "{\"username\":\"$ADMIN_USER\",\"password\":\"$ADMIN_PASSWORD\"}" "$BASE/api/login" >/dev/null || true
CSRF=$(curl -sS -c "$COOKIE" -b "$COOKIE" "$BASE/api/me" | python3 -c 'import sys,json; print(json.load(sys.stdin).get("csrf",""))' 2>/dev/null || echo "")

seed_account() {
  local name="$1" provider="$2" region="$3"
  curl -sS -c "$COOKIE" -b "$COOKIE" -H 'Content-Type: application/json' -H "X-CSRF-Token: $CSRF" \
    -d "{\"name\":\"$name\",\"provider\":\"$provider\",\"access_key_id\":\"sandbox-ak\",\"secret\":\"sandbox-sk\",\"regions\":[\"$region\"],\"enabled\":true}" \
    "$BASE/api/cloud-accounts" >/dev/null || true
}

ACCOUNTS=$(curl -sS -c "$COOKIE" -b "$COOKIE" "$BASE/api/cloud-accounts" 2>/dev/null || true)
if ! echo "$ACCOUNTS" | grep -q '"name":"阿里云沙盒"'; then seed_account "阿里云沙盒" aliyun cn-hangzhou; fi
if ! echo "$ACCOUNTS" | grep -q '"name":"腾讯云沙盒"'; then seed_account "腾讯云沙盒" tencent ap-guangzhou; fi
if ! echo "$ACCOUNTS" | grep -q '"name":"AWS沙盒"'; then seed_account "AWS沙盒" aws us-east-1; fi

curl -sS -c "$COOKIE" -b "$COOKIE" -H 'Content-Type: application/json' -H "X-CSRF-Token: $CSRF" \
  -d '{}' "$BASE/api/sync/aliyun-ecs" >/dev/null || true

echo "Omnix sandbox 已启动: $BASE"
echo "账号: $ADMIN_USER / $ADMIN_PASSWORD"
echo "模式: OMNIX_CLOUD_MODE=sandbox (阿里云/腾讯云/AWS mock 同步)"
echo "日志: $SANDBOX/omnix.log"
echo "按 Ctrl+C 停止"
wait $PID || exit 0
