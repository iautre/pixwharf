package router

import (
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/iautre/gowk"
	"github.com/iautre/gowk/auth"
	"github.com/iautre/gowk/conf"
	"github.com/iautre/gowk/log"
	"github.com/iautre/imgcloud/service"
)

func Routers() *gin.Engine {
	router := gin.New()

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

	log.SetMongo(gowk.Mongo().Database(conf.Mongo.Name))
	log.SetLevel(log.TraceLevel)
	router.Use(gowk.Middleware().Recover(), log.RequestMiddleware())
	fileController := NewFileController()
	auth.Init(&auth.Config{
		ApiKeyName: "ak",
		JwtSecret:  []byte("122222"),
	}, &service.Account{}, auth.Api, auth.Brear)
	//登陆
	auth.Router(router.Group("/api"))
	// 访问
	// router.GET("/:name/info", fileController.Info)
	router.GET("/:name/:tp", fileController.PreviewMiddleware, fileController.Preview)

	// //需要认证的
	// routerGroup := router.Group("/", auth.Middleware)
	// //	上传
	// routerGroup.POST(":key", fileController.Upload)
	router.POST(":key", fileController.Upload)
	router.DELETE(":key/:name", fileController.Delete)
	return router
}
