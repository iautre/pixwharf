#!/usr/bin/env bash
# docker build → 打成 scratch 镜像（前端与 Go 都在镜像内构建）
set -euo pipefail
cd "$(dirname "$0")/.."

echo ">>> 打包镜像（内含前端构建）..."
# 默认走 daocloud：直连 registry-1.docker.io 在国内基本拉不动
NODE_IMAGE="${NODE_IMAGE:-docker.m.daocloud.io/library/node:26-alpine3.24}"
GO_IMAGE="${GO_IMAGE:-docker.m.daocloud.io/library/golang:1.27.3-alpine3.24}"

docker build --platform linux/amd64 \
  --build-arg NODE_IMAGE="$NODE_IMAGE" \
  --build-arg GO_IMAGE="$GO_IMAGE" \
  -f Dockerfile -t pixwharf .

echo ">>> 镜像已就绪: pixwharf ($(docker images pixwharf --format '{{.Size}}'))"
