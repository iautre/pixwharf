package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/iautre/gowk"
	"github.com/iautre/imgcloud/internal/app/service"
	"github.com/iautre/imgcloud/internal/pkg/dto"
)

type UserHandler struct{}

// 列表
func (uc *UserHandler) List(ctx *gin.Context) {}

// 注册
func (uc *UserHandler) Register(ctx *gin.Context) {
	params := &dto.RegisterParams{}
	err := ctx.ShouldBind(params)
	if err != nil {
		ctx.Error(err)
		return
	}
	var userService service.UserService
	user, err := userService.Register(ctx, params)
	if err != nil {
		ctx.Error(err)
		return
	}
	token, err := gowk.Login(ctx, user.Id)
	if err != nil {
		ctx.Error(err)
		return
	}
	gowk.Success(ctx, &dto.LoginRes{
		Token:    token,
		Nickname: user.Nickname,
		UserId:   user.Id,
	})
}

// 登陆
func (uc *UserHandler) Login(ctx *gin.Context) {
	params := &dto.LoginParams{}
	err := ctx.ShouldBind(params)
	if err != nil {
		ctx.Error(err)
		return
	}
	var userService service.UserService
	user, err := userService.Login(ctx, params)
	if err != nil {
		ctx.Error(err)
		return
	}
	token, err := gowk.Login(ctx, user.Id)
	if err != nil {
		ctx.Error(err)
		return
	}
	gowk.Success(ctx, &dto.LoginRes{
		Token:    token,
		UserId:   user.Id,
		Nickname: user.Nickname,
	})
}

// （管理员）启用/停用
func (uc *UserHandler) Status(ctx *gin.Context) {}

// 更新个人信息
func (uc *UserHandler) Update(ctx *gin.Context) {}

// 设置默认存储
func (uc *UserHandler) BindDriver(ctx *gin.Context) {}
