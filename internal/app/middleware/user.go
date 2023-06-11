package middleware

import (
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/iautre/gowk"
	"github.com/iautre/imgcloud/internal/app/service"
	"github.com/iautre/imgcloud/internal/pkg/constant"
	"github.com/iautre/imgcloud/internal/pkg/model"
)

func CheckUserMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var userService service.UserService
		loginId := gowk.GetLoginId[string](ctx)
		user := userService.GetById(ctx, loginId)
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
