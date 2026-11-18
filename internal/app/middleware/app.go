package middleware

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/iautre/auth/pkg/authctx"
	"github.com/iautre/pixwharf/internal/app/service"
	"github.com/iautre/pixwharf/internal/pkg/constant"
)

// 校验应用（外部 AppKey 方式）
func CheckAppMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		key := ctx.Param("key")
		secret := ctx.GetHeader("X-App-Secret")
		if secret == "" {
			// 兼容旧版请求头
			secret = ctx.GetHeader("X-Autre-Secret")
		}
		if key == "" || secret == "" {
			ctx.Error(constant.ERR_APP_KEY)
			ctx.Abort()
			return
		}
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
		ctx.Set(constant.CONTEXT_APP_KEY, app)
		ctx.Next()
	}
}

// 校验登陆用户应用（管理端，支持 appId 参数选择应用，默认取默认应用）
func CheckUserAppMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		user := authctx.ContextUser(ctx)
		if user == nil {
			ctx.Abort()
			return
		}
		var appService service.AppService

		// 支持通过 appId 指定应用
		if appIdStr := ctx.Query("appId"); appIdStr != "" {
			appId, err := strconv.ParseUint(appIdStr, 10, 64)
			if err == nil {
				app, err := appService.GetById(ctx, appId)
				if err == nil && app.UserId == uint64(user.Id) {
					ctx.Set(constant.CONTEXT_APP_KEY, app)
					ctx.Next()
					return
				}
			}
		}

		// 默认取用户的默认应用，不存在时自动创建（懒初始化）
		app, err := appService.EnsureDefaultApp(ctx, uint64(user.Id))
		if err != nil {
			ctx.Error(err)
			ctx.Abort()
			return
		}
		ctx.Set(constant.CONTEXT_APP_KEY, app)
		ctx.Next()
	}
}
