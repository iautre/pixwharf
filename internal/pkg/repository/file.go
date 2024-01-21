package repository

import (
	"context"

	"github.com/iautre/imgcloud/internal/pkg/model"
	"github.com/iautre/imgcloud/internal/pkg/repository/gorm"
	"github.com/iautre/imgcloud/internal/pkg/repository/mongo"
)

type FileRepository interface {
	Save(context.Context, *model.File) error
	GetByKey(context.Context, string) (*model.File, error)
	All(context.Context) ([]*model.File, error)
}

func NewFileRepository(db ...string) FileRepository {
	if len(db) > 0 && db[0] == "mongo" {
		return &mongo.File{}
	}
	return &gorm.File{}
}
