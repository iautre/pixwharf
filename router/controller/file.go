package controller

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/iautre/gowk"
	"github.com/iautre/imgcloud/constant"
	"github.com/iautre/imgcloud/service"
)

var imgexts [4]string = [4]string{"jpeg", "jgp", "png", ""}

type FileRes struct {
	Key    string `json:"key"`
	Url    string `json:"url"`
	Name   string `json:"name"`
	Size   int64  `json:"size"`
	Sha256 string `json:"sha256"`
}

type FileController struct {
}

func NewFileController() *FileController {
	return &FileController{}
}

func (fc *FileController) List(ctx *gin.Context) {}

// 上传
func (fc *FileController) Upload(c *gin.Context) {
	var service service.FileService
	c.ShouldBind(&service)
	if c.Request.MultipartForm == nil {
		if err := c.Request.ParseMultipartForm(5 << 20); err != nil {
			gowk.Panic(gowk.ERR, err)
		}
	}
	f, fh, err := c.Request.FormFile("file")
	if err != nil {
		gowk.Panic(gowk.ERR, err)
	}
	defer f.Close()
	res := service.Upload(c, f, fh)
	fileRes := &FileRes{
		Url:    fmt.Sprintf("https://p1.example.net/%s/1", res.GetKey()),
		Name:   string(res.Name),
		Size:   res.Size,
		Key:    res.GetKey(),
		Sha256: res.Sha256,
	}
	gowk.Response().Success(c, fileRes)
}

// 删除
func (fc *FileController) Delete(ctx *gin.Context) {
	var service service.FileService
	service.Delete(ctx, ctx.Param(constant.FILE_KEY))
	gowk.Response().Success(ctx, nil)
}

// 预览
func (fc *FileController) Preview(ctx *gin.Context) {
	key := ctx.Param(constant.FILE_KEY)
	tp := ctx.GetString(constant.IMAGE_PROCESS_TYPE)
	var service service.FileService
	size, mime, body := service.Get(ctx, key, tp)
	defer body.Close()
	ctx.DataFromReader(200, size, mime, body, nil)
}

// 详细信息
func (c *FileController) Info(ctx *gin.Context) {
	key := ctx.Param(constant.FILE_KEY)
	var service service.FileService
	file := service.GetInfo(ctx, key)
	gowk.Response().Success(ctx, file)
}
