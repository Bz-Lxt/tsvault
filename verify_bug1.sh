#!/usr/bin/env bash
set -uo pipefail

ROOT="$(cd "$(dirname "$0")" && pwd)"
COMPOSE_FILE="${COMPOSE_FILE:-$ROOT/docker-compose.yml}"
# 并发脚本互不抢同一 compose 项目；不要写死 --platform，跟宿主 arch 走。
PROJECT="gogo-verify-1-$$"

cleanup() {
  docker compose -p "$PROJECT" -f "$COMPOSE_FILE" down -v >/dev/null 2>&1 || true
}
trap cleanup EXIT

# 段1 用仓库自带 compose 起服务。构建/启动失败必须 exit 2，不得视为缺陷已复现。
# 镜像必须是官方多架构（golang / alpine 等），禁止 --platform linux/amd64 或 linux/arm64。
if ! docker compose -p "$PROJECT" -f "$COMPOSE_FILE" up -d --wait; then
  echo "[EXPECT] docker compose up succeeded"
  echo "[ACTUAL] compose up failed"
  exit 2
fi

# 段2 走容器对外入口复现：写一个采样点，再请求该序列最近一次采样点。
# 禁止 go test、禁止宿主 go build / go run、禁止读隐藏判据。

seed_code=$(curl -sS -o /dev/null -w '%{http_code}' -m 15 \
  -X POST http://127.0.0.1:18103/v1/write \
  -H 'Content-Type: application/json' \
  -d '{"series":"cpu","points":[{"ts":1700000000,"value":1.5}]}') || seed_code="000"
if [ "$seed_code" != "201" ]; then
  echo "[EXPECT] POST /v1/write returns 201"
  echo "[ACTUAL] POST /v1/write returned $seed_code"
  exit 2
fi

# 最近一次采样点接口。缺陷路径下该请求永不返回，客户端只能靠超时断开。
latest_code=$(curl -sS -o /dev/null -w '%{http_code}' -m 5 \
  http://127.0.0.1:18103/v1/series/cpu/latest 2>/dev/null) || latest_code="TIMEOUT"

# 段3 对外部可观测量断言。
echo "[EXPECT] GET /v1/series/cpu/latest returns 200"
echo "[ACTUAL] GET /v1/series/cpu/latest returned $latest_code"

# 接口超时未响应 -> 缺陷复现 -> exit 1
# 接口返回任意 HTTP 响应（含无该路由分支的 404） -> 未复现 -> exit 0
if [ "$latest_code" = "TIMEOUT" ]; then
  exit 1
fi
exit 0
