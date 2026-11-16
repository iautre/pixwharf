package dto

import "github.com/iautre/pixwharf/internal/pkg/constant"

// MigrateParams 驱动迁移参数。
//
// 两种模式：
//   - copy   ：把源驱动的对象逐个搬到目标驱动，再改写 file 指向（可选删除源对象）
//   - switch ：不碰对象存储，只把 file 指向改到目标驱动，
//     适用于已经用 rclone / ossutil 自行同步过数据的场景
type MigrateParams struct {
	SourceDriverId uint64 `json:"sourceDriverId"`
	TargetDriverId uint64 `json:"targetDriverId"`
	Mode           string `json:"mode"`
	// DeleteSource 仅 copy 模式生效：迁移成功后删除源存储中的对象
	DeleteSource bool `json:"deleteSource"`
	// KeepPath 仅 switch 模式生效：保持 file.path 原样，不按目标驱动规则重算。nil 视为 true
	KeepPath *bool `json:"keepPath"`
	// Force 仅 switch 模式生效：抽样校验发现目标全部缺失时，是否仍然切换
	Force bool `json:"force"`
}

// ModeOrDefault 返回生效的迁移模式，缺省为 copy
func (p *MigrateParams) ModeOrDefault() string {
	if p.Mode == constant.MIGRATION_MODE_SWITCH {
		return constant.MIGRATION_MODE_SWITCH
	}
	return constant.MIGRATION_MODE_COPY
}

// KeepOriginPath 返回 switch 模式下是否保持原路径，缺省 true
func (p *MigrateParams) KeepOriginPath() bool {
	if p.KeepPath == nil {
		return true
	}
	return *p.KeepPath
}
