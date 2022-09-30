package router

import (
	"github.com/gin-gonic/gin"
	"github.com/iautre/gowk"
	"github.com/iautre/imgo/service"
)

var imgexts [4]string = [4]string{"jpeg", "jgp", "png", ""}

type FileController struct {
}

func NewFileController() *FileController {
	return &FileController{}
}

//上传
func (fc *FileController) Upload(c *gin.Context) {
	file, head, _ := c.Request.FormFile("file")
	service := service.NewService()
	service.Upload(c, file, head)
	gowk.Response().Success(c, nil)
}

//预览
func (fileController *FileController) Preview(c *gin.Context) {
	key := c.Param("key")
	service := service.NewService()
	file, body := service.Get(c, key)
	defer body.Close()
	c.DataFromReader(200, file.Size, file.Type, body, nil)
}

//详细信息
func (fileController *FileController) Info(c *gin.Context) {
	key := c.Param("key")
	service := service.NewService()
	file := service.GetInfo(c, key)
	gowk.Response().Success(c, file)
}
