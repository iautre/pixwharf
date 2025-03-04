package model

import (
	"github.com/iautre/imgcloud/internal/pkg/constant"
	"github.com/iautre/imgcloud/internal/pkg/types"

	"github.com/iautre/gowk"
)

type App struct {
	Id          uint64       `json:"id"`
	UserId      uint64       `json:"-" gorm:"column:user_id"`
	DriverId    uint64       `json:"-" gorm:"column:driver_id"`
	Driver      *Driver      `json:"-" gorm:"-"`
	Name        string       `json:"name"` //用户默认应用名default
	Dir         string       `json:"dir"`
	Key         string       `json:"key"`
	Secret      string       `json:"secret"`
	Description string       `json:"description"`
	Status      types.Status `json:"status"`
	Created     *gowk.Time   `json:"created"`
	Updated     *gowk.Time   `json:"updated"`
	Main        bool         `json:"main" gorm:"-"`
}

func (a *App) TableName() string {
	return "app"
}

func NewApp(userId uint64, driverId uint64, name, dir, description string, isMain bool) *App {
	return &App{
		UserId:      userId,
		DriverId:    driverId,
		Name:        name,
		Dir:         dir,
		Key:         gowk.UUID(),
		Secret:      gowk.UUID(),
		Description: description,
		Status:      constant.ENABLE,
		Created:     gowk.Now(),
		Updated:     gowk.Now(),
		Main:        isMain,
	}
}
