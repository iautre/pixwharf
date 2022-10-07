package model

import (
	"context"
	"errors"

	"github.com/iautre/gowk"
	"github.com/iautre/gowk/conf"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type App struct {
	Key    primitive.ObjectID `json:"key" bson:"_id,omitempty"`
	Name   string             `json:"name" bson:"name"`
	Secret string             `json:"secret" bson:"secret"`
}

func (f *App) Database() string {
	return conf.Mongo.Name
}
func (f *App) Table() string {
	return "app"
}
func (a *App) Collection() *mongo.Collection {
	return gowk.DBs[*mongo.Client]().Database(a.Database()).Collection(a.Table())
}

func NewApp() *App {
	return &App{}
}

func (a *App) CheckAppKey(ctx context.Context, appKey string) (*App, error) {
	if appKey == "" {
		return nil, errors.New("key错误")
	}
	_id, _ := primitive.ObjectIDFromHex(appKey)
	err := a.Collection().FindOne(ctx, bson.M{"_id": _id}).Decode(a)
	if err != nil {
		return nil, err
	}
	if a.Key.Hex() != appKey {
		return nil, errors.New("key错误")
	}
	return a, nil
}
