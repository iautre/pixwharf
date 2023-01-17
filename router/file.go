package router

import (
	"fmt"
	"math/rand"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/iautre/gowk"
	"github.com/iautre/gowk/log"
	"github.com/iautre/imgcloud/constant"
	"github.com/iautre/imgcloud/model"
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

// 上传
func (fc *FileController) Upload(ctx *gin.Context) {
	appKey := ctx.Param(constant.APP_KEY)
	app := service.NewApp().CheckAppKey(ctx, appKey)
	file, head, err := ctx.Request.FormFile("file")
	if err != nil {
		log.Error(ctx, err)
		gowk.Panic(gowk.ERR, "参数错误")
	}
	service := service.NewService()
	data := &model.Outside{}
	err = ctx.ShouldBind(data)
	if err != nil {
		log.Error(ctx, err)
		gowk.Panic(gowk.ERR, "参数错误")
	}
	data.AppKey = appKey
	data.App = app
	res := service.Upload(ctx, file, head, data)
	fileRes := &FileRes{
		Url:    fmt.Sprintf("https://p1.example.net/%s/1", res.Key),
		Name:   res.Name,
		Size:   res.Size,
		Key:    res.Key,
		Sha256: res.Sha256,
	}
	gowk.Response().Success(ctx, fileRes)
}

// 删除
func (fc *FileController) Delete(ctx *gin.Context) {
	service.NewApp().CheckAppKey(ctx, ctx.Param(constant.APP_KEY))
	service := service.NewService()
	service.Delete(ctx, ctx.Param(constant.FILE_KEY))
	gowk.Response().Success(ctx, nil)
}

var RedirectUrls = [...]string{"https://p2.static.example.com", "https://p1.static.example.com"}

func (fileController *FileController) PreviewMiddleware(ctx *gin.Context) {
	if ctx.Request.Host != "upload.example.net" {
		ctx.Redirect(http.StatusTemporaryRedirect, fmt.Sprintf("%s%s", RedirectUrls[rand.Intn(2)], ctx.Request.RequestURI))
		ctx.Abort()
	}
	tp := ctx.Param(constant.IMAGE_PROCESS_TYPE)
	v, ok := constant.PROCESS_TYPE[tp]
	if !ok {
		ctx.Status(http.StatusNotFound)
		ctx.Abort()
	}
	ctx.Set(constant.IMAGE_PROCESS_TYPE, v)
	ctx.Next()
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
