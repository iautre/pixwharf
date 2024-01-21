package gorm

import (
	"context"

	"github.com/iautre/gowk"
	"github.com/iautre/imgcloud/internal/pkg/model"
)

type User struct{}

func (r *User) Save(ctx context.Context, m *model.User) error {
	return nil

}
func (r *User) GetByKey(ctx context.Context, key string) (*model.User, error) {
	var d model.User
	tx := gowk.DB().Where("key = ?", key).First(&d)
	return &d, tx.Error
}
func (r *User) GetById(ctx context.Context, id int64) (*model.User, error) {
	var d model.User
	tx := gowk.DB().First(&d, id)
	return &d, tx.Error
}
func (r *User) GetByToken(ctx context.Context, token string) (*model.User, error) {
	var d model.User
	tx := gowk.DB().Where("token = ?", token).First(&d)
	return &d, tx.Error
}
func (r *User) GetByPhone(ctx context.Context, phone string) (*model.User, error) {
	var d model.User
	tx := gowk.DB().Where("phone = ?", phone).First(&d)
	return &d, tx.Error
}
func (r *User) UpdateToken(ctx context.Context, userId int64, token string) error {
	tx := gowk.DB().Where("id = ?", userId).Update("token = ?", token)
	return tx.Error
}
