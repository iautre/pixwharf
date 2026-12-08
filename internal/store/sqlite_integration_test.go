package store_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/iautre/gowk"
	"github.com/iautre/pixwharf/internal/pkg/model"
	repo "github.com/iautre/pixwharf/internal/pkg/repository/db"
	"github.com/iautre/pixwharf/migrations"
)

// TestSQLiteIntegration 验证 SQLite 后端的迁移、写入、查询与事务路径。
// 默认跳过；启用方式：
//
//	PIXWHARF_SQLITE_TEST=1 DATABASE_DRIVER=sqlite SQLITE_PATH=/tmp/test.db \
//	  go test ./internal/store -run TestSQLiteIntegration -v
//
// 注意 gowk 在 init 阶段读取环境变量，因此必须在 go test 命令前设置。
func TestSQLiteIntegration(t *testing.T) {
	if os.Getenv("PIXWHARF_SQLITE_TEST") != "1" {
		t.Skip("set PIXWHARF_SQLITE_TEST=1 to run")
	}

	ctx := context.Background()
	if !gowk.HasDatabase() || gowk.DatabaseDriver() != "sqlite" {
		t.Fatalf("expected sqlite driver, got %s", gowk.DatabaseDriver())
	}

	// 初始化 SQLite 连接池 + 执行 SQLite 迁移脚本
	if err := gowk.InitDatabase(); err != nil {
		t.Fatalf("init database: %v", err)
	}
	schema, err := migrations.SQLiteFS.ReadFile("sqlite/0001_baseline.sql")
	if err != nil {
		t.Fatalf("read sqlite migration: %v", err)
	}
	if _, err := gowk.SQLite(ctx).Exec(string(schema)); err != nil {
		t.Fatalf("apply sqlite migration: %v", err)
	}

	// 检查表是否建好
	var cnt int64
	if err := gowk.SQLite(ctx).QueryRow(`SELECT count(*) FROM sqlite_master WHERE type='table' AND name IN ('file','app','driver','migration_task','user')`).Scan(&cnt); err != nil {
		t.Fatalf("count tables: %v", err)
	}
	if cnt != 5 {
		t.Fatalf("expected 5 core tables, got %d", cnt)
	}

	// 写入一个 driver + app + file，走 repository 层（含事务）
	d := &model.Driver{
		Provider: "local", Bucket: "test", Region: "local", Dir: "/data",
		Status: 1, AssumeRole: &model.AssumeRole{},
	}
	if err := (&repo.Driver{}).Save(ctx, d); err != nil {
		t.Fatalf("save driver: %v", err)
	}
	if d.Id == 0 {
		t.Fatal("driver id not assigned")
	}

	a := &model.App{UserId: 1, DriverId: d.Id, Name: "default", Dir: "", Key: "test-key", Status: 1}
	if err := (&repo.App{}).Save(ctx, a); err != nil {
		t.Fatalf("save app: %v", err)
	}

	f := &model.File{
		Key: "test-file-key", Mime: "image/png", Name: "test.png", Ext: "png",
		Size: 1024, UserId: 1, AppId: a.Id, DriverId: d.Id,
		Tags: []string{"landscape"}, Process: map[string]*model.Process{},
	}
	if err := (&repo.File{}).Save(ctx, f); err != nil {
		t.Fatalf("save file: %v", err)
	}
	// tags 由 UpdateMeta 单独写入（PG 版同样如此）
	if err := (&repo.File{}).UpdateMeta(ctx, f.Key, "remark", []string{"landscape"}); err != nil {
		t.Fatalf("update meta: %v", err)
	}

	// 按 key 读回，验证 SELECT * 列顺序与模型转换
	got, err := (&repo.File{}).GetByKey(ctx, "test-file-key")
	if err != nil {
		t.Fatalf("get file: %v", err)
	}
	if got.Name != "test.png" || got.Size != 1024 || got.DriverId != d.Id {
		t.Fatalf("file mismatch: %+v", got)
	}
	if len(got.Tags) != 1 || got.Tags[0] != "landscape" {
		t.Fatalf("tags mismatch: %v", got.Tags)
	}

	// 分页查询（触发 ILIKE/jsonb 的 SQLite 方言分支）
	files, total, err := (&repo.File{}).Page(ctx, "test", "landscape", 10, 0)
	if err != nil {
		t.Fatalf("page: %v", err)
	}
	if total != 1 || len(files) != 1 {
		t.Fatalf("page mismatch: total=%d len=%d", total, len(files))
	}

	// 迁移任务（触发布尔与 JSON 列转换）
	mt := &model.MigrationTask{UserId: 1, SourceDriverId: d.Id, Mode: "copy", Status: "pending", KeepPath: true}
	if err := (&repo.MigrationTask{}).Create(ctx, mt); err != nil {
		t.Fatalf("create migration task: %v", err)
	}
	tasks, err := (&repo.MigrationTask{}).ListByUserId(ctx, 1, 10)
	if err != nil || len(tasks) != 1 {
		t.Fatalf("list tasks: err=%v len=%d", err, len(tasks))
	}

	// 确认数据库文件确实落在预期位置
	path := os.Getenv("SQLITE_PATH")
	if path == "" {
		path = filepath.Join("data", "sqlite.db")
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("sqlite file missing at %s: %v", path, err)
	}
	t.Logf("SQLite integration OK: %s", path)
}
