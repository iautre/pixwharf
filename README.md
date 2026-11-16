# pixwharf

自托管的图床 / 文件床。后端 Go，前端 Vue，前端产物用 `go:embed` 编进同一个二进制——**部署只有一个可执行文件加一份环境变量**。

## 功能

**上传**
- 拖拽、粘贴、多选，图片和视频都行
- 上传前读 EXIF：拍摄时间、相机、镜头、GPS 坐标

**图库**
- 分页浏览、文件名搜索、标签筛选
- 缩略图走对象存储的图片处理，原图链接不受影响
- 大图灯箱、单张删除

**存储驱动**
- 阿里云 OSS、腾讯云 COS、本地目录，可同时配多个
- 前端直传：后端签发 STS 临时凭证，文件不经过服务端
- 每个驱动可配访问域名、CDN 域名、图片样式
- 外链形如 `/{key}/1`，加 `?w=200|400|800` 出对应宽度缩略图，**不带 `w` 永远是原图**

**驱动间迁移**
- `copy`：逐个对象复制到目标驱动，改完指向后再重建衍生图，可选删除源对象
- `switch`：不复制数据，只把文件指向改到新驱动，适合已经用 rclone / ossutil 同步过的场景；提交前抽样校验目标对象是否存在
- 后台任务执行，前端轮询进度，支持取消，失败明细落库

**应用与密钥**
- 每个应用一套 key / secret，外部系统带 `X-App-Secret` 头即可调用上传与 STS 接口

**AI 打标**
- 接 OpenAI 兼容的视觉接口，给单张图生成中文标签和一句话描述（可选，不配 `AI_API_KEY` 就不启用）

**MCP**
- `/mcp` 暴露只读工具：应用列表、驱动列表、文件列表、文件详情，可直接挂到支持 MCP 的客户端

**认证**
- 基于 [iautre/auth](https://github.com/iautre/auth)，支持原生 user 表、本地挂载、远程 gRPC 三种模式

## 技术栈

| 层 | 选型 |
| --- | --- |
| 后端 | Go 1.27、gin（[gowk](https://github.com/iautre/gowk)）、pgx、sqlc |
| 数据 | PostgreSQL（元数据）、Redis（缓存与凭证） |
| 前端 | Vue 3、TypeScript、Vite、Tailwind CSS |
| 交付 | 单二进制，或 scratch 镜像（约 46MB） |

## 快速开始

依赖：Go 1.27+、PostgreSQL、Redis。改前端才需要 Node 26+ 与 pnpm 12（打镜像时前端在容器里构建，宿主机不用装）。

程序只读环境变量，不读 `.env` 文件——`.env` 只有 `make` 和 `docker compose` 会用到。

```bash
export DATABASE_DSN='postgres://user:pass@localhost:5432/pixwharf?pool_max_conns=20'
export REDIS_ADDR='localhost:6379'
HTTP_SERVER_ADDR=:8080 go run .   # 前端 dev 的代理指向 8080；不设则默认 :3030
```

二进制里用 `go:embed` 嵌了前端页面，想让页面是最新的，先构建一次前端（见下）。

前端开发（热更新，`/api` 与 `/sts` 代理到 `localhost:8080`）：

```bash
cd front
pnpm install
pnpm dev                      # http://localhost:5173
```

改完前端要重新构建到 `internal/web/dist`，`go:embed` 才读得到：

```bash
cd front && pnpm build && cd ..
rsync -a --delete front/dist/ internal/web/dist/
go build -o pixwharf .
```

`internal/web/dist` 是空的（没跑过这一步）时，`go build` 会直接报 `pattern dist: no matching files found`，不会产出一个没有页面的二进制。

## Docker

前端和 Go 都在镜像内构建，宿主机不需要 node/pnpm。`make build` 一步到位：

```bash
make build                    # docker build
```

手动等价：

```bash
docker build -t pixwharf .
```

镜像拉不动 docker.io 时（国内常见），下面「基础镜像」一节有换镜像源的写法。

### compose 启动

```bash
cp .env.example .env          # 至少填 DATABASE_DSN、REDIS_ADDR
docker compose up -d
```

`compose.yaml` 把变量逐个显式列出（不走 `env_file`），值来自同目录 `.env`，shell 里的同名变量优先级更高。容器内固定监听 80，宿主端口由 `HOST_PORT` 决定，默认 8080。

和反向代理同机部署时不需要映射端口：注释掉 `ports`，改用 `docker_net` 外部网络，`compose.yaml` 末尾有现成的注释块。

compose 的两个坑：

- `.env` 里的值会被 `${}` 插值。密码里有 `$` 必须用单引号包住，否则 `$` 后面的部分会当成变量名吃掉。
- 变量名写错不报错，只会注入空字符串。改完用 `docker compose config` 看一眼最终值。

也可以直接 `docker run`：

```bash
docker run -d -p 8080:80 \
  -e HTTP_SERVER_ADDR=:80 \
  -e DATABASE_DSN='postgres://user:pass@host:5432/pixwharf?pool_max_conns=20' \
  -e REDIS_ADDR='redis:6379' \
  -e SERVER_DOMAIN='http://localhost:8080' \
  pixwharf
```

`docker run` 不会读 `.env`：要么 `-e` 逐个给，要么 `--env-file .env`。后者不做 `$` 解释，但也不会去掉引号，值本身不要加引号。

### 基础镜像

构建用到的两个基础镜像都固定到具体 alpine 版本（3.24 是当前稳定分支）：前端 `node:26-alpine3.24`，后端 `golang:1.27.3-alpine3.24`。`Makefile` 默认走国内镜像源，拉得动 docker.io 的话可以直接覆盖：

```bash
make build GO_IMAGE=golang:1.27.3-alpine3.24 NODE_IMAGE=node:26-alpine3.24
```

前端依赖默认走 npmmirror，需要换源就加 `--build-arg NPM_REGISTRY=https://registry.npmjs.org`（`pnpm` 版本同理，`--build-arg PNPM_VERSION=12.16.1`）。

## 配置

全部通过环境变量，没有配置文件。完整清单和默认值在 [`.env.example`](.env.example)，复制成 `.env` 改就行：

```bash
cp .env.example .env
```

只有两个变量不直接进容器：

- `HTTP_SERVER_ADDR`：镜像和 compose 里固定 `:80`，改了映射就对不上；本地 `go run` 才用它（默认 `:3030`）。
- `HOST_PORT`：只给 compose 用，控制宿主端口，默认 `8080`。

部署用的 `make deploy` / `make restart` 另外读 `.env` 里的 `DEPLOY_HOST`、`NETWORK`、`EXTRA_ALIAS`，见 [DEPLOY.md](DEPLOY.md)。

留空的变量（`AI_API_KEY`、`AUTH_GRPC_ADDR` 等）注入空字符串，程序内部按“未设置”处理，回落默认值。

## 接口

外链（无需登录）：

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| `GET` | `/{key}/{tp}` | 文件外链，302 到对象存储或本地文件 |
| `GET` / `POST` | `/sts/{appKey}` | 用应用密钥换 STS 临时凭证 / 落库文件记录 |
| `POST` | `/upload/{appKey}` | 用应用密钥直接上传 |

管理接口（需登录，`/api` 前缀）：

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| `GET` | `/api/file` | 分页列表，支持 `page`、`size`、`q`、`tag` |
| `GET` / `PUT` / `DELETE` | `/api/file/:name` | 详情 / 更新 / 删除 |
| `POST` | `/api/file/:name/ai` | 生成标签与备注 |
| `GET` / `POST` | `/api/file/sts` | 当前用户的 STS 凭证与落库 |
| `POST` | `/api/file/upload` | 当前用户直接上传 |
| `GET` `POST` `PUT` `DELETE` | `/api/driver` | 存储驱动增删改查 |
| `GET` `POST` `PUT` `DELETE` | `/api/app` | 应用增删改查 |
| `GET` / `POST` | `/api/migration` | 迁移任务列表 / 创建 |
| `GET` | `/api/migration/:id` | 轮询任务进度 |
| `POST` | `/api/migration/:id/cancel` | 取消任务 |

## 目录结构

```
cmd/            启动入口：注册迁移、跑 HTTP 服务
internal/app/   路由、中间件、handler、业务服务、MCP
internal/pkg/   模型、仓储、存储驱动（oss / cos / local）、常量
internal/db/    sqlc 生成的代码，不要手改
migrations/     启动时自动执行的 SQL 迁移
sql/            schema.sql 与 sqlc 查询源文件
front/          Vue 3 前端
internal/web/   只有 embed.go，负责把 internal/web/dist 嵌进二进制
scripts/        发布构建脚本
```

改 SQL 查询后重新生成代码：

```bash
sqlc generate
```

## 提交前检查

仓库带了一个 pre-commit 钩子，用来挡住不该进仓库的东西：私钥、云厂商 AccessKey、OpenAI 风格 key、手机号、硬编码密码，以及 `.env` / `conf.ini` / `conf.yaml` 这类配置文件和 `.pem` / `.key` 证书。

钩子默认不生效，clone 之后开启一次：

```bash
git config core.hooksPath .githooks
```

它还有一层本地私有词表：真实域名、内部主机名这类只在自己机器上用的词，写到 `.git/private-patterns`，一行一个正则片段。这个文件在 `.git` 目录里，不会被提交，也不会随仓库分发。

```
# .git/private-patterns
my-real-domain\.com
internal-hostname
```

确实需要绕过时用 `git commit --no-verify`。

## 部署

见 [DEPLOY.md](DEPLOY.md)。

## License

[MIT](LICENSE)
