package db

import (
	"context"
	"encoding/json"

	"github.com/iautre/gowk"
	idb "github.com/iautre/pixwharf/internal/db"
	"github.com/iautre/pixwharf/internal/pkg/model"
)

type MigrationTask struct{}

func (r *MigrationTask) Create(ctx context.Context, m *model.MigrationTask) error {
	row, err := q(gowk.DB(ctx)).CreateMigrationTask(ctx, idb.CreateMigrationTaskParams{
		UserID:         pi(int64(m.UserId)),
		SourceDriverID: pi(int64(m.SourceDriverId)),
		TargetDriverID: pi(int64(m.TargetDriverId)),
		Mode:           pt(m.Mode),
		DeleteSource:   pb(m.DeleteSource),
		KeepPath:       pb(m.KeepPath),
		Force:          pb(m.Force),
		Status:         pt(m.Status),
		Total:          pi(int64(m.Total)),
	})
	if err != nil {
		return err
	}
	*m = *toModelMigrationTask(row)
	return nil
}

func (r *MigrationTask) GetById(ctx context.Context, id uint64) (*model.MigrationTask, error) {
	row, err := q(gowk.DB(ctx)).GetMigrationTask(ctx, int32(id))
	if err != nil {
		return nil, err
	}
	return toModelMigrationTask(row), nil
}

func (r *MigrationTask) ListByUserId(ctx context.Context, userId uint64, limit int) ([]*model.MigrationTask, error) {
	rows, err := q(gowk.DB(ctx)).ListMigrationTasks(ctx, idb.ListMigrationTasksParams{
		UserID: pi(int64(userId)),
		Limit:  int32(limit),
	})
	if err != nil {
		return nil, err
	}
	tasks := make([]*model.MigrationTask, len(rows))
	for i, row := range rows {
		tasks[i] = toModelMigrationTask(row)
	}
	return tasks, nil
}

func (r *MigrationTask) CountActiveBySource(ctx context.Context, sourceDriverId uint64) (int64, error) {
	return q(gowk.DB(ctx)).CountActiveTasksBySource(ctx, pi(int64(sourceDriverId)))
}

func (r *MigrationTask) UpdateProgress(ctx context.Context, id uint64, done, skipped, failed, total int) error {
	return q(gowk.DB(ctx)).UpdateMigrationTaskProgress(ctx, idb.UpdateMigrationTaskProgressParams{
		ID:      int32(id),
		Done:    pi(int64(done)),
		Skipped: pi(int64(skipped)),
		Failed:  pi(int64(failed)),
		Total:   pi(int64(total)),
	})
}

func (r *MigrationTask) UpdateMessage(ctx context.Context, id uint64, message string) error {
	return q(gowk.DB(ctx)).UpdateMigrationTaskMessage(ctx, idb.UpdateMigrationTaskMessageParams{
		ID:      int32(id),
		Message: pt(message),
	})
}

func (r *MigrationTask) SetStatus(ctx context.Context, id uint64, status, message string) error {
	return q(gowk.DB(ctx)).SetMigrationTaskStatus(ctx, idb.SetMigrationTaskStatusParams{
		ID:      int32(id),
		Status:  pt(status),
		Message: pt(message),
	})
}

func (r *MigrationTask) Finish(ctx context.Context, m *model.MigrationTask) error {
	var failures []byte
	if len(m.Failures) > 0 {
		b, err := json.Marshal(m.Failures)
		if err != nil {
			return err
		}
		failures = b
	}
	return q(gowk.DB(ctx)).FinishMigrationTask(ctx, idb.FinishMigrationTaskParams{
		ID:       int32(m.Id),
		Status:   pt(m.Status),
		Done:     pi(int64(m.Done)),
		Skipped:  pi(int64(m.Skipped)),
		Failed:   pi(int64(m.Failed)),
		Total:    pi(int64(m.Total)),
		Message:  pt(m.Message),
		Failures: failures,
	})
}

func (r *MigrationTask) MarkInterrupted(ctx context.Context) error {
	return q(gowk.DB(ctx)).MarkInterruptedTasks(ctx)
}

func toModelMigrationTask(row idb.MigrationTask) *model.MigrationTask {
	m := &model.MigrationTask{
		Id:             uint64(row.ID),
		UserId:         uint64(ti(row.UserID)),
		SourceDriverId: uint64(ti(row.SourceDriverID)),
		TargetDriverId: uint64(ti(row.TargetDriverID)),
		Mode:           ts(row.Mode),
		DeleteSource:   tb(row.DeleteSource),
		KeepPath:       tb(row.KeepPath),
		Force:          tb(row.Force),
		Status:         ts(row.Status),
		Total:          int(ti(row.Total)),
		Done:           int(ti(row.Done)),
		Skipped:        int(ti(row.Skipped)),
		Failed:         int(ti(row.Failed)),
		Message:        ts(row.Message),
		Created:        ttz(row.Created),
		Updated:        ttz(row.Updated),
		Finished:       ttz(row.Finished),
	}
	if len(row.Failures) > 0 {
		var failures []*model.MigrationFailure
		if err := json.Unmarshal(row.Failures, &failures); err == nil {
			m.Failures = failures
		}
	}
	m.RefreshPercent()
	return m
}
