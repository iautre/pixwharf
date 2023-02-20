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
