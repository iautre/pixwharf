package router

import (
	"io/fs"
	"net/http"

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
	// Federated 打开第三方 OIDC 登录入口（/federated/*），provider 由管理员在后台配。
	m := authhttp.Setup(router, authhttp.SetupOptions{
		APIPrefix: "/api/auth",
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

	// 需要鉴权的管理 API
	api := router.Group("/api", m.CheckLogin, m.UserAuth)
	api.GET("/file", fileHandler.List)
	api.GET("/file/:name", fileHandler.Info)
	api.PUT("/file/:name", fileHandler.Update)
	api.POST("/file/:name/ai", fileHandler.AIRecognize)
	api.GET("/file/sts",
		middleware.CheckUserAppMiddleware(),
		middleware.CheckDriverMiddleware(),
		fileHandler.GetSTS)
	api.POST("/file/sts",
		middleware.CheckUserAppMiddleware(),
		middleware.CheckDriverMiddleware(),
		fileHandler.Save)
	api.POST("/file/upload",
		middleware.CheckUploadFileMiddleware(),
		middleware.CheckUserAppMiddleware(),
		middleware.CheckDriverMiddleware(),
		fileHandler.Upload)
	api.POST("/file/process", fileHandler.Process)
	api.DELETE("file/:name", fileHandler.Delete)
	api.GET("/app", appHandler.List)
	api.POST("/app", appHandler.Add)
	api.PUT("/app/:id", appHandler.Update)
	api.DELETE("/app/:id", appHandler.Delete)
	api.GET("/driver", driverHandler.List)
	api.POST("/driver", driverHandler.Add)
	api.PUT("/driver/:id", driverHandler.Update)
	api.DELETE("/driver/:id", driverHandler.Delete)

	// 驱动迁移：后台任务，POST 建任务、GET 轮询进度
	api.GET("/migration", migrationHandler.List)
	api.POST("/migration", migrationHandler.Start)
	api.GET("/migration/:id", migrationHandler.Get)
	api.POST("/migration/:id/cancel", migrationHandler.Cancel)

	return router
}
