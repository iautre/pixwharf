package repository

import (
	"context"

	"github.com/iautre/imgcloud/internal/pkg/model"
	"github.com/iautre/imgcloud/internal/pkg/repository/gorm"
	"github.com/iautre/imgcloud/internal/pkg/repository/mongo"
)

type DriverRepository interface {
	Save(ctx context.Context, m *model.Driver) error
	GetById(ctx context.Context, id uint64) (*model.Driver, error)
	GetByKey(ctx context.Context, key string) (*model.Driver, error)
}

func NewDriverRepository(db ...string) DriverRepository {
	if len(db) > 0 && db[0] == "mongo" {
		return &mongo.Driver{}
	}
	return &gorm.Driver{}
}
