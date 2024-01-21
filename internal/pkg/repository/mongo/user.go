package mongo

import (
	"context"
	"errors"

	"github.com/iautre/gowk"
	"github.com/iautre/gowk/conf"
	"github.com/iautre/imgcloud/internal/pkg/model"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type User struct{}

func (r *User) Database() string {
	return conf.DB("mongo").Name
}
func (r *User) Collection() *mongo.Collection {
	var m model.User
	return gowk.DBs[*mongo.Client]().Database(r.Database()).Collection(m.TableName())
}

func (r *User) Save(ctx context.Context, m *model.User) error {
	//先检查有没有
	cursor, err := r.Collection().Find(ctx, bson.M{"phone": m.Phone})
	if err != nil {
		return err
	}
	if cursor.Next(ctx) {
		return errors.New("已存在")
	}
	//插入
	_, err = r.Collection().InsertOne(ctx, m)
	return err

}
func (r *User) GetByKey(ctx context.Context, key string) (*model.User, error) {
	_id, _ := primitive.ObjectIDFromHex(key)
	var m model.User
	err := r.Collection().FindOne(ctx, bson.M{"_id": _id}).Decode(&m)
	return &m, err
}
func (r *User) GetById(ctx context.Context, id int64) (*model.User, error) {
	return nil, nil
}
func (r *User) GetByToken(ctx context.Context, token string) (*model.User, error) {
	var m model.User
	err := r.Collection().FindOne(ctx, bson.M{"token": token}).Decode(&m)
	return &m, err
}
func (r *User) GetByPhone(ctx context.Context, phone string) (*model.User, error) {
	var m model.User
	err := r.Collection().FindOne(ctx, bson.M{"phone": phone}).Decode(&m)
	return &m, err
}
func (r *User) UpdateToken(ctx context.Context, userId int64, token string) error {
	return nil
}
