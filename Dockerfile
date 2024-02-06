FROM golang:alpine as go-builder

WORKDIR /app
COPY . /app
RUN set -x \
    && sed -i 's/dl-cdn.alpinelinux.org/mirrors.aliyun.com/g' /etc/apk/repositories \
    && apk update && apk upgrade\
    && apk --no-cache add tzdata upx git \
    # && apk --no-cache add tzdata \
    && go env -w GO111MODULE=on \
    # && go env -w GOPROXY=https://goproxy.cn,direct \
    && go env -w CGO_ENABLED=0 \
    && go env -w GOOS=linux

RUN set -x \
    ## -ldflags "-s -w"进新压缩
    && go build -ldflags "-s -w" -o server_temp \
    ## 借助第三方工具再压缩压缩级别为-1-9
    && upx -9 server_temp -o server \
    # && cp server_temp server \
    && rm -f server_temp


FROM node:18-alpine as node-builder

COPY  front /app

WORKDIR /app/front

RUN set -x \
    && ls -la \
    && sed -i 's/dl-cdn.alpinelinux.org/mirrors.aliyun.com/g' /etc/apk/repositories \
    && apk update && apk upgrade \
    && apk --no-cache add tzdata \
    && npm install pnpm -g \
    && pnpm install \
    && pnpm build

# production stage
FROM scratch as production

ENV GO_ENV=prod
ENV GIN_MODE=release

COPY --from=go-builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=go-builder /app/server /
COPY --from=go-builder /usr/share/zoneinfo/Asia/Shanghai /etc/localtime
COPY --from=node-builder /app/front/dist /app/front/dist
COPY conf.toml /
EXPOSE 80
ENTRYPOINT ["/server"]
