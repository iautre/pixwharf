package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/iautre/gowk"
	"github.com/iautre/pixwharf/internal/app/service"
	"github.com/iautre/pixwharf/internal/pkg/dto"
)

type MigrationHandler struct{}

// Start 创建迁移任务并立即返回，进度靠轮询 Get
func (m *MigrationHandler) Start(ctx *gin.Context) {
	var params dto.MigrateParams
	if err := ctx.ShouldBindJSON(&params); err != nil {
		ctx.Error(err)
		return
	}
	var svc service.MigrationService
	task, err := svc.Start(ctx, &params)
	if err != nil {
		ctx.Error(err)
		return
	}
	gowk.Success(ctx, task)
}

// List 当前用户的迁移记录
func (m *MigrationHandler) List(ctx *gin.Context) {
	limit, _ := strconv.Atoi(ctx.Query("limit"))
	var svc service.MigrationService
	tasks, err := svc.List(ctx, limit)
	if err != nil {
		ctx.Error(err)
		return
	}
	gowk.Success(ctx, tasks)
}

// Get 任务详情，前端轮询这个接口拿进度
func (m *MigrationHandler) Get(ctx *gin.Context) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.Error(err)
		return
	}
	var svc service.MigrationService
	task, err := svc.Get(ctx, id)
	if err != nil {
		ctx.Error(err)
		return
	}
	gowk.Success(ctx, task)
}

// Cancel 取消进行中的任务
func (m *MigrationHandler) Cancel(ctx *gin.Context) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.Error(err)
		return
	}
	var svc service.MigrationService
	if err := svc.Cancel(ctx, id); err != nil {
		ctx.Error(err)
		return
	}
	gowk.Success(ctx, nil)
}
