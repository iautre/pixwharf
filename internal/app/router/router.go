package router

import (
	"io/fs"
	"net/http"

	"github.com/gin-gonic/gin"
	auth "github.com/iautre/auth/pkg/embed"
	"github.com/iautre/gowk"
	"github.com/iautre/imgagent/internal/app/mcpserver"
	"github.com/iautre/imgagent/internal/app/middleware"
	"github.com/iautre/imgagent/internal/app/router/handler"
	"github.com/iautre/imgagent/web"
)

func Routers() *gin.Engine {
	router := gowk.New()

	// 前端静态文件
	distFS, _ := fs.Sub(web.FS, "dist")
	router.GET("/console", func(c *gin.Context) { c.Redirect(http.StatusMovedPermanently, "/console/") })
	router.StaticFS("/console/", http.FS(distFS))

	var (
		fileHandler   handler.FileHandler
		appHandler    handler.AppHandler
		driverHandler handler.DriverHandler
	)

	// auth 路由挂载 + 中间件 + 登录入口（远程 gRPC，需 AUTH_GRPC_ADDR）
	mw := auth.Setup(router, "/api/auth")

	// MCP（Streamable HTTP）挂到主服务，复用同一端口。
	// tool 直连 internal/app/service，鉴权与受保护 HTTP 接口一致（mw.Login + mw.UserAuth，
	// 后者把 *User 写入 context 供 service 做用户隔离）。
	gowk.SetupMCP(router, "/mcp", mcpserver.NewProvider(), mw.Login, mw.UserAuth)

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
	api := router.Group("/api", mw.Login, mw.UserAuth)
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
	api.POST("/file/migrate", fileHandler.Migrate)
	api.DELETE("file/:name", fileHandler.Delete)
	api.GET("/app", appHandler.List)
	api.POST("/app", appHandler.Add)
	api.PUT("/app/:id", appHandler.Update)
	api.DELETE("/app/:id", appHandler.Delete)
	api.GET("/driver", driverHandler.List)
	api.POST("/driver", driverHandler.Add)
	api.PUT("/driver/:id", driverHandler.Update)
	api.DELETE("/driver/:id", driverHandler.Delete)

	return router
}
