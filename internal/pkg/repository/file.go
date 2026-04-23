package repository

import (
	"context"

	"github.com/iautre/imgcloud/internal/pkg/model"
	"github.com/iautre/imgcloud/internal/pkg/repository/db"
)

type FileRepository interface {
	Save(context.Context, *model.File) error
	GetByKey(context.Context, string) (*model.File, error)
	GetById(context.Context, uint64) (*model.File, error)
	All(context.Context) ([]*model.File, error)
	Process(context.Context, *model.Process) error
	Delete(context.Context, string) error
	UpdateMeta(ctx context.Context, key string, remark string, tags []string) error
}

func NewFileRepository() FileRepository {
	return &db.File{}
}
