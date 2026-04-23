package db

import (
	"context"
	"time"

	"github.com/iautre/gowk"
	idb "github.com/iautre/imgcloud/internal/db"
	"github.com/iautre/imgcloud/internal/pkg/model"
	"github.com/jackc/pgx/v5/pgtype"
)

type App struct{}

func (r *App) Save(ctx context.Context, m *model.App) error {
	if m.Id == 0 {
		row, err := q(gowk.DB(ctx)).InsertApp(ctx, idb.InsertAppParams{
			UserID:      pi(int64(m.UserId)),
			DriverID:    pi(int64(m.DriverId)),
			Name:        pt(m.Name),
			Dir:         pt(m.Dir),
			Key:         pt(m.Key),
			Secret:      pt(m.Secret),
			Description: pt(m.Description),
			Status:      piStatus(m.Status),
			Created:     ptz(m.Created),
			Updated:     ptz(m.Updated),
		})
		if err != nil {
			return err
		}
		m.Id = uint64(row.ID)
		return nil
	}
	_, err := q(gowk.DB(ctx)).UpdateApp(ctx, idb.UpdateAppParams{
		UserID:      pi(int64(m.UserId)),
		DriverID:    pi(int64(m.DriverId)),
		Name:        pt(m.Name),
		Dir:         pt(m.Dir),
		Key:         pt(m.Key),
		Secret:      pt(m.Secret),
		Description: pt(m.Description),
		Status:      piStatus(m.Status),
		Updated:     pgtype.Timestamptz{Time: time.Now(), Valid: true},
		ID:          int32(m.Id),
	})
	return err
}

func (r *App) GetByKey(ctx context.Context, key string) (*model.App, error) {
	row, err := q(gowk.DB(ctx)).GetAppByKey(ctx, pt(key))
	if err != nil {
		return nil, err
	}
	return toModelApp(row), nil
}

func (r *App) GetByUserId(ctx context.Context, userId uint64) ([]*model.App, error) {
	rows, err := q(gowk.DB(ctx)).GetAppsByUserId(ctx, pi(int64(userId)))
	if err != nil {
		return nil, err
	}
	apps := make([]*model.App, len(rows))
	for i, row := range rows {
		apps[i] = toModelApp(row)
	}
	return apps, nil
}

func (r *App) GetById(ctx context.Context, id uint64) (*model.App, error) {
	row, err := q(gowk.DB(ctx)).GetAppById(ctx, int32(id))
	if err != nil {
		return nil, err
	}
	return toModelApp(row), nil
}

func (r *App) Delete(ctx context.Context, id uint64) error {
	return q(gowk.DB(ctx)).DeleteApp(ctx, int32(id))
}

func (r *App) GetUserDefault(ctx context.Context, userId uint64) (*model.App, error) {
	row, err := q(gowk.DB(ctx)).GetUserDefaultApp(ctx, idb.GetUserDefaultAppParams{
		UserID: pi(int64(userId)),
		Name:   pt("default"),
	})
	if err != nil {
		return nil, err
	}
	return toModelApp(row), nil
}

func toModelApp(a idb.App) *model.App {
	return &model.App{
		Id:          uint64(a.ID),
		UserId:      uint64(ti(a.UserID)),
		DriverId:    uint64(ti(a.DriverID)),
		Name:        ts(a.Name),
		Dir:         ts(a.Dir),
		Key:         ts(a.Key),
		Secret:      ts(a.Secret),
		Description: ts(a.Description),
		Status:      tiStatus(a.Status),
		Created:     ttz(a.Created),
		Updated:     ttz(a.Updated),
	}
}
