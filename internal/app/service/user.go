package service

import (
	"context"
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/iautre/gowk"
	"github.com/iautre/imgcloud/internal/pkg/dto"
	"github.com/iautre/imgcloud/internal/pkg/model"
	"github.com/iautre/imgcloud/internal/pkg/repository"
)

const CONTEXT_USER_KEY = "CONTEXT_USER_KEY"

type UserService struct {
}

func (u *UserService) GetById(ctx context.Context, id uint64) (*model.User, error) {
	repository := repository.NewUserpRepository()
	return repository.GetById(ctx, id)
}

func (u *UserService) GetByToken(ctx context.Context, token string) (*model.User, error) {
	repository := repository.NewUserpRepository()
	return repository.GetByToken(ctx, token)
}

// 登录
func (u *UserService) Login(ctx context.Context, params *dto.LoginParams) (*model.User, error) {
	//校验code和account
	if params.Account != "13800138000" || params.Code != "0000000" {
		gowk.Panic(gowk.NewError("账号或密码错误"), errors.New("账号或密码错误"))
	}
	repository := repository.NewUserpRepository()
	user, err := repository.GetByPhone(ctx, params.Account)
	if err != nil {
		return nil, err
	}
	err = repository.UpdateToken(ctx, user.Id, user.Token)
	if err != nil {
		return nil, err
	}
	return user, nil
}

// 注册
func (u *UserService) Register(ctx *gin.Context, params *dto.RegisterParams) (*model.User, error) {
	//检测是否存在
	//创建用户
	user := model.NewUser(params.Phone, "", params.Name)
	repository := repository.NewUserpRepository()
	err := repository.Save(ctx, user)
	if err != nil {
		return nil, err
	}
	// //创建默认应用
	// ctx.Set(CONTEXT_USER_KEY, user)
	// appParams := &dto.AddAppParams{
	// 	Name:        constant.DEFAULT_APP_NAME,
	// 	Description: "默认",
	// }
	// var appService AppService
	// app := appService.CreateApp(ctx, appParams)
	// user.Apps = []*model.App{app}
	//返回token
	return user, nil
}
