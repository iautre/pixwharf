package model

import (
	"context"
	"fmt"
	"path"
	"strings"
	"time"

	"github.com/iautre/gowk"
	"github.com/iautre/gowk/conf"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type File struct {
	Id      primitive.ObjectID `json:"-" bson:"_id,omitempty"`
	Key     string             `json:"key,omitempty" bson:"-"`
	Type    string             `json:"type" bson:"type"`
	Name    string             `json:"name" bson:"name"`
	Ext     string             `json:"ext" bson:"ext"`
	Path    string             `json:"path" bson:"path"`
	Md5     string             `json:"md5" bson:"md5"`
	Sha256  string             `json:"sha256" bson:"sha256"`
	Size    int64              `json:"size" bson:"size"`
	Width   uint               `json:"width" bson:"width"`
	Height  uint               `json:"height" bson:"height"`
	Time    gowk.Time          `json:"time" bson:"time"`
	Deleted gowk.Time          `json:"deleted" bson:"deleted"`
}

func NewFile(types string, name string, size int64) *File {
	key := primitive.NewObjectID().Hex()
	ext := strings.ToLower(path.Ext(name))
	times := time.Now()
	path := fmt.Sprintf("uploads/%d/%d/%s%s", times.Year(), int(times.Month()), key, ext)
	return &File{
		Key:  key,
		Type: types,
		Ext:  ext,
		Name: name,
		Path: path,
		Size: size,
		Time: gowk.Now(),
	}
}

func (f *File) Database() string {
	return conf.Mongo.Name
}
func (f *File) Table() string {
	return "file"
}
func (f *File) Add(ctx context.Context) error {
	_id, err := primitive.ObjectIDFromHex(f.Key)
	if err != nil {
		_id = primitive.NewObjectID()
	}
	f.Id = _id
	_, err = f.Collection().InsertOne(ctx, f)
	if err != nil {
		return err
	}
	return nil
}
func (f *File) Delete(ctx context.Context) error {
	_id, err := primitive.ObjectIDFromHex(f.Key)
	if err != nil {
		return err
	}
	update := bson.M{"$set": bson.M{"deleted": gowk.Now().Format(gowk.TimeFormart)}}
	_, err = f.Collection().UpdateByID(ctx, _id, update)
	if err != nil {
		return err
	}
	return nil
}

func (f *File) GetByKey(ctx context.Context, key string) (*File, error) {
	_id, _ := primitive.ObjectIDFromHex(key)
	err := f.Collection().FindOne(ctx, bson.M{"_id": _id}).Decode(f)
	if err != nil {
		return nil, err
	}
	return f, nil
}
func (f *File) Collection() *mongo.Collection {
	return gowk.DBs[*mongo.Client]().Database(f.Database()).Collection(f.Table())
}

type Outside struct {
	FileKey string `json:"-" form:"-" bson:"fileKey"`
	AppKey  string `json:"-" form:"-" bson:"appKey"`
	BizName string `json:"bizName" form:"bizName" bson:"bizName"`
	BizKey  string `json:"bizKey" form:"bizKey" bson:"bizKey"`
	Info    string `json:"info" form:"info" bson:"info"`
}

func (f *Outside) Database() string {
	return conf.Mongo.Name
}
func (f *Outside) Table() string {
	return "outside"
}

func NewOutside(fileKey, appKey, bizName, bizKey string) *Outside {
	return &Outside{
		FileKey: fileKey,
		AppKey:  appKey,
		BizName: bizName,
		BizKey:  bizKey,
	}
}

func (f *Outside) Add(ctx context.Context) error {
	_, err := f.Collection().InsertOne(ctx, f)
	if err != err {
		return err
	}
	return nil
}
func (f *Outside) Collection() *mongo.Collection {
	return gowk.DBs[*mongo.Client]().Database(f.Database()).Collection(f.Table())
}
