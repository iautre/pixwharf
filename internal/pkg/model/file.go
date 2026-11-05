package model

import (
	"fmt"
	"path"
	"strings"

	"github.com/iautre/gowk"
	"github.com/iautre/pixwharf/internal/pkg/constant"
)

// ExifMeta 存储从图片提取的 EXIF 元数据
type ExifMeta struct {
	// 相机信息
	Make        string `json:"make,omitempty"`
	Model       string `json:"model,omitempty"`
	LensModel   string `json:"lensModel,omitempty"`
	Software    string `json:"software,omitempty"`
	// 拍摄参数
	FNumber      string `json:"fNumber,omitempty"`      // 光圈，如 f/2.8
	ExposureTime string `json:"exposureTime,omitempty"` // 快门，如 1/250
	ISO          int    `json:"iso,omitempty"`
	FocalLength  string `json:"focalLength,omitempty"`  // 焦距，如 50mm
	// 图片信息
	Width     int    `json:"width,omitempty"`
	Height    int    `json:"height,omitempty"`
	DateTaken string `json:"dateTaken,omitempty"`
	// 位置
	Latitude  float64 `json:"latitude,omitempty"`
	Longitude float64 `json:"longitude,omitempty"`
	Altitude  float64 `json:"altitude,omitempty"`
}

type File struct {
	Id       uint64              `json:"id"`
	Key      string              `json:"key"`
	Mime     string              `json:"mime"`
	Name     string              `json:"name"`
	Ext      string              `json:"ext"`
	Path     string              `json:"path"`
	Dir      string              `json:"dir"`
	Width    int                 `json:"width"`
	Height   int                 `json:"height"`
	Md5      string              `json:"md5"`
	Sha256   string              `json:"sha256"`
	Size     int64               `json:"size"`
	Process  map[string]*Process `json:"process"`
	UserId   uint64              `json:"userId"`
	AppId    uint64              `json:"appId"`
	DriverId uint64              `json:"driverId"`
	Used     []*Biz              `json:"used"`
	Created  *gowk.Time          `json:"created"`
	Deleted  *gowk.Time          `json:"deleted,omitempty"`
	Remark   string              `json:"remark"`
	Tags     []string            `json:"tags"`
	Meta     *ExifMeta           `json:"meta,omitempty"`
}

func (f *File) TableName() string {
	return "file"
}

type Biz struct {
	Id     uint64 `json:"-"`
	FileId uint64 `json:"-"`
	Name   string `json:"bizName"`
	Key    string `json:"bizKey"`
}

func (f *Biz) TableName() string {
	return "file_biz"
}

type Process struct {
	Id      uint64     `json:"-"`
	FileId  uint64     `json:"-" `
	Type    string     `json:"type"`
	Size    int64      `json:"size"`
	Name    string     `json:"name"`
	Dir     string     `json:"dir"`
	Path    string     `json:"path"`
	Mime    string     `json:"mime"`
	Status  string     `json:"status"`
	Created *gowk.Time `json:"created"`
	Updated *gowk.Time `json:"updated"`
}

func (f *Process) TableName() string {
	return "file_process"
}

func NewProcess(processType string, file *File, old *Process) *Process {
	pt := allProcessTypes[processType]
	dir := path.Join(file.Dir, pt.Name)
	target := strings.TrimSuffix(strings.TrimPrefix(file.Path, file.Dir), file.Ext)
	target = path.Join(dir, fmt.Sprintf("%s%s", target, pt.Ext))
	process := &Process{
		FileId:  file.Id,
		Path:    target,
		Type:    processType,
		Name:    pt.Name,
		Mime:    pt.Mime,
		Status:  constant.PROCESS_STATUS_START,
		Created: gowk.Now(),
		Updated: gowk.Now(),
		Dir:     dir,
	}
	if old != nil {
		process.Id = old.Id
		process.Created = old.Created
	}
	return process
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

func NewFile(userId, appId, driverId uint64, dir, fileName string, md5 string, mime string, size int64, bizName, bizKey string) *File {
	created := gowk.Now()
	ext := strings.ToLower(path.Ext(fileName))
	filePath := path.Join(dir, created.Format("2006"), created.Format("01"), fmt.Sprintf("%s%s", md5, ext))
	return &File{
		Ext:      ext,
		Key:      md5,
		Name:     fileName,
		Dir:      dir,
		Path:     filePath,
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

func (f *File) GetKey() string {
	return f.Key
}
