package repository

import (
	"context"

	"github.com/iautre/imgcloud/internal/pkg/model"
	"github.com/iautre/imgcloud/internal/pkg/repository/gorm"
	"github.com/iautre/imgcloud/internal/pkg/repository/mongo"
)

type UserRepository interface {
	Save(ctx context.Context, m *model.User) error
	GetById(ctx context.Context, id uint64) (*model.User, error)
	GetByToken(ctx context.Context, token string) (*model.User, error)
	GetByPhone(ctx context.Context, phone string) (*model.User, error)
	UpdateToken(ctx context.Context, userId uint64, token string) error
}

func NewUserpRepository(db ...string) UserRepository {
	if len(db) > 0 && db[0] == "mongo" {
		return &mongo.User{}
	}
	return &gorm.User{}
}
