package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/iautre/gowk"
	"github.com/iautre/imgagent/internal/app/service"
	"github.com/iautre/imgagent/internal/pkg/dto"
)

type DriverHandler struct{}

func (d *DriverHandler) List(ctx *gin.Context) {
	var svc service.DriverService
	drivers, err := svc.List(ctx)
	if err != nil {
		ctx.Error(err)
		return
	}
	gowk.Success(ctx, drivers)
}

func (d *DriverHandler) Add(ctx *gin.Context) {
	var params dto.AddDriverParams
	if err := ctx.ShouldBind(&params); err != nil {
		ctx.Error(err)
		return
	}
	var svc service.DriverService
	driver, err := svc.CreateDriver(ctx, &params)
	if err != nil {
		ctx.Error(err)
		return
	}
	gowk.Success(ctx, driver)
}

func (d *DriverHandler) Update(ctx *gin.Context) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.Error(err)
		return
	}
	var params dto.AddDriverParams
	if err := ctx.ShouldBind(&params); err != nil {
		ctx.Error(err)
		return
	}
	var svc service.DriverService
	driver, err := svc.UpdateDriver(ctx, id, &params)
	if err != nil {
		ctx.Error(err)
		return
	}
	gowk.Success(ctx, driver)
}

func (d *DriverHandler) Delete(ctx *gin.Context) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.Error(err)
		return
	}
	var svc service.DriverService
	if err := svc.DeleteDriver(ctx, id); err != nil {
		ctx.Error(err)
		return
	}
	gowk.Success(ctx, nil)
}

func (d *DriverHandler) Status(ctx *gin.Context) {
	gowk.Success(ctx, nil)
}
