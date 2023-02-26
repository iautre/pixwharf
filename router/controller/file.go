package controller

import (
	"fmt"
	"path/filepath"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/iautre/gowk"
	"github.com/iautre/imgcloud/constant"
	"github.com/iautre/imgcloud/service"
	"golang.org/x/exp/slog"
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
func (fc *FileController) Upload(ctx *gin.Context) {
	file, head, err := ctx.Request.FormFile("file")
	if err != nil {
		slog.ErrorCtx(ctx, err.Error(), err)
		gowk.Panic(gowk.ERR, "参数错误")
	}
	defer file.Close()
	service := service.NewService()
	bizName := ctx.PostForm("bizName")
	bizKey := ctx.PostForm("bizKey")
	notUpload := ctx.PostForm("notUpload")
	if notUpload == "1" {
		ctx.SaveUploadedFile(head, filepath.Join("temp", strconv.FormatInt(time.Now().Unix(), 10), head.Filename))
	}
	if err != nil {
		slog.ErrorCtx(ctx, err.Error(), err)
		gowk.Panic(gowk.ERR, "参数错误")
	}
	res := service.Upload(ctx, file, head, bizName, bizKey, notUpload)
	fileRes := &FileRes{
		Url:    fmt.Sprintf("https://p1.example.net/%s/1", res.GetKey()),
		Name:   string(res.Name),
		Size:   res.Size,
		Key:    res.GetKey(),
		Sha256: res.Sha256,
	}
	gowk.Response().Success(ctx, fileRes)
}

// 删除
func (fc *FileController) Delete(ctx *gin.Context) {
	service := service.NewService()
	service.Delete(ctx, ctx.Param(constant.FILE_KEY))
	gowk.Response().Success(ctx, nil)
}

// 预览
func (fileController *FileController) Preview(ctx *gin.Context) {
	key := ctx.Param(constant.FILE_KEY)
	tp := ctx.GetString(constant.IMAGE_PROCESS_TYPE)
	service := service.NewService()
	size, mime, body := service.Get(ctx, key, tp)
	defer body.Close()
	ctx.DataFromReader(200, size, mime, body, nil)
}

// 详细信息
func (fileController *FileController) Info(ctx *gin.Context) {
	key := ctx.Param(constant.FILE_KEY)
	service := service.NewService()
	file := service.GetInfo(ctx, key)
	gowk.Response().Success(ctx, file)
}
