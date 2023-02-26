package service

import (
	"context"
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/iautre/gowk"
	"github.com/iautre/imgcloud/constant"
	"github.com/iautre/imgcloud/dto"
	"github.com/iautre/imgcloud/model"
	"golang.org/x/exp/slog"
)

const CONTEXT_USER_KEY = "CONTEXT_USER_KEY"

type UserService struct {
}

func NewUserService() *UserService {
	return &UserService{}
}

func (u *UserService) GetByToken(ctx context.Context, token string) *model.User {
	m := &model.User{}
	user, err := m.GetByToken(ctx, token)
	if err != nil {
		slog.ErrorCtx(ctx, errors.New("认证失败").Error(), err)
		gowk.Panic(gowk.ERR, "认证失败")
	}
	return user
}

// 登录
func (u *UserService) Login(ctx context.Context, params *dto.LoginParams) (*model.TokenInfo, *model.User) {
	//校验code和account
	if params.Accout != "13800138000" || params.Code != "0000000" {
		slog.ErrorCtx(ctx, errors.New("账号或密码错误").Error(), nil)
		gowk.Panic(gowk.ERR, "账号或密码错误")
	}
	user := &model.User{}
	user, err := user.GetByPhone(ctx, params.Accout)
	if err != nil {
		slog.ErrorCtx(ctx, errors.New("登陆失败2").Error(), nil)
		gowk.Panic(gowk.ERR, "登陆失败2")
	}
	//生成token
	user.Token = gowk.UUID()
	err = user.UpdateById(ctx, user.Token)
	if err != nil {
		slog.ErrorCtx(ctx, errors.New("登陆失败").Error(), err)
		gowk.Panic(gowk.ERR, "登陆失败")
	}
	return u.CreateToken(ctx, user), user
}

// 注册
func (u *UserService) Register(ctx *gin.Context, params *dto.RegisterParams) (*model.TokenInfo, *model.User) {
	//检测是否存在
	//创建用户
	user := model.NewUser(params.Phone, "", params.Name)
	err := user.Add(ctx)
	if err != nil {
		slog.ErrorCtx(ctx, err.Error(), err)
		gowk.Panic(gowk.ERR, err.Error())
	}
	//创建默认应用
	ctx.Set(CONTEXT_USER_KEY, user)
	appParams := &dto.AddAppParams{
		Name:        constant.DEFAULT_APP_NAME,
		Description: "默认",
	}
	app := NewAppService().CreateApp(ctx, appParams)
	user.Apps = []*model.App{app}
	//返回token
	return u.CreateToken(ctx, user), user
}

// 生成token
func (u *UserService) CreateToken(ctx context.Context, user *model.User) *model.TokenInfo {
	return &model.TokenInfo{
		Token: user.Token,
	}
}
