package middleware

import (
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/iautre/gowk"
	"github.com/iautre/imgcloud/constant"
	"github.com/iautre/imgcloud/model"
	"github.com/iautre/imgcloud/service"
)

// 校验应用
func CheckAppMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		//优先appkey
		key := ctx.Param("key")
		secret := ctx.GetHeader("X-App-Secret")
		if key == "" || secret == "" {
			gowk.Panic(gowk.ERR, errors.New("无认证参数"))
		}
		//通过appkey获取应用信息
		appService := &service.AppService{}
		app := appService.GetByKey(ctx, key)
		if app.Secret != secret {
			gowk.Panic(gowk.ERR, errors.New("认证失败"))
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
		appService := &service.AppService{}
		app := appService.GetUserDefault(ctx, user.Id.Hex())
		//存放应用信息
		ctx.Set(constant.CONTEXT_APP_KEY, app)
		ctx.Next()
	}
}
