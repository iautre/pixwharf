# pixwharf

自托管的图床 / 文件床。前端编进后端二进制，部署只需要一个可执行文件加一份环境变量。数据库可选 PostgreSQL 或 SQLite。

[English](README.md)

## 功能

**上传与图库**
- 五种添加方式：选文件、粘贴文件、粘贴图片链接、从别的网页复制图片、拖拽；图片和视频都行
- 粘贴的链接由服务端下载（`POST /api/file-imports`），绕开浏览器跨域限制
- 上传前在浏览器里读 EXIF：拍摄时间、相机、镜头、GPS
- 图库分页浏览、文件名搜索、标签筛选，大图灯箱、单张删除
- 外链 `/{key}/{tp}` 302 到对象存储；加 `?w=200|400|800` 出缩略图，**不带 `w` 永远是原图**

**多种存储，前端直传**
- 阿里云 OSS、腾讯云 COS、本地目录可同时配多个
- 后端签发 STS 临时凭证，文件直传对象存储，不经过服务端
- 每个驱动单独配访问域名、CDN 域名、图片样式

**驱动间迁移**
- `copy`：逐个复制对象到目标驱动，可选删源
- `switch`：只改文件指向、不复制数据，适合已用 rclone / ossutil 同步过的场景
- 后台任务，前端轮询进度，支持取消，失败明细落库

**给别人用**
- 应用 + key/secret：外部系统带 `X-App-Secret` 头即可调用上传与 STS 接口
- `/mcp` 提供应用、驱动与文件工具：文件列表 / 搜索、详情 / 外链、读取内容（图片直接返回）、上传、更新元信息、删除、AI 打标

**AI 打标（可选）**
- 接 OpenAI 兼容视觉接口，给单张图生成中文标签和一句话描述；不配 `AI_API_KEY` 就不启用

**认证**
- 账号 + 验证码登录 / 注册，支持 Passkey 与 TOTP
- 可接第三方 OIDC 登录（Google、GitLab、Keycloak 等）
- 第一个注册的账号自动成为管理员

## 快速开始

准备 PostgreSQL + Redis，或者只准备 Redis 用 SQLite。首次启动自动建表，不用导 SQL。镜像基于 scratch，约 46MB。

```bash
cp .env.example .env
# 至少填 REDIS_ADDR 和 SERVER_DOMAIN；数据库二选一：
#   PostgreSQL：填 DATABASE_DSN，DATABASE_DRIVER 留空
#   SQLite：清空 DATABASE_DSN，填 DATABASE_DRIVER=sqlite 和 SQLITE_PATH
make build                    # 前端在镜像里编译，宿主机不用装 node
docker compose up -d
```

打开 `http://localhost:8080`，第一个注册的账号就是管理员。进控制台后在「存储驱动」里加一个驱动才能上传。

直接跑镜像也可以（镜像里固定监听 `:80`）：

```bash
docker run -d -p 8080:80 \
  -e HTTP_SERVER_ADDR=:80 \
  -e DATABASE_DSN='postgres://user:pass@host:5432/pixwharf?pool_max_conns=20' \
  -e REDIS_ADDR='redis:6379' \
  -e SERVER_DOMAIN='http://localhost:8080' \
  pixwharf
```

`docker run` 不读 `.env`：要么 `-e` 逐个给，要么 `--env-file .env`。后者不做 `$` 解释，也不会去掉引号，值本身不要加引号。

本地开发（不 build 镜像）跑 `go run .`，监听地址取 `HTTP_SERVER_ADDR`，默认 `:3030`。

## 常用操作

**传图**：首页拖拽 / 粘贴 / 选文件即可。每项显示上传进度，完成后拿到形如 `https://你的域名/{key}/1` 的外链。

**缩略图**：外链后加 `?w=200`、`?w=400`、`?w=800`。OSS / COS 走对象存储的图片处理，local 驱动自动降级为原图。

**AI 打标**：在控制台图片详情里点「AI 识别」。需要先配 `AI_API_KEY`，可改 `AI_API_BASE` 和 `AI_MODEL`。

**外部系统调用**：在控制台建应用拿到 key/secret，请求带 `X-App-Secret` 头：
- `GET /sts/{appKey}` 换 STS 临时凭证
- `POST /sts/{appKey}` 登记已上传对象
- `POST /upload/{appKey}` 服务端直传

**MCP**：客户端指向 `http://localhost:8080/mcp`（Streamable HTTP），用浏览器会话或 Bearer token 鉴权。

## 配置

全部通过环境变量，完整清单和默认值见 [`.env.example`](.env.example)。几个要点：

- `DATABASE_DSN` / `DATABASE_DRIVER` / `SQLITE_PATH`：数据库二选一，切换驱动**不会迁移数据**，两个库互不通用。
- `SERVER_DOMAIN`：生成图片外链用的域名，改完要重启容器。
- `BASE_URL`：对外访问地址，走 https 必填，否则写操作会被同源校验拦成 403。
- `AUTH_ENCRYPTION_KEY`：`BASE_URL` 为 https 时必填，32 字节 base64 / hex（`openssl rand -base64 32`）；启用后不可更换。
- 反向代理接入时注释掉 `compose.yaml` 的 `ports`，改用末尾的 `docker_net` 外部网络。

compose 的两个坑：`.env` 里的 `$` 会被插值，密码含 `$` 要用单引号包住；变量名写错只会注入空字符串，改完用 `docker compose config` 核对。

## API

业务接口为资源型 REST（复数资源名 + 标准 HTTP 方法，旧单数路径保留兼容）：

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| `GET` / `POST` | `/api/files` | 列表（`page`、`size`、`q`、`tag`）/ 创建 |
| `GET` / `PATCH` / `DELETE` | `/api/files/:key` | 详情 / 更新 / 删除 |
| `POST` | `/api/files/:key/ai-suggestions` | AI 生成标签与备注 |
| `POST` | `/api/file-processes` | 重跑衍生图处理 |
| `POST` | `/api/file-imports` | 从远程 URL 导入（`{"url":"...","name":"..."}`） |
| `GET` | `/api/sts-tokens` | 当前用户的 STS 凭证 |
| `GET` / `POST` | `/api/apps`、`/api/drivers` | 应用 / 存储驱动 |
| `PATCH` / `DELETE` | `/api/apps/:id`、`/api/drivers/:id` | 更新 / 删除 |
| `GET` / `POST` | `/api/migrations` | 迁移任务列表 / 创建 |
| `GET` / `PATCH` | `/api/migrations/:id` | 进度 / 取消（`{"status":"cancelled"}`） |

认证接口挂在 `/api/v1`（由 [auth](https://github.com/iautre/auth) 提供）：

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| `POST` | `/api/v1/sessions` | 登录（`account`+`code` 走 TOTP，`target`+`code` 走邮箱验证码） |
| `DELETE` | `/api/v1/sessions/current` | 退出 |
| `POST` | `/api/v1/verification-codes` | 发验证码 |
| `POST` | `/api/v1/registrations` | 注册 |
| `GET` | `/api/v1/users/me` | 当前用户 |
| `GET` | `/api/v1/federated-providers` | 可用的第三方登录 |
| `GET` | `/federated/:provider/login` | 发起 OIDC 登录 |

其余账号接口（Passkey、TOTP、provider 管理等）见 auth 文档。

## AI Skill

[`skills/pixwharf/`](skills/pixwharf/) 是一个 skill，让 AI 助手知道 pixwharf 是什么、能干什么、怎么通过 MCP 工具或 REST API 操作它。内容全是 Markdown，安装只是复制文件，不执行任何东西。

一条命令安装：

```bash
curl -fsSL https://raw.githubusercontent.com/iautre/pixwharf/main/skills/pixwharf/install.sh | bash
```

装到 `~/.workbuddy/skills/pixwharf`，重启客户端后技能列表才会刷新，再到 **设置 → 技能 → 已安装** 确认。仓库克隆后也可以直接跑 `bash skills/pixwharf/install.sh`。已装过同名的会自动备份，不会覆盖；目标目录与镜像地址等选项见 [skills/pixwharf/README.md](skills/pixwharf/README.md)。

## 部署

生产环境用 CNB 构建镜像、服务器拉取启动；配置和步骤见 [DEPLOY.md](DEPLOY.md)。

## License

[MIT](LICENSE)
