package model

import (
	"context"
	"errors"

	"github.com/iautre/gowk"
	"github.com/iautre/gowk/conf"
	"github.com/iautre/imgcloud/internal/pkg/constant"
	"github.com/iautre/imgcloud/internal/pkg/types"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type User struct {
	Id        primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	Phone     string             `json:"phone" bson:"phone"`
	Email     string             `json:"email" bson:"email"`
	Nickname  string             `json:"Nickname" bson:"Nickname"`
	Apps      []*App             `json:"-" bson:"-"`
	Group     string             `json:"group" bson:"group"`
	Status    types.Status       `json:"status" bson:"status"`
	Created   gowk.Time          `json:"created" bson:"created"`
	Updated   gowk.Time          `json:"updated" bson:"updated"`
	Token     string             `json:"token" bson:"token"`
	LastLogin gowk.Time          `json:"lastLogin" bson:"lastLogin"`
}

func (u *User) Database() string {
	return conf.Mongo.Name
}
func (u *User) Table() string {
	return "user"
}
func (u *User) Collection() *mongo.Collection {
	return gowk.DBs[*mongo.Client]().Database(u.Database()).Collection(u.Table())
}

func NewUser(phone, email, nickname string) *User {
	return &User{
		Id:       primitive.NewObjectID(),
		Phone:    phone,
		Email:    email,
		Nickname: nickname,
		Group:    constant.USER_GROUP_DEFAULT,
		Status:   constant.ENABLE,
		Created:  gowk.Now(),
		Updated:  gowk.Now(),
	}
}
func (u *User) Add(ctx context.Context) error {
	//先检查有没有
	cursor, err := u.Collection().Find(ctx, bson.M{"phone": u.Phone})
	if err != nil {
		return err
	}
	if cursor.Next(ctx) {
		return errors.New("已存在")
	}
	//插入
	_, err = u.Collection().InsertOne(ctx, u)
	return err

}
func (m *User) GetById(ctx context.Context, id string) (*User, error) {
	_id, _ := primitive.ObjectIDFromHex(id)
	err := m.Collection().FindOne(ctx, bson.M{"_id": _id}).Decode(m)
	return m, err
}
func (m *User) GetByToken(ctx context.Context, token string) (*User, error) {
	err := m.Collection().FindOne(ctx, bson.M{"token": token}).Decode(m)
	return m, err
}
func (m *User) GetByPhone(ctx context.Context, phone string) (*User, error) {
	err := m.Collection().FindOne(ctx, bson.M{"phone": phone}).Decode(m)
	return m, err
}

func (m *User) UpdateById(ctx context.Context, token string) error {
	update := bson.M{"$set": bson.M{"lastLogin": gowk.Now().Format(gowk.TimeFormart), "token": token}}
	_, err := m.Collection().UpdateByID(ctx, m.Id, update)
	return err
}

type TokenInfo struct {
	Token string
}
