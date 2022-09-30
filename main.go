package main

import (
	"github.com/iautre/gowk"
	"github.com/iautre/imgcloud/router"
)

func main() {
	gowk.Run(router.Routers())
}
