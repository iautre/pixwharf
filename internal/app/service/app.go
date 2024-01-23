package service

import (
	"context"

	"github.com/iautre/gowk"
	"github.com/iautre/imgcloud/internal/pkg/dto"
	"github.com/iautre/imgcloud/internal/pkg/model"
	"github.com/iautre/imgcloud/internal/pkg/repository"
	"github.com/iautre/imgcloud/internal/pkg/types"
)

type AppService struct {
}

// 创建应用
func (a *AppService) CreateApp(ctx context.Context, params *dto.AddAppParams) *model.App {
	user := ctx.Value(CONTEXT_USER_KEY).(*model.User)
	app := model.NewApp(user.Id, params.DriverId, params.Name, params.Dir, params.Description, false)
	repository := repository.NewAppRepository()
	err := repository.Save(ctx, app)
	if err != nil {
		gowk.Panic(gowk.ERR, err)
	}
	return app
}

// 更改状态
func (a *AppService) UpdateStatus(ctx context.Context, appId string, status types.Status) {

}

func (as *AppService) GetByKey(ctx context.Context, key string) *model.App {
	repository := repository.NewAppRepository()
	app, err := repository.GetByKey(ctx, key)
	if err != nil {
		gowk.Panic(gowk.ERR, err)
	}
	return app
}

func (as *AppService) GetByUserId(ctx context.Context, userId int64) []*model.App {
	repository := repository.NewAppRepository()
	apps, err := repository.GetByUserId(ctx, userId)
	if err != nil {
		gowk.Panic(gowk.ERR, err)
	}
	return apps
}
func (as *AppService) GetUserDefault(ctx context.Context, userId int64) *model.App {
	repository := repository.NewAppRepository()
	app, err := repository.GetUserDefault(ctx, userId)
	if err != nil {
		gowk.Panic(gowk.ERR, err)
	}
	return app
}
