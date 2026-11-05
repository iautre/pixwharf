# pixwharf 部署说明

部署**仅使用环境变量**，不需要 `conf.toml`。Postgres / Redis / auth gRPC 都用服务器上已有的服务。

线上入口：前端用 history 模式挂在根路径，vite base 为 `/`。

| 路径 | 内容 |
|------|------|
| `https://pixwharf.example.com/` | 首页上传页 |
| `https://pixwharf.example.com/console/files` | 图库（需登录） |
| `https://pixwharf.example.com/console/settings/*` | 设置（需登录） |
| `https://pixwharf.example.com/{key}/{tp}` | 图片外链，302 到对象存储 |

后端 `Routers()` 对 `/`、`/console`、`/console/*` 统一返回 `index.html`，`/assets/*` 走 `StaticFS`。gin 静态段优先于参数段，所以这些路径会盖过 `/:name/:tp` 图片外链路由，两者不冲突。改版前的 hash 链接 `/console/#/files` 会被前端规范化成 `/console/files`（去掉 `#/` 尾巴），老收藏不会失效。

**域名**：主域名是 `pixwharf.example.com`。`p1.example.com` 与 `upload.example.com` 的 nginx server 块已于 2026-11-05 **下线**：配置整段移到了服务器 `conf.d/example.com.conf.legacy-domains.disabled`（后缀不是 `.conf`，nginx 不会加载），证书移到 `/srv/docker/backup/legacy-certs-20261105/`，`nginx-certforge/docker-compose.yml` 的 `NGINX_CERTFORGE_DOMAINS` 也移除了这两个域名。**已发出的 p1/upload 历史外链现在会失效**（落到默认 server 返回 403，且证书不匹配），这是下线的预期结果。要恢复：把 disabled 文件里两段 server 块贴回 `example.com.conf`、证书从备份移回 `conf/ssl/`、把域名加回签发列表，再 `nginx -t && nginx -s reload`。证书由 `nginx-certforge`（腾讯云 DNS 自动验证）签发续期；新增域名要同时改 nginx 配置和 `NGINX_CERTFORGE_DOMAINS`。`SERVER_DOMAIN` 决定新生成的图片外链用哪个域名，改完要重启容器。

## 一键发布

在 `pixwharf` 目录执行：

```bash
make deploy
```

链路是：本机交叉编译 Go 二进制（`linux/amd64`）→ 前端 `pnpm build` 产物由 `go:embed` 一起编进二进制 → 打成 `scratch` 镜像 → `docker save | ssh deploy@pixwharf.example.com docker load` → 服务器上删旧容器、起新容器。构建脚本见 `scripts/build-release.sh`，发布镜像是 `Dockerfile.release`。

不在 Docker 里跑 Go 编译的原因：Mac 上 amd64 需要 qemu 模拟，慢且 Docker 虚拟机磁盘很容易被编译缓存撑满。现在的构建上下文 `.release/` 只有几十 MB。

单独构建 / 只重启：

```bash
make build       # 只构建镜像
make -s restart  # 镜像已在服务器上时，只重建容器
make logs        # 看服务器日志
```

## 环境变量

| 变量 | 说明 | 示例 |
|------|------|------|
| `DATABASE_DSN` | 必填，现有 PostgreSQL 连接串（库名仍是 `imgagent`） | `postgres://user:pass@host:5432/imgagent?pool_max_conns=20` |
| `REDIS_ADDR` | 必填 | `redis:6379` |
| `REDIS_PASSWORD` / `REDIS_DB` | 可选 | |
| `HTTP_SERVER_ADDR` | 监听地址，默认 `:80` | `:80` |
| `SERVER_DOMAIN` | 前端生成外链用的域名 | `https://pixwharf.example.com` |
| `AUTH_GRPC_ADDR` | 必填，远程 auth gRPC | `auth:50051` |

这些值从项目根目录 `.env`（已 gitignore）读入 Makefile，也可命令行覆盖。

## 列表接口与缩略图

`GET /api/file`（需登录）已改为分页，返回 `{ list, total }`：

| 参数 | 说明 | 默认 |
|------|------|------|
| `page` | 页码 | 1 |
| `size` | 每页条数，最大 100 | 40 |
| `q` | 文件名模糊搜索（`ILIKE`） | 空 |
| `tag` | 标签精确筛选（`tags @>`，jsonb） | 空 |

列表只跑两条 SQL（count + 分页），不再逐行查 `file_process`。`sql/queries/file.sql` 是 sqlc 源，改完要 `sqlc generate`；`sql/schema.sql` 已补上线上真实存在的 `tags jsonb` 列，否则生成时会把它丢掉。MCP 的 `list_files` 仍走 `service.All()` 全量，没跟着改。

缩略图：列表每项多一个 `thumbUrl`，形如 `https://pixwharf.example.com/{key}/1?w=400`。`GET /{key}/{tp}?w=200|400|800` 会在 302 到对象存储时附加缩放参数（OSS 用 `x-oss-process=image/resize,w_400/quality,q_85`，COS 用 `imageMogr2/thumbnail/400x`）。**不带 `w` 的外链仍是原图**，已发出去的链接语义不变；`w` 只放行三档固定值，避免被拿去刷任意尺寸。local 驱动没有图片处理能力，自动降级成原图。

## 服务器侧

- 容器名 `pixwharf`，网络 `docker_net`，不映射宿主端口，由 nginx 反代。
- nginx 的 upstream 仍写的是 `server imgagent:80;`，所以新容器**同时挂了 `pixwharf` 和 `imgagent` 两个 network-alias**，nginx 配置不用改。哪天想彻底清掉旧名，先改 nginx upstream 再去掉 alias。
- `make restart` 会先 `docker rm -f pixwharf imgagent`，避免旧容器抢别名。
- 图片存在阿里云 OSS（`driver.provider = oss`），容器没有数据卷，替换容器不会丢文件。
- 数据库迁移由 `gowk.AddMigrations` 在启动时自动执行，脚本全是 `CREATE TABLE IF NOT EXISTS`，重复启动安全。

## 备用：在容器内编译

`Dockerfile`（注意不是 `Dockerfile.release`）保留了容器内编译的完整流程，`make build-in-container` 会用到。要求 docker.io 可达且 Docker 虚拟机有足够磁盘；国内可用 `GO_IMAGE=docker.m.daocloud.io/library/golang:1.27.3-alpine` 换源。构建上下文是 **pixwharf 目录本身**，不要用父目录（那里几十 GB）。
