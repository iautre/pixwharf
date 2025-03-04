package repository

import (
	"context"

	"github.com/iautre/imgcloud/internal/pkg/model"
	"github.com/iautre/imgcloud/internal/pkg/repository/gorm"
	"github.com/iautre/imgcloud/internal/pkg/repository/mongo"
)

type AppRepository interface {
	Save(ctx context.Context, m *model.App) error
	GetByKey(ctx context.Context, key string) (*model.App, error)
	GetByUserId(ctx context.Context, userId uint64) ([]*model.App, error)
	GetUserDefault(ctx context.Context, userId uint64) (*model.App, error)
}

func NewAppRepository(db ...string) AppRepository {
	if len(db) > 0 && db[0] == "mongo" {
		return &mongo.App{}
	}
	return &gorm.App{}
}
