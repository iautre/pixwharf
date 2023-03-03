package service

import (
	"context"

	"github.com/iautre/gowk"
	"github.com/iautre/imgcloud/dto"
	"github.com/iautre/imgcloud/model"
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
		gowk.Panic(gowk.ERR, err)
	}
	return driver
}

func (ds *DriverService) GetById(ctx context.Context, id string) *model.Driver {
	m := &model.Driver{}
	driver, err := m.GetById(ctx, id)
	if err != nil {
		gowk.Panic(gowk.NewError("应用不存在"), err)
	}
	return driver
}
