IMAGE             := pixwharf
# 构建上下文永远锚定 Makefile 所在的这个目录（项目根）。
# 就算在父目录里用 `make -f pixwharf/Makefile` 调用，
# 也不会把整个父目录当上下文打包。
ROOT              := $(dir $(realpath $(firstword $(MAKEFILE_LIST))))
GO_IMAGE          ?= docker.m.daocloud.io/library/golang:1.27.4-alpine3.24
NODE_IMAGE        ?= docker.m.daocloud.io/library/node:26-alpine3.24
SERVER            ?= $(DEPLOY_HOST)
PORT              ?= 80
HTTP_SERVER_ADDR  ?= :$(PORT)
REDIS_ADDR        ?= redis:6379
SERVER_DOMAIN     ?= http://localhost:8080
NETWORK           ?= docker_net
# 额外容器别名，留空即可；只有反代/旧容器名需要兼容时才填
EXTRA_ALIAS       ?=
# 对外访问地址，auth 用它决定会话 cookie 是否带 Secure、OIDC issuer 与浏览器同源白名单
BASE_URL          ?=
# 敏感列加密主密钥（base64 或 hex 编码的 32 字节）。
# BASE_URL 为 https 时必填，缺失会导致第三方密钥、OAuth2 secret、OIDC 私钥无法落库。
AUTH_ENCRYPTION_KEY ?=

# 部署密钥从 gitignore 的 .env 读取（DATABASE_DSN 等）
-include .env

.PHONY: build deploy restart logs stop check-env check-server

## 构建镜像（前端在镜像内用 node 构建）
build:
	GO_IMAGE=$(GO_IMAGE) NODE_IMAGE=$(NODE_IMAGE) $(ROOT)scripts/build-release.sh

## 构建 → 传输 → 服务器重启容器（一键部署）
deploy: build check-server
	@echo ">>> 传输镜像到服务器..."
	docker save $(IMAGE) | ssh $(SERVER) "docker load"
	@echo ">>> 重启容器..."
	$(MAKE) restart

## 不重新构建，只重启服务器容器（镜像已存在时用）
restart: check-env check-server
	ssh $(SERVER) '\
		docker rm -f $(IMAGE) $(EXTRA_ALIAS) 2>/dev/null || true && \
		docker run -d \
			--name $(IMAGE) \
			--network $(NETWORK) \
			--network-alias $(IMAGE) \
			$(if $(EXTRA_ALIAS),--network-alias $(EXTRA_ALIAS)) \
			--restart always \
			-e HTTP_SERVER_ADDR="$(HTTP_SERVER_ADDR)" \
			-e DATABASE_DSN="$(DATABASE_DSN)" \
			-e REDIS_ADDR="$(REDIS_ADDR)" \
			-e SERVER_DOMAIN="$(SERVER_DOMAIN)" \
			-e BASE_URL="$(BASE_URL)" \
			$(if $(AUTH_ENCRYPTION_KEY),-e AUTH_ENCRYPTION_KEY="$(AUTH_ENCRYPTION_KEY)") \
			$(IMAGE):latest \
	'
	@echo ">>> 容器已启动，查看日志:"
	$(MAKE) logs

check-env:
ifndef DATABASE_DSN
	$(error DATABASE_DSN is required. Usage: make restart DATABASE_DSN='postgres://user:pass@host:5432/pixwharf?pool_max_conns=20')
endif

check-server:
ifeq ($(strip $(SERVER)),)
	$(error SERVER 未设置：在 .env 写 DEPLOY_HOST=user@host，或 make restart SERVER=user@host)
endif

## 查看服务器容器日志
logs:
	ssh $(SERVER) "docker logs --tail=50 $(IMAGE)"

## 停止并删除容器
stop:
	ssh $(SERVER) "docker rm -f $(IMAGE) || true"
