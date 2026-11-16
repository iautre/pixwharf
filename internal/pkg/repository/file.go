package repository

import (
	"context"

	"github.com/iautre/pixwharf/internal/pkg/model"
	"github.com/iautre/pixwharf/internal/pkg/repository/db"
)

type FileRepository interface {
	Save(context.Context, *model.File) error
	GetByKey(context.Context, string) (*model.File, error)
	GetById(context.Context, uint64) (*model.File, error)
	All(context.Context) ([]*model.File, error)
	// Page 分页查询，只做两条 SQL，不逐行加载 process（列表接口用不到）
	Page(ctx context.Context, keyword, tag string, limit, offset int) ([]*model.File, int64, error)
	Process(context.Context, *model.Process) error
	Delete(context.Context, string) error
	UpdateMeta(ctx context.Context, key string, remark string, tags []string) error
	ListByDriverId(ctx context.Context, driverId uint64) ([]*model.File, error)
	// CountByDriverId 统计某驱动下未删除文件数量
	CountByDriverId(ctx context.Context, driverId uint64) (int64, error)
	// ListForMigration 迁移专用：只取路径相关字段，不逐行加载衍生记录
	ListForMigration(ctx context.Context, driverId uint64) ([]*model.File, error)
	UpdateStorage(ctx context.Context, fileId, driverId uint64, dir, path string) error
	DeleteProcesses(ctx context.Context, fileId uint64) error
}

func NewFileRepository() FileRepository {
	return &db.File{}
}
