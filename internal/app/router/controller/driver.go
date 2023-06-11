package controller

import (
	"github.com/gin-gonic/gin"
	"github.com/iautre/gowk"
	"github.com/iautre/imgcloud/internal/app/service"
	"github.com/iautre/imgcloud/internal/pkg/constant"
	"github.com/iautre/imgcloud/internal/pkg/dto"
)

type DriverController struct{}

func (a *DriverController) List(ctx *gin.Context) {}

func (a *DriverController) Add(ctx *gin.Context) {
	var params dto.AddDriverParams
	//获取参数
	err := ctx.ShouldBind(&params)
	if err != nil {
		gowk.Panic(gowk.ERR, err)
	}
	var driverService service.DriverService
	driverService.CreateDriver(ctx, &params)
	gowk.Success(ctx, nil)
}

func (a *DriverController) Status(ctx *gin.Context) {
	appId := ctx.Param("appid")
	var appService service.AppService
	appService.UpdateStatus(ctx, appId, constant.DISABLE)
	gowk.Success(ctx, nil)
}
