# 前端在本地构建（pnpm build），再 rsync front/dist 到服务器，Docker 直接使用产物
# 运行时配置仅通过环境变量，不需要 conf.toml（见 .dockerignore）
#
# 构建须在包含 imgcloud、auth、gowk 的父目录执行，以满足 go replace 依赖：
#   cd /path/to/parent && docker build -f imgcloud/Dockerfile -t imgcloud .

# ── Stage 1: 构建 Go 二进制 ────────────────────────────────────────────────────
FROM golang:1.26-alpine AS go-builder

WORKDIR /app
COPY imgcloud /app/imgcloud
COPY auth /app/auth
COPY gowk /app/gowk

WORKDIR /app/imgcloud

ENV GOWORK=off \
    GO111MODULE=on \
    GOPROXY=https://goproxy.io,direct \
    CGO_ENABLED=0 \
    GOOS=linux \
    GOTOOLCHAIN=local

RUN sed -i 's/dl-cdn.alpinelinux.org/mirrors.aliyun.com/g' /etc/apk/repositories \
    && apk update && apk upgrade \
    && apk --no-cache add tzdata upx git

# 将本地预构建的前端产物写入 embed 路径（须先在 imgcloud 下执行前端构建）
COPY imgcloud/front/dist /app/imgcloud/web/dist

RUN go build -ldflags "-s -w" -o server_temp . \
    && upx -9 server_temp -o server \
    && rm -f server_temp

# ── Stage 2: 最终镜像 ──────────────────────────────────────────────────────────
FROM scratch AS production

ENV GO_ENV=prod
ENV GIN_MODE=release

COPY --from=go-builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=go-builder /usr/share/zoneinfo/Asia/Shanghai /etc/localtime
COPY --from=go-builder /app/imgcloud/server /

EXPOSE 80
ENTRYPOINT ["/server"]
