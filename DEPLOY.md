# imgagent Docker 部署说明

部署**仅使用环境变量**，不需要 `conf.toml` 文件。Postgres、Redis 使用现有服务，通过环境变量连接即可。

## 环境变量（gowk + imgagent）

| 变量 | 说明 | 示例 |
|------|------|------|
| `DATABASE_DSN` | 必填，现有 PostgreSQL 连接串 | `postgres://user:pass@host:5432/imgagent?pool_max_conns=20` |
| `REDIS_ADDR` | 必填，现有 Redis 地址 | `redis:6379` 或 `host:6379` |
| `REDIS_PASSWORD` | 可选 | |
| `REDIS_DB` | 可选，默认 0 | |
| `HTTP_SERVER_ADDR` | 监听地址，默认 :80 | `:80` |
| `SERVER_DOMAIN` | 前端用，域名 | `https://p1.example.com` |
| `AUTH_GRPC_ADDR` | 必填，远程 auth gRPC 地址（embed client-only） | `auth:50051` |

## 构建

在**包含 imgagent 的父目录**下执行（gowk、auth 按 `go.mod` / `go.sum` 从远程拉取，无需本地 `../auth`、`../gowk`）：

```bash
# 须先在 imgagent/front 构建前端产物
cd imgagent/front && pnpm build && cd ../..

docker build -f imgagent/Dockerfile -t imgagent .
```

或使用 Makefile（从 imgagent 目录）：

```bash
make build
```

## 运行

直接使用现有 Postgres、Redis、auth gRPC，传入连接信息即可：

```bash
docker run -d -p 80:80 \
  -e DATABASE_DSN="postgres://user:pass@现有postgres主机:5432/imgagent?pool_max_conns=20" \
  -e REDIS_ADDR="现有redis主机:6379" \
  -e REDIS_PASSWORD="" \
  -e SERVER_DOMAIN=https://p1.example.com \
  -e AUTH_GRPC_ADDR=auth:50051 \
  --name imgagent \
  imgagent
```

生产一键部署（需本地 `.env` 或命令行提供 `DATABASE_DSN`）：

```bash
make deploy DATABASE_DSN='postgres://...'
```
