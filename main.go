package main

import (
	"github.com/iautre/gowk"
	"github.com/iautre/imgo/router"
)

func main() {
	gowk.Run(router.Routers())
}
