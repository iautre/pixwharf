package router

import (
	"io/fs"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/iautre/auth/pkg/authhttp"
	"github.com/iautre/gowk"
	"github.com/iautre/pixwharf/internal/app/mcpserver"
	"github.com/iautre/pixwharf/internal/app/middleware"
	"github.com/iautre/pixwharf/internal/app/router/handler"
	"github.com/iautre/pixwharf/internal/web"
)

func Routers() *gin.Engine {
	router := gowk.New()

	// 前端 SPA（history 模式）：
	//   /              首页上传页
	//   /console/*     控制台（图库 / 设置）
	//   /assets/*      构建产物
	// gin 静态段优先于参数段，所以这些路径会盖过下面的 /:name/:tp，
	// 已发出的图片外链 /{key}/{tp} 仍走 Redirect，不受影响。
	distFS, err := fs.Sub(web.FS, "dist")
	if err != nil {
		panic(err)
	}
	indexHTML, err := fs.ReadFile(distFS, "index.html")
	if err != nil {
		panic(err)
	}
	serveIndex := func(c *gin.Context) {
		c.Header("Cache-Control", "no-cache")
		c.Data(http.StatusOK, "text/html; charset=utf-8", indexHTML)
	}
	assetsFS, err := fs.Sub(distFS, "assets")
	if err != nil {
		panic(err)
	}

	router.GET("/", serveIndex)
	router.GET("/console", serveIndex)
	router.GET("/console/*filepath", serveIndex)
	router.StaticFS("/assets", http.FS(assetsFS))

	var (
		fileHandler      handler.FileHandler
		appHandler       handler.AppHandler
		driverHandler    handler.DriverHandler
		migrationHandler handler.MigrationHandler
	)

	// auth 以包的形式嵌在同一进程，跟业务共用 PostgreSQL 和 Redis，启动时自动建 auth_* 表。
	// 新版 auth 把应用 API 统一挂在 /api/v1，因此这里不再加 /api/auth 前缀；
	// Federated 打开第三方 OIDC 登录入口（/federated/*），provider 由管理员在后台配。
	m := authhttp.Setup(router, authhttp.SetupOptions{
		APIPrefix: "",
		Federated: true,
	})

	// MCP（Streamable HTTP）挂到主服务，复用同一端口。
	// tool 直连 internal/app/service，鉴权与受保护 HTTP 接口一致（CheckLogin + UserAuth，
	// 后者把 *authctx.User 写入 context 供 service 做用户隔离）。
	gowk.SetupMCP(router, "/mcp", mcpserver.NewProvider(), m.CheckLogin, m.UserAuth)

	// 文件访问（无需鉴权）
	router.GET("/:name/:tp", middleware.PreviewMiddleware(), fileHandler.Redirect)
	router.GET("/sts/:key",
		middleware.CheckAppMiddleware(),
		middleware.CheckDriverMiddleware(),
		fileHandler.GetSTS,
	)
	router.POST("/sts/:key",
		middleware.CheckAppMiddleware(),
		middleware.CheckDriverMiddleware(),
		fileHandler.Save,
	)
	router.POST("/upload/:key",
		middleware.CheckUploadFileMiddleware(),
		middleware.CheckAppMiddleware(),
		middleware.CheckDriverMiddleware(),
		fileHandler.Upload,
	)

	// 需要鉴权的管理 API。规范路径统一用复数资源名 + 标准 HTTP 方法；
	// 下方 compat 段保留旧路径，避免已发布的外部集成立即失效。
	api := router.Group("/api", m.CheckLogin, m.UserAuth)

	// STS 凭证是独立资源；文件创建同时接受 multipart 上传与已上传对象的 JSON 登记。
	stsChain := []gin.HandlerFunc{
		middleware.CheckUserAppMiddleware(),
		middleware.CheckDriverMiddleware(),
	}
	createChain := []gin.HandlerFunc{
		middleware.CheckUserAppMiddleware(),
		middleware.CheckDriverMiddleware(),
		withMultipartCheck(),
	}

	api.GET("/sts-tokens", append(stsChain, fileHandler.GetSTS)...)
	api.GET("/files", fileHandler.List)
	api.POST("/files", append(createChain, fileHandler.Create)...)
	api.GET("/files/:key", fileHandler.Info)
	api.PATCH("/files/:key", fileHandler.Update)
	api.DELETE("/files/:key", fileHandler.Delete)
	api.POST("/files/:key/ai-suggestions", fileHandler.AIRecognize)
	api.POST("/file-processes", fileHandler.Process)
	// 远程 URL 导入：与上传共享 app/driver 上下文，但不经过 multipart 校验。
	api.POST("/file-imports", append(stsChain, fileHandler.ImportURL)...)

	api.GET("/apps", appHandler.List)
	api.POST("/apps", appHandler.Add)
	api.PATCH("/apps/:id", appHandler.Update)
	api.DELETE("/apps/:id", appHandler.Delete)

	api.GET("/drivers", driverHandler.List)
	api.POST("/drivers", driverHandler.Add)
	api.PATCH("/drivers/:id", driverHandler.Update)
	api.DELETE("/drivers/:id", driverHandler.Delete)

	// 迁移是资源：POST 建任务，GET 读进度，PATCH 改状态（取消）。
	api.GET("/migrations", migrationHandler.List)
	api.POST("/migrations", migrationHandler.Start)
	api.GET("/migrations/:id", migrationHandler.Get)
	api.PATCH("/migrations/:id", migrationHandler.Update)

	// ---- 兼容旧路径（deprecated，后续版本移除）----
	api.GET("/file", fileHandler.List)
	api.GET("/file/sts", append(stsChain, fileHandler.GetSTS)...)
	api.POST("/file/sts", append(stsChain, fileHandler.Save)...)
	api.GET("/file/:name", fileHandler.Info)
	api.PUT("/file/:name", fileHandler.Update)
	api.DELETE("/file/:name", fileHandler.Delete)
	api.POST("/file/:name/ai", fileHandler.AIRecognize)
	api.POST("/file/upload", append(createChain, fileHandler.Create)...)
	api.POST("/file/process", fileHandler.Process)

	api.GET("/app", appHandler.List)
	api.POST("/app", appHandler.Add)
	api.PUT("/app/:id", appHandler.Update)
	api.DELETE("/app/:id", appHandler.Delete)

	api.GET("/driver", driverHandler.List)
	api.POST("/driver", driverHandler.Add)
	api.PUT("/driver/:id", driverHandler.Update)
	api.DELETE("/driver/:id", driverHandler.Delete)

	api.GET("/migration", migrationHandler.List)
	api.POST("/migration", migrationHandler.Start)
	api.GET("/migration/:id", migrationHandler.Get)
	api.POST("/migration/:id/cancel", migrationHandler.Cancel)
	api.PATCH("/migration/:id/cancel", migrationHandler.Cancel)

	return router
}

// withMultipartCheck 只对 multipart 上传做文件校验；同一 POST /files
// 也接受 JSON 形式的“已上传到对象存储”登记，因此不能无条件要求 multipart。
func withMultipartCheck() gin.HandlerFunc {
	check := middleware.CheckUploadFileMiddleware()
	return func(ctx *gin.Context) {
		if strings.HasPrefix(strings.ToLower(ctx.GetHeader("Content-Type")), "multipart/form-data") {
			check(ctx)
		}
	}
}
