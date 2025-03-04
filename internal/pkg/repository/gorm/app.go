package gorm

import (
	"context"

	"github.com/iautre/gowk"
	"github.com/iautre/imgcloud/internal/pkg/model"
)

type App struct{}

func (r *App) Save(ctx context.Context, m *model.App) error {
	tx := gowk.DB(ctx).Save(m)
	return tx.Error
}
func (r *App) GetByKey(ctx context.Context, key string) (*model.App, error) {
	var d model.App
	tx := gowk.DB(ctx).Where("key = ?", key).First(&d)
	return &d, tx.Error
}
func (r *App) GetByUserId(ctx context.Context, userId uint64) ([]*model.App, error) {
	var d []*model.App
	tx := gowk.DB(ctx).Where("user_id = ?", userId).Find(&d)
	return d, tx.Error
}
func (r *App) GetUserDefault(ctx context.Context, userId uint64) (*model.App, error) {
	var d model.App
	tx := gowk.DB(ctx).Where("name = 'default' and user_id = ?", userId).First(&d)
	return &d, tx.Error
}
