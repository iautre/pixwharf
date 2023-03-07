package middleware

import (
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/iautre/gowk"
	"github.com/iautre/imgcloud/constant"
	"github.com/iautre/imgcloud/model"
	"github.com/iautre/imgcloud/service"
)

func CheckUserMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		//获取token,
		token := ctx.GetHeader("Authorization")
		if token == "" {
			gowk.Panic(gowk.ERR, errors.New("无token"))
		}
		//通过token获取用户信息
		var userService service.UserService
		user := userService.GetByToken(ctx, token)
		//成功后存放user
		ctx.Set(constant.CONTEXT_USER_KEY, user)
	}
}

func CheckAdminMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		v, ok := ctx.Get(constant.CONTEXT_USER_KEY)
		if !ok {
			gowk.Panic(gowk.ERR, errors.New("非管理员"))
		}
		if v.(*model.User).Group != constant.USER_GROUP_ADMIN {
			gowk.Panic(gowk.ERR, errors.New("非管理员"))
		}
		ctx.Next()
	}
}
