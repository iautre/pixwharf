package model

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/iautre/gowk"
	"github.com/iautre/gowk/conf"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type File struct {
	Mid       primitive.ObjectID  `json:"-" bson:"_id,omitempty" gorm:"-"`
	Id        int64               `json:"id" bson:"-" gorm:"id"`
	Key       string              `json:"key,omitempty" bson:"-" gorm:"key"`
	Mime      string              `json:"mime" bson:"mime" gorm:"mime"`
	Name      string              `json:"name" bson:"name" gorm:"name"`
	Ext       string              `json:"ext" bson:"ext" gorm:"ext"`
	Path      string              `json:"path" bson:"path" gorm:"path"`
	Dir       string              `json:"dir" bson:"dir" gorm:"dir"`
	Width     int                 `json:"width" bson:"width" gorm:"width"`
	Height    int                 `json:"height" bson:"height" gorm:"height"`
	MD5       string              `json:"md5" bson:"md5" gorm:"md5"`
	Sha256    string              `json:"sha256" bson:"sha256" gorm:"sha256"`
	Size      int64               `json:"size" bson:"size" gorm:"size"`
	Process   map[string]*Process `json:"process" bson:"process" gorm:"-"` // type:Process
	UserId1   string              `json:"-" bson:"userId" gorm:"user_id1"`
	AppId1    string              `json:"-" bson:"appId" gorm:"app_id1"`
	DriverId1 string              `json:"-" bson:"driverId" gorm:"driver_id1"`
	UserId    int64               `json:"userId" bson:"-" gorm:"user_id"`
	AppId     int64               `json:"appId" bson:"-" gorm:"app_id"`
	DriverId  int64               `json:"driverId" bson:"-" gorm:"driver_id"`
	Used      []*Biz              `json:"used" bson:"used" gorm:"-"`
	Created   *gowk.Time          `json:"created" bson:"created" gorm:"created"`
	Deleted   *gowk.Time          `json:"deleted" bson:"deleted" gorm:"deleted"`
	Remark    string              `json:"remark" bson:"remark" gorm:"remark"`
}

func (f *File) TableName() string {
	return "file"
}

type Biz struct {
	Id     int64  `json:"-" bson:"-" gorm:"id"`
	FileId int64  `json:"-" bson:"-" gorm:"file_id"`
	Name   string `json:"bizName" bson:"name" gorm:"name"`
	Key    string `json:"bizKey" bson:"key" gorm:"key"`
}

func (f *Biz) TableName() string {
	return "file_biz"
}

type Process struct {
	Id     int64  `json:"-" bson:"-" gorm:"id"`
	FileId int64  `json:"-" bson:"-" gorm:"file_id"`
	Type   string `json:"type" bson:"-" gorm:"type"`
	Size   int64  `json:"size" bson:"size" gorm:"size"`
	Path   string `json:"path" bson:"path" gorm:"path"`
	Mime   string `json:"mime" bson:"mime" gorm:"mime"`
	Status string `json:"status" bson:"status" gorm:"status"`
}

func (f *Process) TableName() string {
	return "file_process"
}

type ProcessType struct {
	Type string `json:"type" bson:"type" gorm:"type"`
	Name string `json:"name" bson:"name" gorm:"name"`
	Mime string `json:"mime" bson:"mime" gorm:"mime"`
}

type FileInfo struct {
	Size int64  `json:"size" bson:"size"`
	Mime string `json:"mime" bson:"mime"`
}

func NewFile(userId, appId, driverId int64, dir, fileName string, md5 string, size int64, bizName, bizKey string) *File {
	created := gowk.Now()
	name := string(fileName)
	ext := strings.ToLower(filepath.Ext(name))
	path := filepath.Join(dir, created.Format("2006"), created.Format("01"))
	return &File{
		Ext:      ext,
		Name:     fileName,
		Dir:      dir,
		Path:     fmt.Sprintf("%s/%s%s", path, md5, ext),
		Size:     size,
		UserId:   userId,
		AppId:    appId,
		DriverId: driverId,
		MD5:      md5,
		Created:  created,
		Process:  make(map[string]*Process),
		Used:     []*Biz{{Name: bizName, Key: bizKey}},
	}
}

func (f *File) Database() string {
	return conf.DB("imgcloud").Name
}

func (f *File) GetKey() string {
	return f.Mid.Hex()
}
