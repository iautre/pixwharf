package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/iautre/gowk"
	"github.com/iautre/imgcloud/internal/app/service"
	"github.com/iautre/imgcloud/internal/pkg/constant"
	"github.com/iautre/imgcloud/internal/pkg/dto"
)

type AppHandler struct{}

func (a *AppHandler) List(ctx *gin.Context) {
	gowk.Success(ctx, nil)
}

func (a *AppHandler) Add(ctx *gin.Context) {
	var params dto.AddAppParams
	//获取参数
	err := ctx.ShouldBind(&params)
	if err != nil {
		ctx.Error(err)
		return
	}
	var appService service.AppService
	appService.CreateApp(ctx, &params)
	gowk.Success(ctx, nil)
}

func (a *AppHandler) Status(ctx *gin.Context) {
	appId := ctx.Param("appid")
	var appService service.AppService
	appService.UpdateStatus(ctx, appId, constant.DISABLE)
	gowk.Success(ctx, nil)
}

func (ac *AppHandler) BindDriver(ctx *gin.Context) {
	gowk.Success(ctx, nil)
}
