package service

import (
	"context"

	"github.com/iautre/gowk"
	"github.com/iautre/imgcloud/dto"
	"github.com/iautre/imgcloud/model"
	"github.com/iautre/imgcloud/types"
	"golang.org/x/exp/slog"
)

type AppService struct {
}

func NewAppService() *AppService {
	return &AppService{}
}

// 创建应用
func (a *AppService) CreateApp(ctx context.Context, params *dto.AddAppParams) *model.App {
	user := ctx.Value(CONTEXT_USER_KEY).(*model.User)
	app := model.NewApp(user.Id.Hex(), params.Name, params.Dir, params.Description)
	err := app.Add(ctx)
	if err != nil {
		slog.ErrorCtx(ctx, err.Error(), err)
		gowk.Panic(gowk.ERR, err.Error())
	}
	return app
}

// 更改状态
func (a *AppService) UpdateStatus(ctx context.Context, appId string, status types.Status) {

}

func (as *AppService) GetByKey(ctx context.Context, key string) *model.App {
	m := &model.App{}
	app, err := m.GetByKey(ctx, key)
	if err != nil {
		slog.ErrorCtx(ctx, err.Error(), err)
		gowk.Panic(gowk.ERR, err.Error())
	}
	return app
}

func (as *AppService) GetByUserId(ctx context.Context, userId string) []*model.App {
	m := &model.App{}
	apps, err := m.GetByUserId(ctx, userId)
	if err != nil {
		slog.ErrorCtx(ctx, err.Error(), err)
		gowk.Panic(gowk.ERR, err.Error())
	}
	return apps
}
func (as *AppService) GetUserDefault(ctx context.Context, userId string) *model.App {
	m := &model.App{}
	app, err := m.GetUserDefault(ctx, userId)
	if err != nil {
		slog.ErrorCtx(ctx, err.Error(), err)
		gowk.Panic(gowk.ERR, err.Error())
	}
	return app
}
