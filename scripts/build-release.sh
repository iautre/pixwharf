#!/usr/bin/env bash
# 本地交叉编译 → 生成 .release/ → 打成 scratch 镜像
# 相比在 Docker 里编译：不需要 qemu 模拟、不占 Docker 虚拟机磁盘、几十秒完成。
set -euo pipefail
cd "$(dirname "$0")/.."

echo ">>> 构建前端..."
(cd front && pnpm build)

# go:embed dist 读的是 web/dist，必须先把前端产物放进去再编译二进制
rm -rf web/dist
cp -R front/dist web/dist

echo ">>> 交叉编译 linux/amd64 二进制..."
rm -rf .release
mkdir -p .release
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags "-s -w" -o .release/server .

# scratch 镜像自带什么都没有，CA 证书（OSS/COS HTTPS 要用）和时区得手动带上
cp /etc/ssl/cert.pem .release/ca-certificates.crt
cp /usr/share/zoneinfo/Asia/Shanghai .release/localtime

echo ">>> 打包镜像..."
docker build --platform linux/amd64 -f Dockerfile.release -t pixwharf .release

# web/dist/index.html 是历史遗留的被跟踪文件，构建会覆盖它；产物已编进二进制，
# 把工作区还原，免得每次发布都多一条无意义的改动。
if git ls-files --error-unmatch web/dist/index.html >/dev/null 2>&1; then
  git show HEAD:web/dist/index.html > web/dist/index.html
fi

echo ">>> 镜像已就绪: pixwharf ($(du -h .release/server | cut -f1) 二进制)"
