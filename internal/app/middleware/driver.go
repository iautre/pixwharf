package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/iautre/imgagent/internal/app/service"
	"github.com/iautre/imgagent/internal/pkg/constant"
	"github.com/iautre/imgagent/internal/pkg/model"
)

func CheckDriverMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		//取出应用，获取dirver,将dirver放入
		app := ctx.MustGet(constant.CONTEXT_APP_KEY).(*model.App)
		var driverService service.DriverService
		driver, err := driverService.GetById(ctx, app.DriverId)
		if err != nil {
			ctx.Error(err)
			ctx.Abort()
			return
		}
		ctx.Set(constant.CONTEXT_DRIVER_KEY, driver)
	}
}
