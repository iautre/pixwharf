package model

import (
	"github.com/iautre/gowk"
	"github.com/iautre/pixwharf/internal/pkg/constant"
	"github.com/iautre/pixwharf/internal/pkg/types"
)

type Driver struct {
	Id           uint64       `json:"id"`
	UserId       uint64       `json:"-"`
	Provider     string       `json:"provider"`
	Bucket       string       `json:"bucket"`
	Region       string       `json:"region"`
	Endpoint     string       `json:"endpoint"`
	STSEndpoint  string       `json:"stsEndpoint"`
	Key          string       `json:"key"`
	Secret       string       `json:"secret"`
	Dir          string       `json:"dir"`
	Style        string       `json:"style"`
	AssumeRoleId uint64       `json:"-"`
	AssumeRole   *AssumeRole  `json:"assumeRole" gorm:"-"`
	Status       types.Status `json:"status"`
	Domain       string       `json:"domain"`
	Cdn          string       `json:"cdn"`
	Created      *gowk.Time   `json:"created"`
	Updated      *gowk.Time   `json:"updated"`

	// 以下两项不是 driver 表的列，列表接口按 file 表实时聚合后填进来
	FileCount int64 `json:"fileCount"`
	TotalSize int64 `json:"totalSize"`
}

func (d *Driver) TableName() string {
	return "driver"
}

// DriverStat 单个驱动下的文件数与占用字节（实时聚合 file 表得到）
type DriverStat struct {
	FileCount int64 `json:"fileCount"`
	TotalSize int64 `json:"totalSize"`
}

type AssumeRole struct {
	Id              uint64 `json:"-"`
	DurationSeconds *int64 `json:"durationSeconds,omitempty"`
	// ExternalId      *string `json:"externalId,omitempty"`
	// Policy          *string `json:"policy,omitempty"`
	RoleArn         *string `json:"roleArn,omitempty"`
	RoleSessionName *string `json:"roleSessionName,omitempty"`
	Dir             *string `json:"dir,omitempty"`
}

func (d *AssumeRole) TableName() string {
	return "driver_assume_role"
}

func NewDriver(userId uint64, provider, bucket, endpoint, key, secret, style string, durationSeconds *int64, roleArn *string, roleSessionName *string) *Driver {
	return &Driver{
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
		AssumeRole: &AssumeRole{
			DurationSeconds: durationSeconds,
			RoleArn:         roleArn,
			RoleSessionName: roleSessionName,
		},
	}
}

type STS struct {
	AccessKeyId     string `json:"accessKeyId"`
	AccessKeySecret string `json:"accessKeySecret"`
	StsToken        string `json:"stsToken"`
	Bucket          string `json:"bucket"`
	TmpSecretId     string `json:"tmpSecretId,omitempty"`
	TmpSecretKey    string `json:"tmpSecretKey,omitempty"`
	SessionToken    string `json:"sessionToken,omitempty"`
	StartTime       int64  `json:"startTime,omitempty"`
	ExpiredTime     int64  `json:"expiredTime,omitempty"`
}
