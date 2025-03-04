package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/iautre/imgcloud/internal/app/service"
	"github.com/iautre/imgcloud/internal/pkg/constant"
	"github.com/iautre/imgcloud/internal/pkg/model"
)

func CheckDirverMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		//取出应用，获取dirver,将dirver放入
		app := ctx.MustGet(constant.CONTEXT_APP_KEY).(*model.App)
		var driverService service.DriverService
		driver, err := driverService.GetById(ctx, app.DriverId)
		if err != nil {
			ctx.Error(err)
			return
		}
		ctx.Set(constant.CONTEXT_DRIVER_KEY, driver)
	}
}
