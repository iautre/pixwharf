package gorm

import (
	"context"

	"github.com/iautre/gowk"
	"github.com/iautre/imgcloud/internal/pkg/model"
)

type Driver struct{}

func (r *Driver) Save(ctx context.Context, m *model.Driver) error {
	tx := gowk.DB().Save(m)
	return tx.Error
}

func (r *Driver) GetByKey(ctx context.Context, key string) (*model.Driver, error) {
	var d model.Driver
	tx := gowk.DB().Where("key = ?", key).First(&d)
	return &d, tx.Error
}

func (r *Driver) GetById(ctx context.Context, id int64) (*model.Driver, error) {
	var d model.Driver
	tx := gowk.DB().First(&d, id)
	return &d, tx.Error
}
