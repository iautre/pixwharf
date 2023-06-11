package model

import (
	"context"
	"errors"

	"github.com/iautre/imgcloud/internal/pkg/constant"
	"github.com/iautre/imgcloud/internal/pkg/types"

	"github.com/iautre/gowk"
	"github.com/iautre/gowk/conf"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type App struct {
	Id          primitive.ObjectID `json:"key" bson:"_id,omitempty"`
	UserId      string             `json:"-" bson:"userId"`
	DriverId    string             `json:"-" bson:"driverId"`
	Driver      *Driver            `json:"dirver" bson:"-"`
	Name        string             `json:"name" bson:"name"` //用户默认应用名default
	Dir         string             `json:"dir" bson:"dir"`
	Secret      string             `json:"secret" bson:"secret"`
	Description string             `json:"description" bson:"description"`
	Status      types.Status       `json:"status" bson:"status"`
	Created     gowk.Time          `json:"created" bson:"created"`
	Updated     gowk.Time          `json:"updated" bson:"updated"`
}

func (a *App) Database() string {
	return conf.Mongo.Name
}
func (a *App) Table() string {
	return "app"
}
func (a *App) Collection() *mongo.Collection {
	return gowk.DBs[*mongo.Client]().Database(a.Database()).Collection(a.Table())
}

func NewApp(userId, name, dir, description string) *App {
	return &App{
		Id:          primitive.NewObjectID(),
		UserId:      userId,
		Name:        name,
		Dir:         dir,
		Secret:      gowk.UUID(),
		Description: description,
		Status:      constant.ENABLE,
		Created:     gowk.Now(),
		Updated:     gowk.Now(),
	}
}
func (a *App) Add(ctx context.Context) error {
	//先检查有没有
	cursor, err := a.Collection().Find(ctx, bson.M{"userId": a.UserId, "name": a.Name})
	if err != nil {
		return err
	}
	if cursor.Next(ctx) {
		return errors.New("已存在")
	}
	//插入
	_, err = a.Collection().InsertOne(ctx, a)
	return err
}
func (a *App) GetByKey(ctx context.Context, key string) (*App, error) {
	_id, _ := primitive.ObjectIDFromHex(key)
	err := a.Collection().FindOne(ctx, bson.M{"_id": _id}).Decode(a)
	return a, err
}
func (a *App) GetByUserId(ctx context.Context, userId string) ([]*App, error) {
	cursor, err := a.Collection().Find(ctx, bson.M{"userId": userId})
	if err != nil {
		return nil, err
	}
	var apps []*App
	err = cursor.All(ctx, apps)
	if err != nil {
		return nil, err
	}
	return apps, err
}
func (a *App) GetUserDefault(ctx context.Context, userId string) (*App, error) {
	err := a.Collection().FindOne(ctx, bson.M{"userId": userId, "name": constant.DEFAULT_APP_NAME}).Decode(a)
	return a, err
}
