package model

import (
	"github.com/iautre/gowk"
	"github.com/iautre/imgcloud/internal/pkg/constant"
	"github.com/iautre/imgcloud/internal/pkg/types"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type User struct {
	_id       primitive.ObjectID `json:"-" bson:"_id,omitempty" gorm:"-"`
	Id        int64              `json:"id" bson:"-" gorm:"id"`
	Phone     string             `json:"phone" bson:"phone" gorm:"phone"`
	Email     string             `json:"email" bson:"email" gorm:"email"`
	Nickname  string             `json:"Nickname" bson:"Nickname" gorm:"nick_name"`
	Apps      []*App             `json:"-" bson:"-" gorm:"-"`
	Group     string             `json:"group" bson:"group" gorm:"group"`
	Status    types.Status       `json:"status" bson:"status" gorm:"status"`
	Created   *gowk.Time         `json:"created" bson:"created" gorm:"created"`
	Updated   *gowk.Time         `json:"updated" bson:"updated" gorm:"updated"`
	Token     string             `json:"token" bson:"token" gorm:"token"`
	LastLogin *gowk.Time         `json:"lastLogin" bson:"lastLogin" gorm:"last_login"`
}

func (u *User) TableName() string {
	return "user"
}

func NewUser(phone, email, nickname string) *User {
	return &User{
		_id:      primitive.NewObjectID(),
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
