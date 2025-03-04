package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/iautre/imgcloud/internal/app/service"
	"github.com/iautre/imgcloud/internal/pkg/constant"
	"github.com/iautre/imgcloud/internal/pkg/model"
)

// 校验应用
func CheckAppMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		//优先appkey
		key := ctx.Param("key")
		secret := ctx.GetHeader("X-App-Secret")
		if key == "" || secret == "" {
			ctx.Error(constant.ERR_APP_KEY)
			ctx.Abort()
			return
		}
		//通过appkey获取应用信息
		var appService service.AppService
		app, err := appService.GetByKey(ctx, key)
		if err != nil {
			ctx.Error(err)
			ctx.Abort()
			return
		}
		if app.Secret != secret {
			ctx.Error(constant.ERR_APP_KEY)
			ctx.Abort()
			return
		}
		//存放应用信息
		ctx.Set(constant.CONTEXT_APP_KEY, app)
		ctx.Next()
	}
}

// 校验登陆用户默认应用
func CheckUserAppMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		user := ctx.MustGet(constant.CONTEXT_USER_KEY).(*model.User)
		//获取用户默认应用
		var appService service.AppService
		app, err := appService.GetUserDefault(ctx, user.Id)
		if err != nil {
			ctx.Error(err)
			ctx.Abort()
			return
		}
		//存放应用信息
		ctx.Set(constant.CONTEXT_APP_KEY, app)
		ctx.Next()
	}
}
