// Package migrations 通过 embed.FS 打包 pixwharf 的数据库迁移脚本，
// 由 gowk 注册、在服务启动时自动按版本顺序执行。
//
// 新增迁移：在本目录按 NNNN_描述.sql 递增添加（PostgreSQL），
// 或在 sqlite/ 下添加同名 SQLite 方言版本，无需改动其他代码。
package migrations

import (
	"embed"
	"sync"

	"github.com/iautre/gowk"
)

//go:embed *.sql
var FS embed.FS

//go:embed sqlite/*.sql
var SQLiteFS embed.FS

var registerOnce sync.Once

// Register 将两套方言的迁移幂等注册到 gowk。
// gowk 只会执行与当前驱动对应的那套，另一套被忽略。
func Register() {
	registerOnce.Do(func() {
		gowk.AddMigrations(FS, ".")
		gowk.AddSQLiteMigrations(SQLiteFS, "sqlite")
	})
}
