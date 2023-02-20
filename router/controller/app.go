package controller

import (
	"github.com/gin-gonic/gin"
	"github.com/iautre/gowk"
	"github.com/iautre/gowk/log"
	"github.com/iautre/imgcloud/constant"
	"github.com/iautre/imgcloud/dto"
	"github.com/iautre/imgcloud/service"
)

type AppController struct{}

func (a *AppController) List(ctx *gin.Context) {
	gowk.Response().Success(ctx, nil)
}

func (a *AppController) Add(ctx *gin.Context) {
	params := &dto.AddAppParams{}
	//获取参数
	err := ctx.ShouldBind(params)
	if err != nil {
		log.Error(ctx, err)
		gowk.Panic(gowk.ERR, err.Error())
	}
	service.NewAppService().CreateApp(ctx, params)
	gowk.Response().Success(ctx, nil)
}

func (a *AppController) Status(ctx *gin.Context) {
	appId := ctx.Param("appid")
	service.NewAppService().UpdateStatus(ctx, appId, constant.DISABLE)
	gowk.Response().Success(ctx, nil)
}

func (ac *AppController) BindDriver(ctx *gin.Context) {
	gowk.Response().Success(ctx, nil)
}
