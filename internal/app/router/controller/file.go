package controller

import (
	"fmt"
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

type FileController struct {
}

func NewFileController() *FileController {
	return &FileController{}
}
func (fc *FileController) Redirect(ctx *gin.Context) {
	key := ctx.Param(constant.FILE_KEY)
	var service service.FileService
	tp := ctx.MustGet(constant.IMAGE_PROCESS_TYPE).(string)
	url, isImg := service.GetRedirectUrl(ctx, key, tp)
	if !isImg {
		ctx.Redirect(http.StatusFound, fmt.Sprintf("https://p1.static.example.com/%s", url))
		return
	}
	other := ctx.MustGet(constant.IMAGE_PROCESS_TYPE_OTHER)
	if other != "" {
		other = fmt.Sprintf("%s%s", constant.IMAGE_PROCESS_TYPE_SEP, other)
	}
	ctx.Redirect(http.StatusFound, fmt.Sprintf("https://p1.static.example.com/%s%s", url, other))
}

// 详细信息
func (c *FileController) Info(ctx *gin.Context) {
	key := ctx.Param(constant.FILE_KEY)
	var service service.FileService
	file := service.GetInfo(ctx, key)
	gowk.Success(ctx, file)
}

func (fc *FileController) GetSTS(ctx *gin.Context) {
	var service service.FileService
	sts := service.GetSTS(ctx)
	gowk.Success(ctx, sts)
}
func (fc *FileController) Save(ctx *gin.Context) {
	var dto dto.SaveFileParams
	ctx.ShouldBind(&dto)
	var service service.FileService
	file := service.Save(ctx, &dto)
	fileRes := &FileRes{
		Url:  fmt.Sprintf("https://p1.example.net/%s/1", file.GetKey()),
		Name: string(file.Name),
		Size: file.Size,
		Key:  file.GetKey(),
		Md5:  file.Md5,
	}
	gowk.Success(ctx, fileRes)
}

// 压缩处理文件
func (fc *FileController) Process(ctx *gin.Context) {
	var dto dto.ProcessParams
	ctx.ShouldBind(&dto)
	var service service.FileService
	service.Process(ctx, &dto)
	gowk.Success(ctx, nil)
}

func (fc *FileController) List(ctx *gin.Context) {}

// 删除
func (fc *FileController) Delete(ctx *gin.Context) {
	// var service service.FileService
	// service.Delete(ctx, ctx.Param(constant.FILE_KEY))
	gowk.Success(ctx, nil)
}

// // // 上传
// func (fc *FileController) Upload(c *gin.Context) {
// 	var service service.FileService
// 	c.ShouldBind(&service)
// 	f, fh, err := c.Request.FormFile("file")
// 	if err != nil {
// 		gowk.Panic(gowk.ERR, err)
// 	}
// 	defer f.Close()
// 	res := service.Upload(c, f, fh)
// 	fileRes := &FileRes{
// 		Url:  fmt.Sprintf("https://p1.example.net/%s/1", res.GetKey()),
// 		Name: string(res.Name),
// 		Size: res.Size,
// 		Key:  res.GetKey(),
// 		Md5:  res.Md5,
// 	}
// 	gowk.Success(c, fileRes)
// }

// 预览文件
func (fc *FileController) Preview(ctx *gin.Context) {
	key := ctx.Param(constant.FILE_KEY)
	tp := ctx.GetString(constant.IMAGE_PROCESS_TYPE)
	var service service.FileService
	size, mime, body := service.Get(ctx, key, tp)
	defer body.Close()
	ctx.DataFromReader(200, size, mime, body, nil)
}
