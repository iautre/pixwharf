package service

import (
	"context"

	"github.com/iautre/gowk"
	"github.com/iautre/gowk/log"
	"github.com/iautre/imgcloud/model"
)

type App struct {
}

func NewApp() *App {
	return &App{}
}

func (a *App) CheckAppKey(ctx context.Context, appKey string) *model.App {
	app, err := model.NewApp().CheckAppKey(ctx, appKey)
	if err != nil {
		log.Error(ctx, err)
		gowk.Panic(gowk.ERR, err.Error())
	}
	return app
}
