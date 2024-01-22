package repository

import (
	"context"

	"github.com/iautre/imgcloud/internal/pkg/model"
	"github.com/iautre/imgcloud/internal/pkg/repository/gorm"
)

type FileRepository interface {
	Save(context.Context, *model.File) error
	GetByKey(context.Context, string) (*model.File, error)
	GetById(context.Context, int64) (*model.File, error)
	All(context.Context) ([]*model.File, error)
	Process(context.Context, *model.Process) error
}

func NewFileRepository(db ...string) FileRepository {

	return &gorm.File{}
}
