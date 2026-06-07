IMAGE             := imgcloud
SERVER            ?= deploy@upload.example.com
PORT              ?= 80
HTTP_SERVER_ADDR  ?= :$(PORT)
REDIS_ADDR        ?= redis:6379
SERVER_DOMAIN     ?= https://p1.example.com
AUTH_MODE         ?= remote
AUTH_GRPC_ADDR    ?= auth:50051

.PHONY: build deploy restart logs stop check-env

## 本地构建镜像（从父目录执行，满足 auth/gowk replace 依赖）
build:
	cd .. && docker build --platform linux/amd64 -f imgcloud/Dockerfile -t $(IMAGE) .

## 构建 → 传输 → 服务器重启容器（一键部署）
deploy: build
	@echo ">>> 传输镜像到服务器..."
	docker save $(IMAGE) | ssh $(SERVER) "docker load"
	@echo ">>> 重启容器..."
	$(MAKE) restart

## 不重新构建，只重启服务器容器（镜像已存在时用）
restart: check-env
	ssh $(SERVER) '\
		docker rm -f $(IMAGE) 2>/dev/null || true && \
		docker run -d \
			--name $(IMAGE) \
			--network docker_net \
			--network-alias $(IMAGE) \
			--restart always \
			-e HTTP_SERVER_ADDR="$(HTTP_SERVER_ADDR)" \
			-e DATABASE_DSN="$(DATABASE_DSN)" \
			-e REDIS_ADDR="$(REDIS_ADDR)" \
			-e SERVER_DOMAIN="$(SERVER_DOMAIN)" \
			-e AUTH_MODE="$(AUTH_MODE)" \
			-e AUTH_GRPC_ADDR="$(AUTH_GRPC_ADDR)" \
			$(IMAGE):latest \
	'
	@echo ">>> 容器已启动，查看日志:"
	$(MAKE) logs

check-env:
ifndef DATABASE_DSN
	$(error DATABASE_DSN is required. Usage: make restart DATABASE_DSN='postgres://user:pass@host:5432/imgcloud?pool_max_conns=20')
endif

## 查看服务器容器日志
logs:
	ssh $(SERVER) "docker logs --tail=50 $(IMAGE)"

## 停止并删除容器
stop:
	ssh $(SERVER) "docker rm -f $(IMAGE) || true"
