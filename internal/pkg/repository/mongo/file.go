package mongo

import (
	"context"

	"github.com/iautre/gowk"
	"github.com/iautre/gowk/conf"
	"github.com/iautre/imgcloud/internal/pkg/model"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type File struct {
}

func (r *File) Database() string {
	return conf.DB("mongo").Name
}
func (r *File) Collection() *mongo.Collection {
	var m model.File
	return gowk.DBs[*mongo.Client]().Database(r.Database()).Collection(m.TableName())
}

func (r *File) Save(ctx context.Context, file *model.File) error {
	return nil
}
func (r *File) GetByKey(ctx context.Context, key string) (*model.File, error) {
	_id, _ := primitive.ObjectIDFromHex(key)
	var m model.File
	err := r.Collection().FindOne(ctx, bson.M{"_id": _id}).Decode(&m)
	return &m, err
}
func (r *File) All(ctx context.Context) ([]*model.File, error) {
	cursor, err := r.Collection().Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	var res []*model.File
	err = cursor.All(ctx, &res)
	return res, err
}
