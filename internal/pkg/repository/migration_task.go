package repository

import (
	"context"

	"github.com/iautre/pixwharf/internal/pkg/model"
	"github.com/iautre/pixwharf/internal/pkg/repository/db"
)

type MigrationTaskRepository interface {
	Create(context.Context, *model.MigrationTask) error
	GetById(context.Context, uint64) (*model.MigrationTask, error)
	ListByUserId(ctx context.Context, userId uint64, limit int) ([]*model.MigrationTask, error)
	// CountActiveBySource 统计某源驱动下仍在排队/执行的迁移任务数，用于互斥
	CountActiveBySource(ctx context.Context, sourceDriverId uint64) (int64, error)
	UpdateProgress(ctx context.Context, id uint64, done, skipped, failed, total int) error
	UpdateMessage(ctx context.Context, id uint64, message string) error
	SetStatus(ctx context.Context, id uint64, status, message string) error
	Finish(ctx context.Context, task *model.MigrationTask) error
	// MarkInterrupted 把进程重启后残留的 pending/running 任务标记为中断
	MarkInterrupted(ctx context.Context) error
}

func NewMigrationTaskRepository() MigrationTaskRepository {
	return &db.MigrationTask{}
}
