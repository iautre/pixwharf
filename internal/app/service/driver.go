package service

import (
	"context"

	"github.com/iautre/auth/pkg/authctx"
	"github.com/iautre/pixwharf/internal/pkg/constant"
	"github.com/iautre/pixwharf/internal/pkg/dto"
	"github.com/iautre/pixwharf/internal/pkg/model"
	"github.com/iautre/pixwharf/internal/pkg/repository"
)

type DriverService struct{}

func (s *DriverService) List(ctx context.Context) ([]*model.Driver, error) {
	user := ctx.Value(authctx.ContextUserKey).(*authctx.User)
	repo := repository.NewDriverRepository()
	drivers, err := repo.GetByUserId(ctx, uint64(user.Id))
	if err != nil {
		return nil, err
	}
	// 统计失败不影响列表本身，前端最多是不显示文件数
	stats, err := repo.StatsByUserId(ctx, uint64(user.Id))
	if err != nil {
		return drivers, nil
	}
	for _, d := range drivers {
		if st, ok := stats[d.Id]; ok {
			d.FileCount = st.FileCount
			d.TotalSize = st.TotalSize
		}
	}
	return drivers, nil
}

func (s *DriverService) CreateDriver(ctx context.Context, params *dto.AddDriverParams) (*model.Driver, error) {
	user := ctx.Value(authctx.ContextUserKey).(*authctx.User)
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
