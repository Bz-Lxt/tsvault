#!/usr/bin/env bash
set -uo pipefail

ROOT="$(cd "$(dirname "$0")" && pwd)"
COMPOSE_FILE="${COMPOSE_FILE:-$ROOT/docker-compose.yml}"
# 并发脚本互不抢同一 compose 项目；不要写死 --platform，跟宿主 arch 走。
PROJECT="gogo-verify-2-$$"

cleanup() {
  docker compose -p "$PROJECT" -f "$COMPOSE_FILE" down -v >/dev/null 2>&1 || true
}
trap cleanup EXIT

# 段1 用仓库自带 compose 起服务。构建/启动失败必须 exit 2，不得视为缺陷已复现。
# 镜像必须是官方多架构（golang / alpine 等），不得锁定单一 CPU 架构。
if ! docker compose -p "$PROJECT" -f "$COMPOSE_FILE" up -d --wait; then
  echo "[EXPECT] docker compose up succeeded"
  echo "[ACTUAL] compose up failed"
  exit 2
fi

# 段2 走容器对外入口复现：先写一批采样点、做一次 rollup 生成聚合块，再用一个早于首个块
# 的起点去查询该序列。缺陷路径下查询触发空指针解引用，进程 panic，连接被服务端关闭。
# 禁止在本机直接编译或测试 Go 代码，禁止读取隐藏判据。

# 写入 20 个采样点（ts 5000..5019）。
seed_code=$(curl -sS -o /dev/null -w '%{http_code}' -m 30 \
  -X POST http://127.0.0.1:18103/v1/write \
  -H 'Content-Type: application/json' \
  -d '{"series":"mem","points":[{"ts":5000,"value":1},{"ts":5001,"value":2},{"ts":5002,"value":3},{"ts":5003,"value":4},{"ts":5004,"value":5},{"ts":5005,"value":6},{"ts":5006,"value":7},{"ts":5007,"value":8},{"ts":5008,"value":9},{"ts":5009,"value":10},{"ts":5010,"value":11},{"ts":5011,"value":12},{"ts":5012,"value":13},{"ts":5013,"value":14},{"ts":5014,"value":15},{"ts":5015,"value":16},{"ts":5016,"value":17},{"ts":5017,"value":18},{"ts":5018,"value":19},{"ts":5019,"value":20}]}') || seed_code="000"
if [ "$seed_code" != "201" ]; then
  echo "[EXPECT] POST /v1/write returns 201"
  echo "[ACTUAL] POST /v1/write returned $seed_code"
  exit 2
fi

# 压成 window=10 的聚合块（块起点 5000、5010）。
rollup_code=$(curl -sS -o /dev/null -w '%{http_code}' -m 30 \
  -X POST 'http://127.0.0.1:18103/v1/rollup?series=mem&window=10') || rollup_code="000"
if [ "$rollup_code" != "200" ]; then
  echo "[EXPECT] POST /v1/rollup returns 200"
  echo "[ACTUAL] POST /v1/rollup returned $rollup_code"
  exit 2
fi

# 用早于首个块（5000）的起点 4900 查询：缺陷路径下该请求触发空指针解引用，
# 服务端 panic 后关闭连接，客户端读不到 HTTP 响应（empty reply / 000）。
# 修复或干净分支下该请求正常返回 200。
query_code=$(curl -sS -o /dev/null -w '%{http_code}' -m 15 \
  'http://127.0.0.1:18103/v1/series/mem/query?start=4900&end=5020&step=10&reducer=sum' \
  2>/dev/null) || query_code="000"

# 段3 对外部可观测量断言。
echo "[EXPECT] GET /v1/series/mem/query (start before first block) returns 200"
echo "[ACTUAL] GET /v1/series/mem/query returned $query_code"

# 查询连接被 panic 关闭（000 / empty reply）或返回 5xx -> 缺陷复现 -> exit 1
# 查询正常返回 200 -> 未复现（已修复或 main 干净） -> exit 0
if [ "$query_code" = "200" ]; then
  exit 0
fi
exit 1
