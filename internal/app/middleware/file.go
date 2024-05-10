package middleware

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/iautre/gowk"
	"github.com/iautre/imgcloud/internal/pkg/constant"
)

var RedirectUrls = [...]string{"https://p2.static.example.com", "https://p1.static.example.com"}

// 预览中间件
func PreviewMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// if ctx.Request.Host == "upload.example.net" {
		tp := ctx.Param(constant.IMAGE_PROCESS_TYPE)
		tps := strings.Split(tp, constant.IMAGE_PROCESS_TYPE_SEP)
		tp = tps[0]
		_, ok := constant.PROCESS_TYPE[tp]
		if !ok {
			ctx.Status(http.StatusNotFound)
			ctx.Abort()
			return
		}
		ctx.Set(constant.IMAGE_PROCESS_TYPE, tp)
		ctx.Set(constant.IMAGE_PROCESS_TYPE_OTHER, strings.Join(tps[1:], constant.IMAGE_PROCESS_TYPE_SEP))
		ctx.Next()
		// }
		// //upload时，跳转
		// ctx.Redirect(http.StatusTemporaryRedirect, fmt.Sprintf("%s%s", RedirectUrls[rand.Intn(2)], ctx.Request.RequestURI))
		// ctx.Abort()
	}
}

const (
	maxFile   int64 = 50 << 20 //50m
	maxMemory int64 = 5 << 20  //5m
)

func CheckUploadFileMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		contentType := c.Request.Header.Get("content-type")
		contentLen := c.Request.ContentLength
		if !strings.Contains(contentType, "multipart/form-data") {
			gowk.Panic(gowk.ERR, errors.New("contentType错误"))
			c.Abort()
			return
		}
		if contentLen >= maxFile { // 50 MB
			gowk.Panic(gowk.ERR, errors.New("超出大小"))
			c.Abort()
			return
		}
		if c.Request.MultipartForm == nil {
			if err := c.Request.ParseMultipartForm(maxFile); err != nil {
				gowk.Panic(gowk.NewError("ParseMultipartForm error"), err)
				c.Abort()
				return
			}
		}
		if len(c.Request.MultipartForm.File) == 0 {
			gowk.Panic(gowk.NewError("not have any file"), nil)
			c.Abort()
			return
		}
		if len(c.Request.MultipartForm.File) > 1 {
			gowk.Panic(gowk.NewError("allow one file"), nil)
			c.Abort()
			return
		}
		c.Next()
	}
}
