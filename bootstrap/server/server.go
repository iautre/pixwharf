package server

import (
	"github.com/iautre/gowk"
	"github.com/iautre/imgcloud/internal/app/router"
)

func Run() {
	gowk.Run(router.Routers())
}
