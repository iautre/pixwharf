# 前端在本地构建（pnpm build），再 rsync front/dist 到服务器，Docker 直接使用产物
# 运行时配置仅通过环境变量，不需要 conf.toml（见 .dockerignore）
#
# 构建须在包含 imgagent 的父目录执行：
#   cd /path/to/parent && docker build -f imgagent/Dockerfile -t imgagent .

# ── Stage 1: 构建 Go 二进制 ────────────────────────────────────────────────────
FROM golang:1.26.4-alpine AS go-builder

COPY imgagent /app/imgagent

WORKDIR /app/imgagent

ENV CGO_ENABLED=0
ENV GOOS=linux
ENV GOARCH=amd64
ENV GOPROXY=https://goproxy.io,direct

RUN sed -i 's/dl-cdn.alpinelinux.org/mirrors.aliyun.com/g' /etc/apk/repositories \
    && apk update && apk upgrade \
    && apk --no-cache add tzdata upx git

# 将本地预构建的前端产物写入 embed 路径（须先在 imgagent 下执行前端构建）
COPY imgagent/front/dist /app/imgagent/web/dist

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
COPY --from=go-builder /app/imgagent/server /

EXPOSE 80
ENTRYPOINT ["/server"]
