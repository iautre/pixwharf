# 三个阶段：node 构建前端 → golang 编译二进制 → scratch 运行时。
#
#   docker build -t pixwharf .
#
# 前端和 Go 都在镜像内构建，宿主机不需要装 node/pnpm。
# 前端产物由 go:embed 打进二进制（internal/web/embed.go 的 //go:embed dist），
# 所以编译 Go 之前必须先把 front/dist 落到 internal/web/dist。

# 基础镜像固定到具体 alpine 版本（3.24 是当前稳定分支），
# 避免 1.27-alpine / 26-alpine 这类浮标签跟着上游漂版本。
ARG NODE_IMAGE=node:26-alpine3.24
ARG GO_IMAGE=golang:1.27.3-alpine3.24

# ── 前端 ──────────────────────────────────────────────────────────────────────
# 用构建机自己的架构跑 node，不走 qemu：--platform linux/amd64 下若按目标架构跑，
# pnpm install 会被模拟成十几分钟。产物是纯静态文件，跟架构无关。
FROM --platform=$BUILDPLATFORM ${NODE_IMAGE} AS front-builder

ARG NPM_REGISTRY=https://registry.npmmirror.com
ARG PNPM_VERSION=12.16.1

WORKDIR /app/front

# 先装依赖再拷源码，只改前端代码时这一层能命中缓存。
COPY front/package.json front/pnpm-lock.yaml front/pnpm-workspace.yaml ./
# npm 11 起全局安装默认不执行依赖的 install 脚本，pnpm 的包需要显式放行
RUN npm i -g --allow-scripts=pnpm pnpm@${PNPM_VERSION} --registry=${NPM_REGISTRY} \
    && pnpm install --frozen-lockfile --registry=${NPM_REGISTRY}

COPY front/ ./
RUN pnpm build

# ── 编译阶段 ──────────────────────────────────────────────────────────────────
FROM ${GO_IMAGE} AS builder

# golang:alpine 自带 ca-certificates，缺的只有时区数据。
# 放 COPY 之前，改代码不会让这一层失效。
RUN sed -i 's/dl-cdn.alpinelinux.org/mirrors.aliyun.com/g' /etc/apk/repositories \
    && apk add --no-cache tzdata

WORKDIR /app/pixwharf
COPY . .

ENV CGO_ENABLED=0 \
    GOOS=linux \
    GOARCH=amd64 \
    GOPROXY=https://goproxy.cn,direct

# 前端产物就位，go:embed 才找得到
COPY --from=front-builder /app/front/dist /app/pixwharf/internal/web/dist

# 删掉 go.work 走纯 module 模式：gowk 与 auth 按 go.mod / go.sum 从远程拉
RUN rm -f go.work go.work.sum \
    && go build -ldflags "-s -w" -o server .

# ── 运行时 ────────────────────────────────────────────────────────────────────
# scratch 空镜像：只有二进制、根证书、时区文件三样，没有 shell、没有 busybox。
FROM scratch

COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=builder /usr/share/zoneinfo/Asia/Shanghai /etc/localtime
COPY --from=builder /app/pixwharf/server /server

ENV GO_ENV=prod \
    GIN_MODE=release

EXPOSE 80

ENTRYPOINT ["/server"]
