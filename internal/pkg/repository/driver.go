package repository

import (
	"context"

	"github.com/iautre/pixwharf/internal/pkg/model"
	"github.com/iautre/pixwharf/internal/pkg/repository/db"
)

type DriverRepository interface {
	Save(ctx context.Context, m *model.Driver) error
	GetById(ctx context.Context, id uint64) (*model.Driver, error)
	GetByKey(ctx context.Context, key string) (*model.Driver, error)
	GetByUserId(ctx context.Context, userId uint64) ([]*model.Driver, error)
	StatsByUserId(ctx context.Context, userId uint64) (map[uint64]*model.DriverStat, error)
	Delete(ctx context.Context, id uint64) error
}

func NewDriverRepository() DriverRepository {
	return &db.Driver{}
}
