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
		user, err := func() (_user *model.User, _e *gowk.ErrorCode) {
			defer func() {
				if r := recover(); r != nil {
					_e = r.(*gowk.ErrorCode)
				}
			}()
			//获取token,
			token := ctx.GetHeader("Authorization")
			if token == "" {
				gowk.Panic(gowk.ERR, errors.New("无token"))
			}
			//通过token获取用户信息
			var userService service.UserService
			_user = userService.GetByToken(ctx, token)
			return _user, _e
		}()
		if err != nil {
			// gowk.Panic(err, errors.New("认证失败"))
			gowk.Response().Fail(ctx, err, errors.New("认证失败"))
			return
		}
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
