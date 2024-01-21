package model

import (
	"github.com/iautre/gowk"
	"github.com/iautre/imgcloud/internal/pkg/constant"
	"github.com/iautre/imgcloud/internal/pkg/types"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Driver struct {
	_id          primitive.ObjectID `json:"-" bson:"_id,omitempty" gorm:"-"`
	Id           int64              `json:"id" bson:"-" gorm:"id"`
	UserId       int64              `json:"-" bson:"userId" gorm:"user_id"`
	Provider     string             `json:"provider" bson:"provider" gorm:"provider"`
	Bucket       string             `json:"bucket" bson:"bucket" gorm:"bucket"`
	Region       string             `json:"region" bson:"region" gorm:"region"`
	Endpoint     string             `json:"endpoint" bson:"endpoint" gorm:"endpoint"`
	STSEndpoint  string             `json:"stsEndpoint" bson:"stsEndpoint" gorm:"sts_endpoint"`
	Key          string             `json:"key" bson:"key" gorm:"key"`
	Secret       string             `json:"secret" bson:"secret" gorm:"secret"`
	Dir          string             `json:"dir" bson:"dir" gorm:"dir"`
	Style        string             `json:"style" bson:"style" gorm:"style"`
	AssumeRoleId int64              `json:"-" bson:"-" gorm:"assume_role_id"`
	AssumeRole   *AssumeRole        `json:"assumeRole" bson:"assumeRole" gorm:"-"`
	Status       types.Status       `json:"status" bson:"status" gorm:"status"`
	Created      *gowk.Time         `json:"created" bson:"created" gorm:"created"`
	Updated      *gowk.Time         `json:"updated" bson:"updated" gorm:"updated"`
}

func (d *Driver) TableName() string {
	return "driver"
}

type AssumeRole struct {
	Id              int64  `json:"id" bson:"-" gorm:"id"`
	DurationSeconds *int64 `json:"durationSeconds,omitempty" gorm:"duration_seconds"`
	// ExternalId      *string `json:"externalId,omitempty"`
	// Policy          *string `json:"policy,omitempty"`
	RoleArn         *string `json:"roleArn,omitempty" gorm:"role_arn"`
	RoleSessionName *string `json:"roleSessionName,omitempty" gorm:"role_session_name"`
	Dir             *string `json:"dir,omitempty" gorm:"dir"`
}

func (d *AssumeRole) TableName() string {
	return "driver_assume_role"
}

func NewDriver(userId int64, provider, bucket, endpoint, key, secret, style string) *Driver {
	return &Driver{
		_id:      primitive.NewObjectID(),
		UserId:   userId,
		Provider: provider,
		Bucket:   bucket,
		Endpoint: endpoint,
		Key:      key,
		Secret:   secret,
		Style:    style,
		Status:   constant.ENABLE,
		Created:  gowk.Now(),
		Updated:  gowk.Now(),
	}
}

type STS struct {
	AccessKeyId     string `json:"accessKeyId"`
	AccessKeySecret string `json:"accessKeySecret"`
	StsToken        string `json:"stsToken"`
	Bucket          string `json:"bucket"`
}
