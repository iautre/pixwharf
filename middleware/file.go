package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/iautre/imgcloud/constant"
)

var RedirectUrls = [...]string{"https://p2.static.example.com", "https://p1.static.example.com"}

// 预览中间件
func PreviewMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// if ctx.Request.Host == "upload.example.net" {
		tp := ctx.Param(constant.IMAGE_PROCESS_TYPE)
		v, ok := constant.PROCESS_TYPE[tp]
		if !ok {
			ctx.Status(http.StatusNotFound)
			ctx.Abort()
		}
		ctx.Set(constant.IMAGE_PROCESS_TYPE, v)
		ctx.Next()
		// }
		// //upload时，跳转
		// ctx.Redirect(http.StatusTemporaryRedirect, fmt.Sprintf("%s%s", RedirectUrls[rand.Intn(2)], ctx.Request.RequestURI))
		// ctx.Abort()
	}
}

const maxFile int64 = 50 * 1024 * 1024

func CheckUploadFileMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// contentType := ctx.Request.Header.Get("content-type")
		// contentLen := ctx.Request.ContentLength
		// if !strings.Contains(contentType, "multipart/form-data") {
		// 	gowk.Panic(gowk.ERR, errors.New("contentType错误"))
		// 	ctx.Abort()
		// 	return
		// }
		// if contentLen >= maxFile { // 50 MB
		// 	gowk.Panic(gowk.ERR, errors.New("超出大小"))
		// 	ctx.Abort()
		// 	return
		// }
		// if err := ctx.Request.ParseMultipartForm(maxFile); err != nil {
		// 	gowk.Panic(gowk.NewError("ParseMultipartForm error"), err)
		// 	ctx.Abort()
		// 	return
		// }
		// if len(ctx.Request.MultipartForm.File) == 0 {
		// 	gowk.Panic(gowk.NewError("not have any file"), nil)
		// 	ctx.Abort()
		// 	return
		// }
		// if len(ctx.Request.MultipartForm.File) > 1 {
		// 	gowk.Panic(gowk.NewError("allow one file"), nil)
		// 	ctx.Abort()
		// 	return
		// }
		ctx.Next()
	}
}
