package mongo

import (
	"context"
	"errors"

	"github.com/iautre/gowk"
	"github.com/iautre/gowk/conf"
	"github.com/iautre/imgcloud/internal/pkg/constant"
	"github.com/iautre/imgcloud/internal/pkg/model"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type App struct{}

func (r *App) Database() string {
	return conf.DB().Name
}
func (r *App) Collection(ctx context.Context) *mongo.Collection {
	var m model.App
	return gowk.Db[*mongo.Client](ctx).Database(r.Database()).Collection(m.TableName())
}
func (r *App) Save(ctx context.Context, m *model.App) error {
	//先检查有没有
	cursor, err := r.Collection(ctx).Find(ctx, bson.M{"userId": m.UserId, "name": m.Name})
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
func (r *App) GetByKey(ctx context.Context, key string) (*model.App, error) {
	_id, _ := primitive.ObjectIDFromHex(key)
	var m model.App
	err := r.Collection(ctx).FindOne(ctx, bson.M{"_id": _id}).Decode(&m)
	return &m, err
}
func (r *App) GetByUserId(ctx context.Context, userId uint64) ([]*model.App, error) {
	cursor, err := r.Collection(ctx).Find(ctx, bson.M{"userId": userId})
	if err != nil {
		return nil, err
	}
	var apps []*model.App
	err = cursor.All(ctx, apps)
	if err != nil {
		return nil, err
	}
	return apps, err
}
func (r *App) GetUserDefault(ctx context.Context, userId uint64) (*model.App, error) {
	var m model.App
	err := r.Collection(ctx).FindOne(ctx, bson.M{"userId": userId, "name": constant.DEFAULT_APP_NAME}).Decode(&m)
	return &m, err
}
