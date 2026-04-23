package service

import (
	"context"

	auth "github.com/iautre/auth/pkg/embed"
	"github.com/iautre/imgcloud/internal/pkg/constant"
	"github.com/iautre/imgcloud/internal/pkg/dto"
	"github.com/iautre/imgcloud/internal/pkg/model"
	"github.com/iautre/imgcloud/internal/pkg/repository"
)

type DriverService struct{}

func (s *DriverService) List(ctx context.Context) ([]*model.Driver, error) {
	user := ctx.Value(auth.ContextUserKey).(*auth.User)
	return repository.NewDriverRepository().GetByUserId(ctx, uint64(user.Id))
}

func (s *DriverService) CreateDriver(ctx context.Context, params *dto.AddDriverParams) (*model.Driver, error) {
	user := ctx.Value(auth.ContextUserKey).(*auth.User)
	driver := &model.Driver{
		UserId:      uint64(user.Id),
		Provider:    params.Provider,
		Bucket:      params.Bucket,
		Region:      params.Region,
		Endpoint:    params.Endpoint,
		STSEndpoint: params.StsEndpoint,
		Key:         params.Key,
		Secret:      params.Secret,
		Dir:         params.Dir,
		Style:       params.Style,
		Domain:      params.Domain,
		Cdn:         params.Cdn,
		Status:      constant.ENABLE,
		Created:     nowTime(),
		Updated:     nowTime(),
		AssumeRole: &model.AssumeRole{
			DurationSeconds: params.DurationSeconds,
			RoleArn:         params.RoleArn,
			RoleSessionName: params.RoleSessionName,
		},
	}
	err := repository.NewDriverRepository().Save(ctx, driver)
	return driver, err
}

func (s *DriverService) UpdateDriver(ctx context.Context, id uint64, params *dto.AddDriverParams) (*model.Driver, error) {
	repo := repository.NewDriverRepository()
	driver, err := repo.GetById(ctx, id)
	if err != nil {
		return nil, err
	}
	driver.Provider = params.Provider
	driver.Bucket = params.Bucket
	driver.Region = params.Region
	driver.Endpoint = params.Endpoint
	driver.STSEndpoint = params.StsEndpoint
	driver.Key = params.Key
	driver.Secret = params.Secret
	driver.Dir = params.Dir
	driver.Style = params.Style
	driver.Domain = params.Domain
	driver.Cdn = params.Cdn
	if driver.AssumeRole == nil {
		driver.AssumeRole = &model.AssumeRole{}
	}
	driver.AssumeRole.DurationSeconds = params.DurationSeconds
	driver.AssumeRole.RoleArn = params.RoleArn
	driver.AssumeRole.RoleSessionName = params.RoleSessionName
	driver.Updated = nowTime()
	err = repo.Save(ctx, driver)
	return driver, err
}

func (s *DriverService) DeleteDriver(ctx context.Context, id uint64) error {
	return repository.NewDriverRepository().Delete(ctx, id)
}

func (s *DriverService) GetById(ctx context.Context, id uint64) (*model.Driver, error) {
	return repository.NewDriverRepository().GetById(ctx, id)
}
