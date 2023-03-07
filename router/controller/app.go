package controller

import (
	"github.com/gin-gonic/gin"
	"github.com/iautre/gowk"
	"github.com/iautre/imgcloud/constant"
	"github.com/iautre/imgcloud/dto"
	"github.com/iautre/imgcloud/service"
)

type AppController struct{}

func (a *AppController) List(ctx *gin.Context) {
	gowk.Response().Success(ctx, nil)
}

func (a *AppController) Add(ctx *gin.Context) {
	var params dto.AddAppParams
	//获取参数
	err := ctx.ShouldBind(&params)
	if err != nil {
		gowk.Panic(gowk.ERR, err)
	}
	var appService service.AppService
	appService.CreateApp(ctx, &params)
	gowk.Response().Success(ctx, nil)
}

func (a *AppController) Status(ctx *gin.Context) {
	appId := ctx.Param("appid")
	var appService service.AppService
	appService.UpdateStatus(ctx, appId, constant.DISABLE)
	gowk.Response().Success(ctx, nil)
}

func (ac *AppController) BindDriver(ctx *gin.Context) {
	gowk.Response().Success(ctx, nil)
}
