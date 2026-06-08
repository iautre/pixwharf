package server

import (
	"github.com/iautre/gowk"
	"github.com/iautre/imgcloud/internal/app/router"
	"github.com/iautre/imgcloud/migrations"
)

func Run() {
	// 注册数据库迁移：gowk 在连上 DB 后、对外服务前自动按版本顺序执行 migrations/*.sql。
	gowk.AddMigrations(migrations.FS, ".")
	gowk.RunHTTP(router.Routers())
}
