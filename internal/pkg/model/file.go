package model

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/iautre/gowk"
	"github.com/iautre/gowk/conf"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type File struct {
	Id       primitive.ObjectID  `json:"-" bson:"_id,omitempty"`
	Key      string              `json:"key,omitempty" bson:"-"`
	Mime     string              `json:"mime" bson:"mime"`
	Name     string              `json:"name" bson:"name"`
	Ext      string              `json:"ext" bson:"ext"`
	Path     string              `json:"path" bson:"path"`
	Dir      string              `json:"dir" bson:"dir"`
	Width    int                 `json:"width" bson:"width"`
	Height   int                 `json:"height" bson:"height"`
	Sha256   string              `json:"sha256" bson:"sha256"`
	Size     int64               `json:"size" bson:"size"`
	Process  map[string]*Process `json:"process" bson:"process"`
	UserId   string              `json:"userId" bson:"userId"`
	AppId    string              `json:"appId" bson:"appId"`
	DriverId string              `json:"driverId" bson:"driverId"`
	Used     []*Biz              `json:"used" bson:"used"`
	Created  gowk.Time           `json:"created" bson:"created"`
	Deleted  gowk.Time           `json:"deleted" bson:"deleted"`
	Remark   string              `json:"remark" bson:"remark"`
}
type Biz struct {
	Name string `json:"bizName" bson:"name"`
	Key  string `json:"bizKey" bson:"key"`
}

type Process struct {
	Size   int64  `json:"size" bson:"size"`
	Path   string `json:"path" bson:"path"`
	Style  string `json:"style" bson:"style"`
	Name   string `json:"name" bson:"name"`
	Status string `json:"status" bson:"status"`
}

type FileInfo struct {
	Size int64  `json:"size" bson:"size"`
	Mime string `json:"mime" bson:"mime"`
}

func NewFile(userId, appId, driverId, dir, fileName string, size int64, bizName, bizKey string) *File {
	created := gowk.Now()
	_id := primitive.NewObjectID()
	key := _id.Hex()
	name := string(fileName)
	ext := strings.ToLower(filepath.Ext(name))
	path := filepath.Join(dir, created.Format("2006"), created.Format("01"))
	return &File{
		Id:       _id,
		Ext:      ext,
		Name:     fileName,
		Dir:      dir,
		Path:     fmt.Sprintf("%s/%s%s", path, key, ext),
		Size:     size,
		UserId:   userId,
		AppId:    appId,
		DriverId: driverId,
		Created:  created,
		Process:  make(map[string]*Process),
		Used:     []*Biz{{Name: bizName, Key: bizKey}},
	}
}

func (f *File) Database() string {
	return conf.Mongo.Name
}
func (f *File) Table() string {
	return "file"
}
func (f *File) GetKey() string {
	return f.Id.Hex()
}
func (f *File) Add(ctx context.Context) error {
	_, err := f.Collection().InsertOne(ctx, f)
	return err
}
func (f *File) AddProcess(ctx context.Context, process *Process) error {
	_id := f.Id
	update := bson.M{"$set": bson.M{fmt.Sprintf("process.%v", process.Name): process}}
	_, err := f.Collection().UpdateByID(ctx, _id, update)
	return err
}
func (f *File) UpdateProcess(ctx context.Context, process *Process) error {
	_id := f.Id
	update := bson.M{
		"$set": bson.M{
			fmt.Sprintf("process.%v.size", process.Name):   process.Size,
			fmt.Sprintf("process.%v.status", process.Name): process.Status,
		},
	}
	_, err := f.Collection().UpdateByID(ctx, _id, update)
	return err
}
func (f *File) StartProcess(ctx context.Context, process *Process) error {
	// _id, err := primitive.ObjectIDFromHex(f.Key)
	// if err != nil {
	// 	return err
	// }
	_id := f.Id
	update := bson.M{"$set": bson.M{fmt.Sprintf("process.%v", process.Name): process}}
	_, err := f.Collection().UpdateByID(ctx, _id, update)
	return err
}
func (f *File) Delete(ctx context.Context, key string) error {
	_id, err := primitive.ObjectIDFromHex(key)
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
