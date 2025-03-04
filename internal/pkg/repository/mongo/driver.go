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

type Driver struct{}

func (r *Driver) Database() string {
	return conf.DB().Name
}
func (r *Driver) Collection(ctx context.Context) *mongo.Collection {
	var m model.Driver
	return gowk.Db[*mongo.Client](ctx).Database(r.Database()).Collection(m.TableName())
}
func (r *Driver) Save(ctx context.Context, m *model.Driver) error {
	//先检查有没有
	cursor, err := r.Collection(ctx).Find(ctx, bson.M{"userId": m.UserId, "bucket": m.Bucket})
	if err != nil {
		return err
	}
	if cursor.Next(ctx) {
		return errors.New("已存在")
	}
	//插入
	_, err = r.Collection(ctx).InsertOne(ctx, m)
	return err
}

func (r *Driver) GetByKey(ctx context.Context, key string) (*model.Driver, error) {
	_id, _ := primitive.ObjectIDFromHex(key)
	var m model.Driver
	err := r.Collection(ctx).FindOne(ctx, bson.M{"_id": _id}).Decode(&m)
	return &m, err
}

func (r *Driver) GetById(ctx context.Context, id uint64) (*model.Driver, error) {

	return nil, nil
}
