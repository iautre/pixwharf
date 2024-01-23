package model

import (
	"github.com/iautre/gowk"
	"github.com/iautre/imgcloud/internal/pkg/constant"
	"github.com/iautre/imgcloud/internal/pkg/types"
)

type User struct {
	Id        int64        `json:"id"`
	Phone     string       `json:"phone"`
	Email     string       `json:"email"`
	Nickname  string       `json:"nickname"`
	Apps      []*App       `json:"-"`
	Group     string       `json:"group"`
	Status    types.Status `json:"status"`
	Created   *gowk.Time   `json:"created"`
	Updated   *gowk.Time   `json:"updated"`
	Token     string       `json:"token"`
	LastLogin *gowk.Time   `json:"lastLogin"`
}

func (u *User) TableName() string {
	return "user"
}

func NewUser(phone, email, nickname string) *User {
	return &User{
		Phone:    phone,
		Email:    email,
		Nickname: nickname,
		Group:    constant.USER_GROUP_DEFAULT,
		Status:   constant.ENABLE,
		Created:  gowk.Now(),
		Updated:  gowk.Now(),
	}
}

type TokenInfo struct {
	Token string
}
