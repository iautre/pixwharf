# pixwharf

自托管的图床 / 文件床。前端产物编进后端二进制，**部署只有一个可执行文件加一份环境变量**。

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
- 基于 [iautre/auth](https://github.com/iautre/auth)，以包的形式嵌在同一进程里，跟 Pixwharf 共用同一个 PostgreSQL 和 Redis，启动时自动建 `auth_*` 表（迁移用 1000001+ 保留段，不跟业务表冲突）
- 账号 + 验证码登录，验证码注册（手机号/邮箱），也支持 Passkey 与 TOTP
- 可接第三方 OIDC 登录：Google、GitLab、Keycloak 等，provider 用管理员接口配
- 系统里还没有管理员时，第一个注册的账号自动成为管理员
- 不需要单独部署 auth 服务，也没有 gRPC 依赖

## 准备

- PostgreSQL 和 Redis，自己准备好（容器外）
- 首次启动会自动建表、跑迁移，不用手动导 SQL
- 镜像基于 scratch，约 46MB，没有 shell 和 busybox

## 启动

三步：构建镜像 → 填配置 → 起服务。前端和 Go 都在镜像里编译，宿主机不用装 node。

```bash
make build                    # 等价于 docker build -t pixwharf .

cp .env.example .env          # 至少填 DATABASE_DSN、REDIS_ADDR
docker compose up -d
```

打开 `http://localhost:8080`。

不想用 compose，直接 `docker run` 也行：

```bash
docker run -d -p 8080:80 \
  -e HTTP_SERVER_ADDR=:80 \
  -e DATABASE_DSN='postgres://user:pass@host:5432/pixwharf?pool_max_conns=20' \
  -e REDIS_ADDR='redis:6379' \
  -e SERVER_DOMAIN='http://localhost:8080' \
  pixwharf
```

`docker run` 不读 `.env`：要么 `-e` 逐个给，要么 `--env-file .env`。后者不做 `$` 解释，但也不会去掉引号，值本身不要加引号。

## 配置

全部通过环境变量，没有配置文件。完整清单和默认值在 [`.env.example`](.env.example)，照着填即可。

只有两个变量不直接进容器：

- `HTTP_SERVER_ADDR`：镜像和 compose 里固定 `:80`，改了端口映射就对不上；只有裸跑二进制时才用它（默认 `:3030`）。
- `HOST_PORT`：只给 compose 用，控制宿主机端口，默认 `8080`。

留空的变量（`AI_API_KEY`、`BASE_URL` 等）注入空字符串，程序内部按“未设置”处理，回落默认值。

反向代理接入：注释掉 `compose.yaml` 里的 `ports`，改用它末尾那段 `docker_net` 外部网络，容器不占宿主端口。`SERVER_DOMAIN` 决定新生成的图片外链用哪个域名，改完要重启容器。

compose 有两个坑：

- `.env` 里的值会被 `${}` 插值。密码里有 `$` 必须用单引号包住，否则 `$` 后面的部分会当成变量名吃掉。
- 变量名写错不报错，只会注入空字符串。改完用 `docker compose config` 看一眼最终值。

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

MCP 挂在 `/mcp`（Streamable HTTP），工具都是只读，鉴权与上面的管理接口一致。

认证接口由 auth 一并挂进来：

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| `POST` | `/api/auth/login` | 账号 + 验证码登录，返回 token |
| `POST` | `/api/auth/verification/send` | 发送验证码 |
| `POST` | `/api/auth/register/code` | 验证码注册（注册即登录） |
| `GET` | `/api/auth/user/info` | 当前用户信息 |
| `POST` | `/api/auth/logout` | 注销 |
| `GET` | `/federated/providers` | 已启用的第三方登录方式 |
| `GET` | `/federated/:provider/login` | 发起第三方 OIDC 登录 |

其余账号相关接口（资料修改、Passkey、TOTP、第三方身份绑定、provider 管理）都在 `/api/auth` 下，路径以 auth 的文档为准。

## 升级与部署

见 [DEPLOY.md](DEPLOY.md)。

## License

[MIT](LICENSE)
