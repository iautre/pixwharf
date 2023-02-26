package service

import (
	"context"

	"github.com/iautre/gowk"
	"github.com/iautre/imgcloud/dto"
	"github.com/iautre/imgcloud/model"
	"golang.org/x/exp/slog"
)

type DriverService struct{}

func NewDriverService() *DriverService {
	return &DriverService{}
}

func (s *DriverService) CreateApp(ctx context.Context, params *dto.AddDriverParams) *model.Driver {
	user := ctx.Value(CONTEXT_USER_KEY).(*model.User)
	driver := model.NewDriver(user.Id.Hex(), params.Provider, params.Bucket, params.Endpoint, params.Key, params.Secret)
	err := driver.Add(ctx)
	if err != nil {
		slog.ErrorCtx(ctx, err.Error(), err)
		gowk.Panic(gowk.ERR, err.Error())
	}
	return driver
}

func (ds *DriverService) GetById(ctx context.Context, id string) *model.Driver {
	m := &model.Driver{}
	driver, err := m.GetById(ctx, id)
	if err != nil {
		slog.ErrorCtx(ctx, err.Error(), err)
		gowk.Panic(gowk.ERR, "应用不存在")
	}
	return driver
}
