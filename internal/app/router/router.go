package router

import (
	"github.com/gin-gonic/gin"
	"github.com/iautre/gowk"
	"github.com/iautre/imgcloud/internal/app/middleware"
	"github.com/iautre/imgcloud/internal/app/router/handler"
)

func Routers() *gin.Engine {
	router := gowk.New()
	//
	//mwCORS := cors.New(cors.Config{
	//	//准许跨域请求网站,多个使用,分开,限制使用*
	//	AllowOrigins: []string{"*"},
	//	//准许使用的请求方式
	//	AllowMethods: []string{"PUT", "PATCH", "POST", "GET", "DELETE"},
	//	//准许使用的请求表头
	//	AllowHeaders: []string{"*"},
	//	//显示的请求表头
	//	ExposeHeaders: []string{"Content-Type"},
	//	//凭证共享,确定共享
	//	AllowCredentials: true,
	//	//容许跨域的原点网站,可以直接return true就万事大吉了
	//	AllowOriginFunc: func(origin string) bool {
	//		return true
	//	},
	//	//超时时间设定
	//	MaxAge: 24 * time.Hour,
	//})
	//router.Use(mwCORS)
	// log.SetMongo(gowk.Mongo().Database(conf.Mongo.Name))
	// log.SetLevel(log.TraceLevel)
	// router.Use(gowk.LogTrace(), gowk.Recover())
	//静态
	router.Static("/console", "./front/dist")
	//自定义接口
	var (
		fileHandler   handler.FileHandler
		appHandler    handler.AppHandler
		userHandler   handler.UserHandler
		driverHandler handler.DriverHandler
	)
	//注册和登录无需校验
	router.POST("/api/login", userHandler.Login)
	// router.POST("/api/register", userController.Register)
	//文件访问
	// router.GET("/:name/:tp", middleware.PreviewMiddleware(), fileController.Preview)
	router.GET("/:name/:tp", middleware.PreviewMiddleware(), fileHandler.Redirect)
	// 外部接口使用 文件上传 //按顺序校验 应用-存储驱动
	// router.POST(":key",
	// 	middleware.CheckUploadFileMiddleware(),
	// 	middleware.CheckAppMiddleware(),
	// 	middleware.CheckDirverMiddleware(),
	// 	fileController.Upload,
	// )
	router.GET("/sts/:key",
		// middleware.CheckUploadFileMiddleware(),
		middleware.CheckAppMiddleware(),
		middleware.CheckDirverMiddleware(),
		fileHandler.GetSTS,
	)

	router.POST("/sts/:key",
		// middleware.CheckUploadFileMiddleware(),
		middleware.CheckAppMiddleware(),
		middleware.CheckDirverMiddleware(),
		fileHandler.Save,
	)

	router.POST("/upload/:key",
		middleware.CheckUploadFileMiddleware(),
		middleware.CheckAppMiddleware(),
		middleware.CheckDirverMiddleware(),
		fileHandler.Upload,
	)

	//管理api
	api := router.Group("/api", gowk.CheckLoginMiddleware(), middleware.CheckUserMiddleware())
	api.GET("/user", middleware.CheckAdminMiddleware(), userHandler.List)       //分页（管理员）
	api.PUT("/user/:id", middleware.CheckAdminMiddleware(), userHandler.Status) //启用禁用（管理员）
	//只能自己
	api.PUT("/user", userHandler.Update)                    //修改信息
	api.PUT("/user/bind/:driverId", userHandler.BindDriver) //设置默认存储
	api.GET("/file", fileHandler.List)                      //分页
	api.GET("/file/:name", fileHandler.Info)
	api.GET("/file/sts",
		middleware.CheckUserAppMiddleware(),
		middleware.CheckDirverMiddleware(),
		fileHandler.GetSTS)
	api.POST("/file/sts",
		middleware.CheckUserAppMiddleware(),
		middleware.CheckDirverMiddleware(),
		fileHandler.Save) //保存文件上传
	api.POST("/file/upload",
		middleware.CheckUploadFileMiddleware(),
		middleware.CheckAppMiddleware(),
		middleware.CheckDirverMiddleware(),
		fileHandler.Upload)
	api.POST("/file/process",
		fileHandler.Process) //压缩处理
	api.DELETE("file/:name", fileHandler.Delete)              //删除文件
	api.GET("/app", appHandler.List)                          //分页
	api.POST("/app", appHandler.Add)                          //新增
	api.PUT("/app/:id", appHandler.Status)                    //启用/停用
	api.PUT("/app/:id/bind/:driverId", appHandler.BindDriver) //app绑定存储
	api.GET("/driver", driverHandler.List)                    //分页
	api.POST("/driver", driverHandler.Add)                    //新增
	api.PUT("/driver/:id", driverHandler.Status)              //启用/禁用

	return router
}
