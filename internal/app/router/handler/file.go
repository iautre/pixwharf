package handler

import (
	"errors"
	"fmt"
	"github.com/iautre/gowk/conf"
	"gorm.io/gorm"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/iautre/gowk"
	"github.com/iautre/imgcloud/internal/app/service"
	"github.com/iautre/imgcloud/internal/pkg/constant"
	"github.com/iautre/imgcloud/internal/pkg/dto"
)

// var imgexts [4]string = [4]string{"jpeg", "jgp", "png", ""}

type FileRes struct {
	Key  string `json:"key"`
	Url  string `json:"url"`
	Name string `json:"name"`
	Size int64  `json:"size"`
	Md5  string `json:"md5"`
}

type FileHandler struct {
}

func NewFileHandler() *FileHandler {
	return &FileHandler{}
}

func (c *FileHandler) Redirect(ctx *gin.Context) {
	key := ctx.Param(constant.FILE_KEY)
	var service service.FileService
	tp := ctx.MustGet(constant.IMAGE_PROCESS_TYPE).(string)
	url, isImg, err := service.GetRedirectUrl(ctx, key, tp)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.Status(http.StatusNotFound)
			ctx.Abort()
			return
		}
		ctx.Status(http.StatusBadRequest)
		ctx.Abort()
		return
	}
	if !isImg {
		ctx.Redirect(http.StatusFound, url)
		ctx.Abort()
		return
	}
	other := ctx.MustGet(constant.IMAGE_PROCESS_TYPE_OTHER)
	if other != "" {
		other = fmt.Sprintf("%s%s", constant.IMAGE_PROCESS_TYPE_SEP, other)
	}
	ctx.Redirect(http.StatusFound, fmt.Sprintf("%s%s", url, other))
	ctx.Abort()
}

// 详细信息
func (c *FileHandler) Info(ctx *gin.Context) {
	key := ctx.Param(constant.FILE_KEY)
	var service service.FileService
	file, err := service.GetInfo(ctx, key)
	if err != nil {
		ctx.Error(err)
		return
	}
	gowk.Success(ctx, file)
}

func (c *FileHandler) GetSTS(ctx *gin.Context) {
	var service service.FileService
	sts, err := service.GetSTS(ctx)
	if err != nil {
		ctx.Error(err)
		return
	}
	gowk.Success(ctx, sts)
}
func (c *FileHandler) Save(ctx *gin.Context) {
	var dto dto.SaveFileParams
	ctx.ShouldBind(&dto)
	var service service.FileService
	file, err := service.Save(ctx, &dto)
	if err != nil {
		ctx.Error(err)
		return
	}
	fileRes := &FileRes{
		Url:  fmt.Sprintf("%s/%s/1", conf.Server().Domain, file.GetKey()),
		Name: file.Name,
		Size: file.Size,
		Key:  file.GetKey(),
		Md5:  file.Md5,
	}
	gowk.Success(ctx, fileRes)
}

// 压缩处理文件
func (c *FileHandler) Process(ctx *gin.Context) {
	var dto dto.ProcessParams
	ctx.ShouldBind(&dto)
	var service service.FileService
	service.Process(ctx, &dto)
	gowk.Success(ctx, nil)
}

func (c *FileHandler) List(ctx *gin.Context) {}

// 删除
func (c *FileHandler) Delete(ctx *gin.Context) {
	// var service service.FileService
	// service.Delete(ctx, ctx.Param(constant.FILE_KEY))
	gowk.Success(ctx, nil)
}

// 上传
func (fc *FileHandler) Upload(ctx *gin.Context) {
	var service service.FileService
	ctx.ShouldBind(&service)
	file, fh, err := ctx.Request.FormFile("file")
	if err != nil {
		ctx.Error(err)
		return
	}
	defer file.Close()
	res, err := service.Upload(ctx, file, fh)
	if err != nil {
		ctx.Error(err)
		return
	}
	fileRes := &FileRes{
		Url:  fmt.Sprintf("%s/%s/1", conf.Server().Domain, res.GetKey()),
		Name: res.Name,
		Size: res.Size,
		Key:  res.GetKey(),
		Md5:  res.Md5,
	}
	gowk.Success(ctx, fileRes)
}

// 预览文件
func (c *FileHandler) Preview(ctx *gin.Context) {
	key := ctx.Param(constant.FILE_KEY)
	tp := ctx.GetString(constant.IMAGE_PROCESS_TYPE)
	var service service.FileService
	size, mime, body, err := service.Get(ctx, key, tp)
	if err != nil {
		ctx.Error(err)
		return
	}
	defer body.Close()
	ctx.DataFromReader(200, size, mime, body, nil)
}
