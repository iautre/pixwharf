package model

import (
	"github.com/iautre/imgcloud/internal/pkg/constant"
	"github.com/iautre/imgcloud/internal/pkg/types"

	"github.com/iautre/gowk"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type App struct {
	_id         primitive.ObjectID `json:"-" bson:"_id,omitempty" gorm:"-"`
	Id          int64              `json:"id" bson:"-" gorm:"id"`
	UserId      int64              `json:"-" bson:"userId" gorm:"user_id"`
	DriverId    int64              `json:"-" bson:"driverId" gorm:"driver_id"`
	Driver      *Driver            `json:"dirver" bson:"-" gorm:"-"`
	Name        string             `json:"name" bson:"name" gorm:"name"` //用户默认应用名default
	Dir         string             `json:"dir" bson:"dir" gorm:"dir"`
	Key         string             `json:"key" bson:"key" gorm:"key"`
	Secret      string             `json:"secret" bson:"secret" gorm:"secret"`
	Description string             `json:"description" bson:"description" gorm:"description"`
	Status      types.Status       `json:"status" bson:"status" gorm:"status"`
	Created     *gowk.Time         `json:"created" bson:"created" gorm:"created"`
	Updated     *gowk.Time         `json:"updated" bson:"updated" gorm:"updated"`
}

func (a *App) TableName() string {
	return "app"
}

func NewApp(userId int64, name, dir, description string) *App {
	return &App{
		_id:         primitive.NewObjectID(),
		UserId:      userId,
		Name:        name,
		Dir:         dir,
		Key:         gowk.UUID(),
		Secret:      gowk.UUID(),
		Description: description,
		Status:      constant.ENABLE,
		Created:     gowk.Now(),
		Updated:     gowk.Now(),
	}
}
