package model

import (
	"github.com/iautre/gowk"
	"github.com/iautre/pixwharf/internal/pkg/constant"
)

// MigrationFailure 单个文件迁移失败的详情
type MigrationFailure struct {
	FileId uint64 `json:"fileId"`
	Key    string `json:"key"`
	Path   string `json:"path"`
	Error  string `json:"error"`
}

// MigrationTask 一次驱动迁移的执行记录。
// 迁移跑在后台协程里，任务行是前端轮询进度的唯一来源。
type MigrationTask struct {
	Id             uint64              `json:"id"`
	UserId         uint64              `json:"-"`
	SourceDriverId uint64              `json:"sourceDriverId"`
	TargetDriverId uint64              `json:"targetDriverId"`
	Mode           string              `json:"mode"`
	DeleteSource   bool                `json:"deleteSource"`
	KeepPath       bool                `json:"keepPath"`
	Force          bool                `json:"force"`
	Status         string              `json:"status"`
	Total          int                 `json:"total"`
	Done           int                 `json:"done"`
	Skipped        int                 `json:"skipped"`
	Failed         int                 `json:"failed"`
	Percent        int                 `json:"percent"`
	Message        string              `json:"message"`
	Failures       []*MigrationFailure `json:"failures,omitempty"`
	Created        *gowk.Time          `json:"created"`
	Updated        *gowk.Time          `json:"updated"`
	Finished       *gowk.Time          `json:"finished,omitempty"`
}

func (m *MigrationTask) TableName() string {
	return "migration_task"
}

// IsRunning 任务是否仍在进行中
func (m *MigrationTask) IsRunning() bool {
	return m.Status == constant.MIGRATION_STATUS_PENDING || m.Status == constant.MIGRATION_STATUS_RUNNING
}

// RefreshPercent 依据当前计数刷新百分比，含已跳过与失败的文件
func (m *MigrationTask) RefreshPercent() {
	if m.Total <= 0 {
		m.Percent = 0
		return
	}
	p := (m.Done + m.Skipped + m.Failed) * 100 / m.Total
	if p > 100 {
		p = 100
	}
	m.Percent = p
}
