# imgcloud Docker 部署说明

部署**仅使用环境变量**，不需要 `conf.toml` 文件。Postgres、Redis 使用现有服务，通过环境变量连接即可。

## 环境变量（gowk + imgcloud）

| 变量 | 说明 | 示例 |
|------|------|------|
| `DATABASE_DSN` | 必填，现有 PostgreSQL 连接串 | `postgres://user:pass@host:5432/imgcloud?pool_max_conns=20` |
| `REDIS_ADDR` | 必填，现有 Redis 地址 | `redis:6379` 或 `host:6379` |
| `REDIS_PASSWORD` | 可选 | |
| `REDIS_DB` | 可选，默认 0 | |
| `HTTP_SERVER_ADDR` | 监听地址，默认 :80 | `:80` |
| `SERVER_DOMAIN` | 前端用，域名 | `https://p1.example.com` |
| `AUTH_MODE` | 不设=原生；`local`=本地 auth；`remote`=远程 auth | |
| `AUTH_GRPC_ADDR` | `AUTH_MODE=remote` 时必填，auth gRPC 地址 | `auth:50051` |

## 构建

在**包含 imgcloud、auth、gowk 的父目录**下执行：

```bash
docker build -f imgcloud/Dockerfile -t imgcloud .
```

## 运行

直接使用现有 Postgres、Redis，传入连接信息即可：

```bash
docker run -d -p 80:80 \
  -e DATABASE_DSN="postgres://user:pass@现有postgres主机:5432/imgcloud?pool_max_conns=20" \
  -e REDIS_ADDR="现有redis主机:6379" \
  -e REDIS_PASSWORD="" \
  -e SERVER_DOMAIN=https://p1.example.com \
  --name imgcloud \
  imgcloud
```

远程 auth 时增加：

```bash
  -e AUTH_MODE=remote \
  -e AUTH_GRPC_ADDR=auth服务:50051
```
