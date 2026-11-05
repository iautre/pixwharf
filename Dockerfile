# 前端在本地构建（cd front && pnpm build），构建上下文就是 pixwharf 目录本身
# 运行时配置仅通过环境变量，不需要 conf.toml（见 .dockerignore）
#
# 构建（在 pixwharf 目录下执行）：
#   docker build -f Dockerfile -t pixwharf .
#
# 国内拉不到 docker.io 时可换镜像源（Makefile 里默认就用 daocloud）：
#   docker build --build-arg GO_IMAGE=docker.m.daocloud.io/library/golang:1.27.3-alpine ...
#
# 注意：不要拿父目录当构建上下文——那里几十 GB 的其他项目会被整个打包上传。

# ── Stage 1: 构建 Go 二进制 ────────────────────────────────────────────────────
ARG GO_IMAGE=golang:1.27.3-alpine
FROM ${GO_IMAGE} AS go-builder

COPY . /app/pixwharf

WORKDIR /app/pixwharf

ENV CGO_ENABLED=0
ENV GOOS=linux
ENV GOARCH=amd64
ENV GOPROXY=https://goproxy.cn,direct

RUN sed -i 's/dl-cdn.alpinelinux.org/mirrors.aliyun.com/g' /etc/apk/repositories \
    && apk update && apk upgrade \
    && apk --no-cache add tzdata upx git

# 将本地预构建的前端产物写入 embed 路径（须先在 front 下执行 pnpm build）
COPY front/dist /app/pixwharf/web/dist

# 删除 go.work，纯 module 模式构建：gowk 与 auth 均按 go.mod / go.sum 从远程拉取。
RUN rm -f go.work go.work.sum \
    && go build -ldflags "-s -w" -o server_temp . \
    && upx -9 server_temp -o server \
    && rm -f server_temp

# ── Stage 2: 最终镜像 ──────────────────────────────────────────────────────────
FROM scratch AS production

ENV GO_ENV=prod
ENV GIN_MODE=release

COPY --from=go-builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=go-builder /usr/share/zoneinfo/Asia/Shanghai /etc/localtime
COPY --from=go-builder /app/pixwharf/server /

EXPOSE 80
ENTRYPOINT ["/server"]
