package router

import (
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/iautre/gowk"
	"github.com/iautre/imgcloud/internal/app/middleware"
	"github.com/iautre/imgcloud/internal/app/router/controller"
)

func Routers() *gin.Engine {
	router := gowk.New()

	mwCORS := cors.New(cors.Config{
		//准许跨域请求网站,多个使用,分开,限制使用*
		AllowOrigins: []string{"*"},
		//准许使用的请求方式
		AllowMethods: []string{"PUT", "PATCH", "POST", "GET", "DELETE"},
		//准许使用的请求表头
		AllowHeaders: []string{"*"},
		//显示的请求表头
		ExposeHeaders: []string{"Content-Type"},
		//凭证共享,确定共享
		AllowCredentials: true,
		//容许跨域的原点网站,可以直接return true就万事大吉了
		AllowOriginFunc: func(origin string) bool {
			return true
		},
		//超时时间设定
		MaxAge: 24 * time.Hour,
	})
	router.Use(mwCORS)
	// log.SetMongo(gowk.Mongo().Database(conf.Mongo.Name))
	// log.SetLevel(log.TraceLevel)
	// router.Use(gowk.LogTrace(), gowk.Recover())
	//静态
	router.Static("/console", "./front/dist")
	//自定义接口
	var (
		fileController   controller.FileController
		appController    controller.AppController
		userController   controller.UserController
		driverController controller.DriverController
	)
	//注册和登录无需校验
	router.POST("/api/login", userController.Login)
	// router.POST("/api/register", userController.Register)
	//文件访问
	// router.GET("/:name/:tp", middleware.PreviewMiddleware(), fileController.Preview)
	router.GET("/:name/:tp", middleware.PreviewMiddleware(), fileController.Redirect)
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
		fileController.GetSTS,
	)

	router.POST("/sts/:key",
		// middleware.CheckUploadFileMiddleware(),
		middleware.CheckAppMiddleware(),
		middleware.CheckDirverMiddleware(),
		fileController.Save,
	)

	//管理api
	api := router.Group("/api", gowk.CheckLoginMiddleware(), middleware.CheckUserMiddleware())
	api.GET("/users", middleware.CheckAdminMiddleware(), userController.List)       //分页（管理员）
	api.PUT("/users/:id", middleware.CheckAdminMiddleware(), userController.Status) //启用禁用（管理员）
	//只能自己
	api.PUT("/users", userController.Update)                    //修改信息
	api.PUT("/users/bind/:driverId", userController.BindDriver) //设置默认存储
	api.GET("/files", fileController.List)                      //分页
	api.GET("/files/:name", fileController.Info)
	api.GET("/files/sts",
		middleware.CheckUserAppMiddleware(),
		middleware.CheckDirverMiddleware(),
		fileController.GetSTS)
	api.POST("/files/sts",
		middleware.CheckUserAppMiddleware(),
		middleware.CheckDirverMiddleware(),
		fileController.Save) //保存文件上传
	api.POST("/files/process",
		fileController.Process) //压缩处理二五年间
	api.DELETE("files/:name", fileController.Delete)              //删除文件
	api.GET("/apps", appController.List)                          //分页
	api.POST("/apps", appController.Add)                          //新增
	api.PUT("/apps/:id", appController.Status)                    //启用/停用
	api.PUT("/apps/:id/bind/:driverId", appController.BindDriver) //app绑定存储
	api.GET("/drivers", driverController.List)                    //分页
	api.POST("/drivers", driverController.Add)                    //新增
	api.PUT("/drivers/:id", driverController.Status)              //启用/禁用

	return router
}
