package cmd

import (
	"log"

	"github.com/iautre/gowk"
	"github.com/iautre/pixwharf/internal/app/router"
	"github.com/iautre/pixwharf/migrations"
)

func Run() {
	// 注册两种方言的迁移；gowk 按 DATABASE_DRIVER 只执行对应那套。
	migrations.Register()

	// pixwharf 的文件、应用与驱动配置全部落在数据库里，没有数据库无法服务。
	// 后端由 gowk 按 DATABASE_DRIVER / DATABASE_DSN 决定：有 DSN 走 PostgreSQL，
	// 未配置则回落到 SQLite（默认 ./data/sqlite.db）。
	if !gowk.HasDatabase() {
		log.Fatalf("pixwharf 需要数据库：请配置 DATABASE_DSN（PostgreSQL）或设置 SQLITE_PATH（SQLite），当前驱动为 %s", gowk.DatabaseDriver())
	}

	gowk.RunHTTP(router.Routers())
}
