package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/iautre/imgcloud/constant"
	"github.com/iautre/imgcloud/model"
	"github.com/iautre/imgcloud/service"
)

func CheckDirverMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		//取出应用，获取dirver,将dirver放入
		app := ctx.MustGet(constant.CONTEXT_APP_KEY).(*model.App)
		driverService := &service.DriverService{}
		driver := driverService.GetById(ctx, app.DriverId)
		ctx.Set(constant.CONTEXT_DRIVER_KEY, driver)
	}
}
