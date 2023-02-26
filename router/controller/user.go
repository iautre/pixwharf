package controller

import (
	"github.com/gin-gonic/gin"
	"github.com/iautre/gowk"
	"github.com/iautre/imgcloud/dto"
	"github.com/iautre/imgcloud/service"
	"golang.org/x/exp/slog"
)

type UserController struct{}

// 列表
func (uc *UserController) List(ctx *gin.Context) {}

// 注册
func (uc *UserController) Register(ctx *gin.Context) {
	params := &dto.RegisterParams{}
	err := ctx.ShouldBind(params)
	if err != nil {
		slog.ErrorCtx(ctx, err.Error(), err)
		gowk.Panic(gowk.ERR, err.Error())
	}
	token, user := service.NewUserService().Register(ctx, params)
	gowk.Response().Success(ctx, &dto.LoginRes{
		Token:    token.Token,
		Nickname: user.Nickname,
		UserId:   user.Id.Hex(),
	})
}

// 登陆
func (uc *UserController) Login(ctx *gin.Context) {
	params := &dto.LoginParams{}
	err := ctx.ShouldBind(params)
	if err != nil {
		slog.ErrorCtx(ctx, err.Error(), err)
		gowk.Panic(gowk.ERR, err.Error())
	}
	tokens, user := service.NewUserService().Login(ctx, params)
	gowk.Response().Success(ctx, &dto.LoginRes{
		Token:    tokens.Token,
		UserId:   user.Id.Hex(),
		Nickname: user.Nickname,
	})
}

// （管理员）启用/停用
func (uc *UserController) Status(ctx *gin.Context) {}

// 更新个人信息
func (uc *UserController) Update(ctx *gin.Context) {}

// 设置默认存储
func (uc *UserController) BindDriver(ctx *gin.Context) {}
