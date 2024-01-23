package model

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/iautre/gowk"
	"github.com/iautre/gowk/conf"
	"github.com/iautre/imgcloud/internal/pkg/constant"
)

type File struct {
	Id       int64               `json:"id"`
	Key      string              `json:"key,omitempty"`
	Mime     string              `json:"mime"`
	Name     string              `json:"name" `
	Ext      string              `json:"ext"`
	Path     string              `json:"path"`
	Dir      string              `json:"dir"`
	Width    int                 `json:"width"`
	Height   int                 `json:"height"`
	Md5      string              `json:"md5" `
	Sha256   string              `json:"sha256"`
	Size     int64               `json:"size"`
	Process  map[string]*Process `json:"process" gorm:"-"` // type:Process
	UserId   int64               `json:"userId"`
	AppId    int64               `json:"appId"`
	DriverId int64               `json:"driverId"`
	Used     []*Biz              `json:"used" gorm:"-"`
	Created  *gowk.Time          `json:"created"`
	Deleted  *gowk.Time          `json:"deleted"`
	Remark   string              `json:"remark"`
}

func (f *File) TableName() string {
	return "file"
}

type Biz struct {
	Id     int64  `json:"-"`
	FileId int64  `json:"-"`
	Name   string `json:"bizName"`
	Key    string `json:"bizKey"`
}

func (f *Biz) TableName() string {
	return "file_biz"
}

type Process struct {
	Id      int64      `json:"-"`
	FileId  int64      `json:"-" `
	Type    string     `json:"type"`
	Size    int64      `json:"size"`
	Name    string     `json:"name"`
	Path    string     `json:"path"`
	Mime    string     `json:"mime"`
	Status  string     `json:"status"`
	Created *gowk.Time `json:"created"`
	Updated *gowk.Time `json:"updated"`
}

func (f *Process) TableName() string {
	return "file_process"
}

func NewProcess(processType string, file *File) *Process {
	pt := allProcessTypes[processType]
	target := strings.TrimSuffix(strings.TrimPrefix(file.Path, file.Dir), file.Ext)
	target = fmt.Sprintf("%s%s", target, pt.Ext)
	target = filepath.Join(pt.Name, target)
	return &Process{
		FileId:  file.Id,
		Path:    target,
		Name:    pt.Name,
		Mime:    pt.Mime,
		Status:  constant.PROCESS_STATUS_START,
		Created: gowk.Now(),
		Updated: gowk.Now(),
	}

}

type ProcessType struct {
	Type string `json:"type"`
	Name string `json:"name"`
	Mime string `json:"mime"`
	Ext  string
}

var allProcessTypes = map[string]*ProcessType{
	"1": {Type: "1", Name: "webp", Mime: "image/webp", Ext: ".webp"},
}

type FileInfo struct {
	Size int64  `json:"size"`
	Mime string `json:"mime"`
	Md5  string `json:"md5"`
}

func NewFile(userId, appId, driverId int64, dir, fileName string, md5 string, mime string, size int64, bizName, bizKey string) *File {
	//文件保存路径不包括驱动和应用的路径
	created := gowk.Now()
	name := string(fileName)
	ext := strings.ToLower(filepath.Ext(name))
	path := filepath.Join(dir, created.Format("2006"), created.Format("01"))
	return &File{
		Ext:      ext,
		Key:      md5,
		Name:     fileName,
		Dir:      dir,
		Path:     fmt.Sprintf("%s/%s%s", path, md5, ext),
		Mime:     mime,
		Size:     size,
		UserId:   userId,
		AppId:    appId,
		DriverId: driverId,
		Md5:      md5,
		Created:  created,
		Process:  make(map[string]*Process),
		Used:     []*Biz{{Name: bizName, Key: bizKey}},
	}
}

func (f *File) Database() string {
	return conf.DB("imgcloud").Name
}

func (f *File) GetKey() string {
	return f.Key
}
