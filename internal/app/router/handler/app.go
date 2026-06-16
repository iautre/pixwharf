package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/iautre/gowk"
	"github.com/iautre/imgagent/internal/app/service"
	"github.com/iautre/imgagent/internal/pkg/dto"
)

type AppHandler struct{}

func (a *AppHandler) List(ctx *gin.Context) {
	var svc service.AppService
	apps, err := svc.List(ctx)
	if err != nil {
		ctx.Error(err)
		return
	}
	gowk.Success(ctx, apps)
}

func (a *AppHandler) Add(ctx *gin.Context) {
	var params dto.AddAppParams
	if err := ctx.ShouldBind(&params); err != nil {
		ctx.Error(err)
		return
	}
	var svc service.AppService
	app, err := svc.CreateApp(ctx, &params)
	if err != nil {
		ctx.Error(err)
		return
	}
	gowk.Success(ctx, app)
}

func (a *AppHandler) Update(ctx *gin.Context) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.Error(err)
		return
	}
	var params dto.UpdateAppParams
	if err := ctx.ShouldBind(&params); err != nil {
		ctx.Error(err)
		return
	}
	var svc service.AppService
	app, err := svc.UpdateApp(ctx, id, &params)
	if err != nil {
		ctx.Error(err)
		return
	}
	gowk.Success(ctx, app)
}

func (a *AppHandler) Delete(ctx *gin.Context) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.Error(err)
		return
	}
	var svc service.AppService
	if err := svc.DeleteApp(ctx, id); err != nil {
		ctx.Error(err)
		return
	}
	gowk.Success(ctx, nil)
}

func (a *AppHandler) BindDriver(ctx *gin.Context) {
	gowk.Success(ctx, nil)
}

func (a *AppHandler) Status(ctx *gin.Context) {
	gowk.Success(ctx, nil)
}
