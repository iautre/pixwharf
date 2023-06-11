package service

import (
	"context"

	"github.com/iautre/gowk"
	"github.com/iautre/imgcloud/internal/pkg/constant"
	"github.com/iautre/imgcloud/internal/pkg/dto"
	"github.com/iautre/imgcloud/internal/pkg/model"
)

type DriverService struct{}

func (s *DriverService) CreateDriver(ctx context.Context, params *dto.AddDriverParams) *model.Driver {
	user := ctx.Value(CONTEXT_USER_KEY).(*model.User)
	driver := model.NewDriver(user.Id.Hex(), params.Provider, params.Bucket, params.Endpoint, params.Key, params.Secret, params.Style)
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
		gowk.Panic(constant.ERR_NO_DRIVER, err)
	}
	return driver
}
