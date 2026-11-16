package service

import (
	"testing"
	"time"

	"github.com/iautre/gowk"
	"github.com/iautre/pixwharf/internal/pkg/constant"
	"github.com/iautre/pixwharf/internal/pkg/dto"
	"github.com/iautre/pixwharf/internal/pkg/model"
)

func TestMigrateParamsDefaults(t *testing.T) {
	// 未指定模式时按搬运数据处理
	empty := &dto.MigrateParams{}
	if got := empty.ModeOrDefault(); got != constant.MIGRATION_MODE_COPY {
		t.Fatalf("空模式应默认 copy，实际 %q", got)
	}
	// switch 模式下 KeepPath 未传时保持原路径
	if !empty.KeepOriginPath() {
		t.Fatal("KeepPath 未指定时应默认 true")
	}
	no := false
	off := &dto.MigrateParams{Mode: constant.MIGRATION_MODE_SWITCH, KeepPath: &no}
	if got := off.ModeOrDefault(); got != constant.MIGRATION_MODE_SWITCH {
		t.Fatalf("应识别 switch，实际 %q", got)
	}
	if off.KeepOriginPath() {
		t.Fatal("显式 false 时不应保持原路径")
	}
	// 未知模式回落为 copy，避免拼错模式导致误执行只切换
	if got := (&dto.MigrateParams{Mode: "move"}).ModeOrDefault(); got != constant.MIGRATION_MODE_COPY {
		t.Fatalf("未知模式应回落 copy，实际 %q", got)
	}
}

func TestBuildFilePath(t *testing.T) {
	created := &gowk.Time{Time: time.Date(2026, 11, 5, 10, 0, 0, 0, time.UTC)}
	file := &model.File{Md5: "abc123", Ext: ".jpg", Created: created}
	if got := buildFilePath("images/default", file); got != "images/default/2026/11/abc123.jpg" {
		t.Fatalf("路径不符合预期: %s", got)
	}
	// 没有创建时间时落在 0000/01，与原实现保持一致
	file.Created = nil
	if got := buildFilePath("images", file); got != "images/0000/01/abc123.jpg" {
		t.Fatalf("缺时间兜底不符合预期: %s", got)
	}
}

func TestBuildStorageDir(t *testing.T) {
	app := &model.App{Dir: "default"}
	oss := &model.Driver{Provider: constant.DRIVER_PROVIDER_OSS, Dir: "images"}
	if got := buildStorageDir(oss, app); got != "images/default" {
		t.Fatalf("OSS 目录应为 dir/app，实际 %s", got)
	}
	local := &model.Driver{Provider: constant.DRIVER_PROVIDER_LOCAL, Dir: "/data/pixwharf"}
	if got := buildStorageDir(local, app); got != "default" {
		t.Fatalf("本地存储应只用 app.Dir，实际 %s", got)
	}
}
