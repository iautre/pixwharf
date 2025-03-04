package gorm

import (
	"context"

	"github.com/iautre/gowk"
	"github.com/iautre/imgcloud/internal/pkg/model"
)

type User struct{}

func (r *User) Save(ctx context.Context, m *model.User) error {
	return gowk.DB(ctx).Save(m).Error
}
func (r *User) GetByKey(ctx context.Context, key string) (*model.User, error) {
	var d model.User
	tx := gowk.DB(ctx).Where("key = ?", key).First(&d)
	return &d, tx.Error
}
func (r *User) GetById(ctx context.Context, id uint64) (*model.User, error) {
	var d model.User
	tx := gowk.DB(ctx).First(&d, id)
	return &d, tx.Error
}
func (r *User) GetByToken(ctx context.Context, token string) (*model.User, error) {
	var d model.User
	tx := gowk.DB(ctx).Where("token = ?", token).First(&d)
	return &d, tx.Error
}
func (r *User) GetByPhone(ctx context.Context, phone string) (*model.User, error) {
	var d model.User
	tx := gowk.DB(ctx).Where("phone = ?", phone).First(&d)
	return &d, tx.Error
}
func (r *User) UpdateToken(ctx context.Context, userId uint64, token string) error {
	tx := gowk.DB(ctx).Model(&model.User{}).Where("id = ?", userId).Updates(map[string]interface{}{"token": token, "last_login": gowk.Now()})
	return tx.Error
}
