package gorm

import (
	"context"

	"github.com/iautre/gowk"
	"github.com/iautre/imgcloud/internal/pkg/model"
)

type Driver struct{}

func (r *Driver) Save(ctx context.Context, m *model.Driver) error {
	role := m.AssumeRole
	tx := gowk.DB().Save(role)
	if tx.Error != nil {
		return tx.Error
	}
	m.AssumeRoleId = role.Id
	tx = gowk.DB().Save(m)
	return tx.Error
}

func (r *Driver) GetByKey(ctx context.Context, key string) (*model.Driver, error) {
	var d model.Driver
	tx := gowk.DB().Where("key = ?", key).First(&d)
	if tx.Error != nil {
		return nil, tx.Error
	}
	var ar model.AssumeRole
	tx = gowk.DB().First(&ar, d.AssumeRoleId)
	if tx.Error != nil {
		return nil, tx.Error
	}
	d.AssumeRole = &ar
	return &d, tx.Error
}

func (r *Driver) GetById(ctx context.Context, id int64) (*model.Driver, error) {
	var d model.Driver
	tx := gowk.DB().First(&d, id)
	if tx.Error != nil {
		return nil, tx.Error
	}
	var ar model.AssumeRole
	tx = gowk.DB().First(&ar, d.AssumeRoleId)
	if tx.Error != nil {
		return nil, tx.Error
	}
	d.AssumeRole = &ar
	return &d, tx.Error
}
