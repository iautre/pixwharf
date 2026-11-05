package repository

import (
	"context"

	"github.com/iautre/pixwharf/internal/pkg/model"
	"github.com/iautre/pixwharf/internal/pkg/repository/db"
)

type AppRepository interface {
	Save(ctx context.Context, m *model.App) error
	GetById(ctx context.Context, id uint64) (*model.App, error)
	GetByKey(ctx context.Context, key string) (*model.App, error)
	GetByUserId(ctx context.Context, userId uint64) ([]*model.App, error)
	GetUserDefault(ctx context.Context, userId uint64) (*model.App, error)
	Delete(ctx context.Context, id uint64) error
}

func NewAppRepository() AppRepository {
	return &db.App{}
}
