IMAGE             := pixwharf
# 构建上下文永远锚定 Makefile 所在的这个目录（pixwharf 自己）。
# 就算有人在父目录 /home/dev/app/coding 里用 `make -f pixwharf/Makefile` 调用，
# 也不会把那个 51GB 的父目录当上下文打包。
ROOT              := $(dir $(realpath $(firstword $(MAKEFILE_LIST))))
GO_IMAGE          ?= docker.m.daocloud.io/library/golang:1.27.3-alpine
SERVER            ?= deploy@pixwharf.example.com
PORT              ?= 80
HTTP_SERVER_ADDR  ?= :$(PORT)
REDIS_ADDR        ?= redis:6379
SERVER_DOMAIN     ?= https://pixwharf.example.com
AUTH_GRPC_ADDR    ?= auth:50051

# 部署密钥从 gitignore 的 .env 读取（DATABASE_DSN 等）
-include .env

.PHONY: build build-in-container deploy restart logs stop check-env

## 本地交叉编译 + 打包（默认，快且不占 Docker 虚拟机磁盘）
build:
	$(ROOT)scripts/build-release.sh

## 备用：在 Docker 容器内编译（context 同样是 pixwharf 自己，不是父目录）
build-in-container:
	docker build --platform linux/amd64 --build-arg GO_IMAGE=$(GO_IMAGE) -f $(ROOT)Dockerfile -t $(IMAGE) $(ROOT)

## 构建 → 传输 → 服务器重启容器（一键部署）
deploy: build
	@echo ">>> 传输镜像到服务器..."
	docker save $(IMAGE) | ssh $(SERVER) "docker load"
	@echo ">>> 重启容器..."
	$(MAKE) restart

## 不重新构建，只重启服务器容器（镜像已存在时用）
restart: check-env
	ssh $(SERVER) '\
		docker rm -f $(IMAGE) imgagent 2>/dev/null || true && \
		docker run -d \
			--name $(IMAGE) \
			--network docker_net \
			--network-alias $(IMAGE) \
			--network-alias imgagent \
			--restart always \
			-e HTTP_SERVER_ADDR="$(HTTP_SERVER_ADDR)" \
			-e DATABASE_DSN="$(DATABASE_DSN)" \
			-e REDIS_ADDR="$(REDIS_ADDR)" \
			-e SERVER_DOMAIN="$(SERVER_DOMAIN)" \
			-e AUTH_GRPC_ADDR="$(AUTH_GRPC_ADDR)" \
			$(IMAGE):latest \
	'
	@echo ">>> 容器已启动，查看日志:"
	$(MAKE) logs

check-env:
ifndef DATABASE_DSN
	$(error DATABASE_DSN is required. Usage: make restart DATABASE_DSN='postgres://user:pass@host:5432/pixwharf?pool_max_conns=20')
endif

## 查看服务器容器日志
logs:
	ssh $(SERVER) "docker logs --tail=50 $(IMAGE)"

## 停止并删除容器
stop:
	ssh $(SERVER) "docker rm -f $(IMAGE) || true"
