# 部署说明

配置**只用环境变量**，没有配置文件。PostgreSQL、Redis 都需要事先准备好；认证模块跟主程序在同一个进程里，不再需要额外的 auth 服务。

## 运行形态

前端用 history 模式挂在根路径，vite `base` 为 `/`：

| 路径 | 内容 |
| --- | --- |
| `/` | 首页上传页 |
| `/console/files` | 图库（需登录） |
| `/console/settings/*` | 设置（需登录） |
| `/{key}/{tp}` | 图片外链，302 到对象存储或本地文件 |

后端 `Routers()` 对 `/`、`/console`、`/console/*` 统一返回 `index.html`，`/assets/*` 走 `StaticFS`。gin 的静态段优先于参数段，所以这些路径会盖过 `/:name/:tp` 外链路由，两者不冲突。旧的 hash 链接 `/console/#/files` 会被前端规范化成 `/console/files`。

`SERVER_DOMAIN` 决定新生成的图片外链用哪个域名，改完要重启容器。反向代理需要把 `Host` 透传或改写，否则生成的链接可能指向内网地址。

## 一键发布

推送 `main` 到 CNB：

```bash
git push origin main
```

CNB 收到 push 后按 `.cnb.yml` 构建 `linux/amd64` 镜像，并推送到 `docker.cnb.cool/autre/pixwharf:latest`（同时打一个 `sha-<短提交>` 标签）。

等 CNB 构建完成后，在本地执行：

```bash
make deploy
```

链路：服务器 `docker pull docker.cnb.cool/autre/pixwharf:latest` → 删旧容器 → 起新容器。本地不再需要 Docker；服务器需已登录 `docker.cnb.cool`。

单独执行的几个目标：

```bash
make -s restart          # 镜像已在服务器上时，只重建容器
make logs                # 看服务器日志
make stop                # 停掉容器
make build               # 本地构建镜像（离线/调试用，正常发布不需要）
```

`make deploy` / `make restart` 从项目根目录的 `.env`（已 gitignore）读变量，也可以命令行覆盖：

| 变量 | 说明 |
| --- | --- |
| `DEPLOY_HOST` | ssh 目标，如 `user@your-server`，必填 |
| `DATABASE_DSN` | PostgreSQL 连接串，必填 |
| `REDIS_ADDR` | Redis 地址 |
| `HTTP_SERVER_ADDR` | 容器内监听地址，默认 `:80` |
| `SERVER_DOMAIN` | 外链域名 |
| `BASE_URL` | 对外访问地址。auth 用它决定会话 cookie 是否带 Secure、OIDC issuer 和浏览器同源白名单。**走 https 时必须填**，否则后台保存类操作会被同源校验拦成 403 |
| `AUTH_ENCRYPTION_KEY` | 敏感列加密密钥，base64 或 hex 编码的 32 字节（`openssl rand -base64 32`）。**`BASE_URL` 为 https 时必填**，否则第三方登录密钥、OAuth2 secret 无法写入。启用后不可更换，否则已加密数据解不开 |
| `NETWORK` | Docker 网络，默认 `docker_net` |
| `EXTRA_ALIAS` | 额外容器别名，默认空 |

## 用 compose 部署

和 `make deploy` 二选一。compose 的好处是变量从 `.env` 读，不用拼进 `docker run` 参数——拼进去的话密码会出现在服务器的 `ps` 和 `docker inspect` 输出里。

镜像同样来自 CNB，服务器上只要 Docker：

```bash
scp compose.yaml <host>:<deploy-dir>/compose.yaml
scp .env <host>:<deploy-dir>/.env && ssh <host> chmod 600 <deploy-dir>/.env
ssh <host> "cd <deploy-dir> && docker compose pull"
```

服务器上：

```bash
cd <deploy-dir> && docker compose up -d
```

反向代理接入时不要把端口暴露到宿主，改 `compose.yaml` 末尾那段：

```yaml
    # ports:
    #   - "${HOST_PORT:-8080}:80"
    networks:
      - proxy

networks:
  proxy:
    external: true
    name: docker_net
```

容器名固定 `pixwharf`，反代里 `proxy_pass http://pixwharf:80` 不用动。

`.env` 的值会被 compose 插值，密码含 `$` 时用单引号包住。改完用 `docker compose config` 核对最终注入的值。

## 服务器侧

- 容器名 `pixwharf`，默认不映射宿主端口，由反向代理接入 `docker_net`：
  ```nginx
  location / {
      proxy_pass http://pixwharf:80;
      proxy_set_header Host $host;
      proxy_set_header X-Real-IP $remote_addr;
      proxy_set_header X-Forwarded-Proto $scheme;
      client_max_body_size 50m;
  }
  ```
- `make restart` 会先 `docker rm -f` 再 `docker run`，避免旧容器占着网络别名。
- 文件本身存在对象存储或本地目录，容器是无状态的，替换容器不丢文件。用本地驱动时记得挂数据卷。
- 数据库迁移由 `gowk.AddMigrations` 在启动时自动执行，脚本全是 `CREATE TABLE IF NOT EXISTS` / `CREATE INDEX IF NOT EXISTS`，重复启动安全。

## 数据库

需要一个 PostgreSQL 库和一份可连的 Redis。首次启动会自动建表，不需要手工执行 SQL。

要手工重建 schema：

```bash
psql "$DATABASE_DSN" -f sql/schema.sql
```

## 列表接口与缩略图

`GET /api/file` 分页，返回 `{ list, total }`：

| 参数 | 说明 | 默认 |
| --- | --- | --- |
| `page` | 页码 | 1 |
| `size` | 每页条数，最大 100 | 40 |
| `q` | 文件名模糊搜索（`ILIKE`） | 空 |
| `tag` | 标签精确筛选（`tags @>`，jsonb） | 空 |

列表只跑两条 SQL（count + 分页），不逐行查 `file_process`。

缩略图：列表每项多一个 `thumbUrl`，形如 `{SERVER_DOMAIN}/{key}/1?w=400`。`GET /{key}/{tp}?w=200|400|800` 会在 302 到对象存储时附加缩放参数（OSS 用 `x-oss-process=image/resize,w_400/quality,q_85`，COS 用 `imageMogr2/thumbnail/400x`）。**不带 `w` 的外链仍是原图**，已发出去的链接语义不变；`w` 只放行固定三档，避免被拿去刷任意尺寸。local 驱动没有图片处理能力，自动降级成原图。

## 迁移任务

驱动之间的文件迁移跑在后台协程里，HTTP 请求只负责建任务并立即返回：

1. `POST /api/migration` 建任务，返回任务 id
2. `GET /api/migration/:id` 轮询进度（`total` / `done` / `skipped` / `failed` / `percent`）
3. `POST /api/migration/:id/cancel` 取消

进度写库做了节流（每 20 个文件或 2 秒落一次），进程重启后残留的 `running` 任务会在下次启动时标记成 `interrupted`。

`switch` 模式在提交前会均匀抽 20 个文件校验目标存储里是否有对应对象，全部缺失会拒绝执行，除非显式勾选强制切换。**它不复制任何数据**，目标存储里没有对象时图片外链会立刻失效。
