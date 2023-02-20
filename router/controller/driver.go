package controller

import (
	"github.com/gin-gonic/gin"
	"github.com/iautre/gowk"
	"github.com/iautre/gowk/log"
	"github.com/iautre/imgcloud/constant"
	"github.com/iautre/imgcloud/dto"
	"github.com/iautre/imgcloud/service"
)

type DriverController struct{}

func (a *DriverController) List(ctx *gin.Context) {}

func (a *DriverController) Add(ctx *gin.Context) {
	params := &dto.AddDriverParams{}
	//获取参数
	err := ctx.ShouldBind(params)
	if err != nil {
		log.Error(ctx, err)
		gowk.Panic(gowk.ERR, err.Error())
	}
	service.NewDriverService().CreateApp(ctx, params)
	gowk.Response().Success(ctx, nil)
}

func (a *DriverController) Status(ctx *gin.Context) {
	appId := ctx.Param("appid")
	service.NewAppService().UpdateStatus(ctx, appId, constant.DISABLE)
	gowk.Response().Success(ctx, nil)
}
