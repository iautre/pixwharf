package service

import (
	"context"

	"github.com/iautre/imgcloud/internal/pkg/dto"
	"github.com/iautre/imgcloud/internal/pkg/model"
	"github.com/iautre/imgcloud/internal/pkg/repository"
	"github.com/iautre/imgcloud/internal/pkg/types"
)

type AppService struct {
}

// 创建应用
func (a *AppService) CreateApp(ctx context.Context, params *dto.AddAppParams) (*model.App, error) {
	user := ctx.Value(CONTEXT_USER_KEY).(*model.User)
	app := model.NewApp(user.Id, params.DriverId, params.Name, params.Dir, params.Description, false)
	repository := repository.NewAppRepository()
	err := repository.Save(ctx, app)
	return app, err
}

// 更改状态
func (a *AppService) UpdateStatus(ctx context.Context, appId string, status types.Status) {

}

func (as *AppService) GetByKey(ctx context.Context, key string) (*model.App, error) {
	repository := repository.NewAppRepository()
	return repository.GetByKey(ctx, key)
}

func (as *AppService) GetByUserId(ctx context.Context, userId uint64) ([]*model.App, error) {
	repository := repository.NewAppRepository()
	return repository.GetByUserId(ctx, userId)
}
func (as *AppService) GetUserDefault(ctx context.Context, userId uint64) (*model.App, error) {
	repository := repository.NewAppRepository()
	return repository.GetUserDefault(ctx, userId)
}
