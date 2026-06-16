package repository

import (
	"context"

	"github.com/iautre/imgagent/internal/pkg/model"
	"github.com/iautre/imgagent/internal/pkg/repository/db"
)

type FileRepository interface {
	Save(context.Context, *model.File) error
	GetByKey(context.Context, string) (*model.File, error)
	GetById(context.Context, uint64) (*model.File, error)
	All(context.Context) ([]*model.File, error)
	Process(context.Context, *model.Process) error
	Delete(context.Context, string) error
	UpdateMeta(ctx context.Context, key string, remark string, tags []string) error
	ListByDriverId(ctx context.Context, driverId uint64) ([]*model.File, error)
	UpdateStorage(ctx context.Context, fileId, driverId uint64, dir, path string) error
	DeleteProcesses(ctx context.Context, fileId uint64) error
}

func NewFileRepository() FileRepository {
	return &db.File{}
}
