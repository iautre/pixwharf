#!/usr/bin/env bash
# 测试 pixwharf 的 auth 两种模式（需先启动 Postgres、Redis，可选先启动 auth 服务）
# 用法: ./scripts/test-auth-modes.sh [pixwharf_http_port] [auth_grpc_port]

set -e
IMGCLOUD_PORT="${1:-18080}"
AUTH_GRPC="${2:-localhost:15051}"

echo "=== 1. 原生模式（无 AUTH_MODE）==="
unset AUTH_MODE
unset AUTH_GRPC_ADDR
# 仅验证能构建并打印路由说明
echo "  启动: 不设置 AUTH_MODE，使用自带 user 表与 /api/login"
echo "  构建: go build -o pixwharf . && ./pixwharf"
echo ""

echo "=== 2. 本地 auth 模式（AUTH_MODE=local）==="
export AUTH_MODE=local
echo "  启动: AUTH_MODE=local ./pixwharf"
echo "  要求: 与 auth 共用 DB/Redis，并执行 auth 的迁移；登录走 auth OTP，/api/auth 挂载 auth 路由"
echo "  登录: curl -X POST http://localhost:$IMGCLOUD_PORT/api/login -H 'Content-Type: application/json' -d '{\"account\":\"手机号\",\"code\":\"OTP六位\"}'"
echo ""

echo "=== 3. 远程 auth 模式（AUTH_MODE=remote）==="
export AUTH_MODE=remote
export AUTH_GRPC_ADDR="$AUTH_GRPC"
echo "  启动: AUTH_MODE=remote AUTH_GRPC_ADDR=$AUTH_GRPC_ADDR ./pixwharf"
echo "  要求: 先启动 auth 服务（提供 HTTP + gRPC）；用户到 auth 登录获取 token"
echo "  本服务 /api/login 返回 401，带 token 访问: curl -H 'Authorization: Bearer <token>' http://localhost:$IMGCLOUD_PORT/api/user"
echo ""

echo "=== 快速启动 auth 服务（供远程模式）==="
echo "  cd ../auth && go run ./cmd -http-port=:18087 -grpc-port=15051"
echo "  或: ./bin/server -http-port=:18087 -grpc-port=15051"
echo ""

echo "测试完成（本脚本仅打印说明；实际请求需在启动服务后手动 curl）。"
