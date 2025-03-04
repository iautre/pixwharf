package service

import (
	"context"

	"github.com/iautre/imgcloud/internal/pkg/dto"
	"github.com/iautre/imgcloud/internal/pkg/model"
	"github.com/iautre/imgcloud/internal/pkg/repository"
)

type DriverService struct{}

func (s *DriverService) CreateDriver(ctx context.Context, params *dto.AddDriverParams) (*model.Driver, error) {
	user := ctx.Value(CONTEXT_USER_KEY).(*model.User)
	driver := model.NewDriver(user.Id, params.Provider, params.Bucket, params.Endpoint, params.Key, params.Secret, params.Style, params.DurationSeconds, params.RoleArn, params.RoleSessionName)
	repository := repository.NewDriverRepository()
	err := repository.Save(ctx, driver)
	return driver, err
}

func (ds *DriverService) GetById(ctx context.Context, id uint64) (*model.Driver, error) {
	repository := repository.NewDriverRepository()
	driver, err := repository.GetById(ctx, id)
	return driver, err
}
