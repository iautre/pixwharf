package service

import (
	"context"

	"github.com/iautre/imgcloud/model"
)

type App struct {
}

func NewApp() *App {
	return &App{}
}

func (a *App) CheckAppKey(ctx context.Context, appKey string) {
	model.NewApp().CheckAppKey(ctx, appKey)
}
