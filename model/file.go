package model

import (
	"context"
	"fmt"
	"path"
	"strings"

	"github.com/iautre/gowk"
	"github.com/iautre/gowk/conf"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type File struct {
	Id      primitive.ObjectID  `json:"-" bson:"_id,omitempty"`
	Key     string              `json:"key,omitempty" bson:"-"`
	Mime    string              `json:"mime" bson:"mime"`
	Name    string              `json:"name" bson:"name"`
	Ext     string              `json:"ext" bson:"ext"`
	Path    string              `json:"path" bson:"path"`
	Sha256  string              `json:"sha256" bson:"sha256"`
	Size    int64               `json:"size" bson:"size"`
	Process map[string]*Process `json:"process" bson:"process"`
	Created gowk.Time           `json:"created" bson:"created"`
	Deleted gowk.Time           `json:"deleted" bson:"deleted"`
}

type Process struct {
	Size  int64  `json:"size" bson:"size"`
	Path  string `json:"path" bson:"path"`
	Style string `json:"style" bson:"style"`
	Name  string `json:"name" bson:"name"`
}

func NewFile(mime string, name string, size int64, created gowk.Time, appName string) *File {
	key := primitive.NewObjectID().Hex()
	ext := strings.ToLower(path.Ext(name))
	path := fmt.Sprintf("%s/%s/%s/%s%s", appName, created.Format("2006"), created.Format("01"), key, ext)
	return &File{
		Key:     key,
		Mime:    mime,
		Ext:     ext,
		Name:    name,
		Path:    path,
		Size:    size,
		Created: created,
		Process: make(map[string]*Process),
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
	return err
}
func (f *File) AddProcess(ctx context.Context, process *Process) error {
	// _id, err := primitive.ObjectIDFromHex(f.Key)
	// if err != nil {
	// 	return err
	// }
	_id := f.Id
	update := bson.M{"$set": bson.M{fmt.Sprintf("process.%v", process.Name): process}}
	_, err := f.Collection().UpdateByID(ctx, _id, update)
	return err
}
func (f *File) Delete(ctx context.Context) error {
	_id, err := primitive.ObjectIDFromHex(f.Key)
	if err != nil {
		return err
	}
	update := bson.M{"$set": bson.M{"deleted": gowk.Now().Format(gowk.TimeFormart)}}
	_, err = f.Collection().UpdateByID(ctx, _id, update)
	return err
}

func (f *File) GetByKey(ctx context.Context, key string) (*File, error) {
	_id, _ := primitive.ObjectIDFromHex(key)
	err := f.Collection().FindOne(ctx, bson.M{"_id": _id}).Decode(f)
	return f, err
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
	App     *App   `json:"-" form:"-" bson:"-"`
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
	return err
}
func (f *Outside) Collection() *mongo.Collection {
	return gowk.DBs[*mongo.Client]().Database(f.Database()).Collection(f.Table())
}
