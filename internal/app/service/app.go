package service

import (
	"context"

	"github.com/iautre/auth/pkg/authctx"
	"github.com/iautre/pixwharf/internal/pkg/constant"
	"github.com/iautre/pixwharf/internal/pkg/dto"
	"github.com/iautre/pixwharf/internal/pkg/model"
	"github.com/iautre/pixwharf/internal/pkg/repository"
)

type AppService struct{}

func (a *AppService) List(ctx context.Context) ([]*model.App, error) {
	user := ctx.Value(authctx.ContextUserKey).(*authctx.User)
	apps, err := repository.NewAppRepository().GetByUserId(ctx, uint64(user.Id))
	if err != nil {
		return nil, err
	}
	for _, app := range apps {
		app.Main = app.Name == constant.DEFAULT_APP_NAME
	}
	return apps, nil
}

func (a *AppService) CreateApp(ctx context.Context, params *dto.AddAppParams) (*model.App, error) {
	user := ctx.Value(authctx.ContextUserKey).(*authctx.User)
	app := model.NewApp(uint64(user.Id), params.DriverId, params.Name, params.Dir, params.Description, false)
	err := repository.NewAppRepository().Save(ctx, app)
	app.Main = app.Name == constant.DEFAULT_APP_NAME
	return app, err
}

func (a *AppService) UpdateApp(ctx context.Context, id uint64, params *dto.UpdateAppParams) (*model.App, error) {
	repo := repository.NewAppRepository()
	app, err := repo.GetById(ctx, id)
	if err != nil {
		return nil, err
	}
	app.DriverId = params.DriverId
	app.Dir = params.Dir
	app.Description = params.Description
	app.Updated = nowTime()
	if err := repo.Save(ctx, app); err != nil {
		return nil, err
	}
	app.Main = app.Name == constant.DEFAULT_APP_NAME
	return app, nil
}

func (a *AppService) DeleteApp(ctx context.Context, id uint64) error {
	repo := repository.NewAppRepository()
	app, err := repo.GetById(ctx, id)
	if err != nil {
		return err
	}
	if app.Name == constant.DEFAULT_APP_NAME {
		return errorf("默认应用不可删除")
	}
	return repo.Delete(ctx, id)
}

// EnsureDefaultApp 确保用户有默认应用，没有则自动创建（无绑定驱动）
func (a *AppService) EnsureDefaultApp(ctx context.Context, userId uint64) (*model.App, error) {
	repo := repository.NewAppRepository()
	app, err := repo.GetUserDefault(ctx, userId)
	if err == nil {
		app.Main = true
		return app, nil
	}
	defaultApp := model.NewApp(userId, 0, constant.DEFAULT_APP_NAME, "", "默认应用", false)
	if err := repo.Save(ctx, defaultApp); err != nil {
		return nil, err
	}
	defaultApp.Main = true
	return defaultApp, nil
}

func (a *AppService) GetById(ctx context.Context, id uint64) (*model.App, error) {
	return repository.NewAppRepository().GetById(ctx, id)
}

func (a *AppService) GetByKey(ctx context.Context, key string) (*model.App, error) {
	return repository.NewAppRepository().GetByKey(ctx, key)
}

func (a *AppService) GetUserDefault(ctx context.Context, userId uint64) (*model.App, error) {
	return repository.NewAppRepository().GetUserDefault(ctx, userId)
}
