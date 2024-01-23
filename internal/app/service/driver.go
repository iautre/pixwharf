package service

import (
	"context"

	"github.com/iautre/gowk"
	"github.com/iautre/imgcloud/internal/pkg/constant"
	"github.com/iautre/imgcloud/internal/pkg/dto"
	"github.com/iautre/imgcloud/internal/pkg/model"
	"github.com/iautre/imgcloud/internal/pkg/repository"
)

type DriverService struct{}

func (s *DriverService) CreateDriver(ctx context.Context, params *dto.AddDriverParams) *model.Driver {
	user := ctx.Value(CONTEXT_USER_KEY).(*model.User)
	driver := model.NewDriver(user.Id, params.Provider, params.Bucket, params.Endpoint, params.Key, params.Secret, params.Style, params.DurationSeconds, params.RoleArn, params.RoleSessionName)
	repository := repository.NewDriverRepository()
	err := repository.Save(ctx, driver)
	if err != nil {
		gowk.Panic(gowk.ERR, err)
	}
	return driver
}

func (ds *DriverService) GetById(ctx context.Context, id int64) *model.Driver {
	repository := repository.NewDriverRepository()
	driver, err := repository.GetById(ctx, id)
	if err != nil {
		gowk.Panic(constant.ERR_NO_DRIVER, err)
	}
	return driver
}
