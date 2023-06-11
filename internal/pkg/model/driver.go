package model

import (
	"context"
	"errors"

	"github.com/iautre/gowk"
	"github.com/iautre/gowk/conf"
	"github.com/iautre/imgcloud/internal/pkg/constant"
	"github.com/iautre/imgcloud/internal/pkg/types"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type Driver struct {
	Id          primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	UserId      string             `json:"-" bson:"userId"`
	Provider    string             `json:"provider" bson:"provider"`
	Bucket      string             `json:"bucket" bson:"bucket"`
	Region      string             `json:"region" bson:"region"`
	Endpoint    string             `json:"endpoint" bson:"endpoint"`
	STSEndpoint string             `json:"stsEndpoint" bson:"stsEndpoint"`
	Key         string             `json:"key" bson:"key"`
	Secret      string             `json:"secret" bson:"secret"`
	Dir         string             `json:"dir" bson:"dir"`
	Style       string             `json:"style" bson:"style"`
	AssumeRole  *AssumeRole        `json:"assumeRole" bson:"assumeRole"`
	Status      types.Status       `json:"status" bson:"status"`
	Created     gowk.Time          `json:"created" bson:"created"`
	Updated     gowk.Time          `json:"updated" bson:"updated"`
}
type AssumeRole struct {
	DurationSeconds *int64 `json:"durationSeconds,omitempty"`
	// ExternalId      *string `json:"externalId,omitempty"`
	// Policy          *string `json:"policy,omitempty"`
	RoleArn         *string `json:"roleArn,omitempty"`
	RoleSessionName *string `json:"roleSessionName,omitempty"`
	Dir             *string `json:"dir,omitempty"`
}

func (d *Driver) Database() string {
	return conf.Mongo.Name
}
func (d *Driver) Table() string {
	return "driver"
}
func (d *Driver) Collection() *mongo.Collection {
	return gowk.DBs[*mongo.Client]().Database(d.Database()).Collection(d.Table())
}

func NewDriver(userId, provider, bucket, endpoint, key, secret, style string) *Driver {
	return &Driver{
		Id:       primitive.NewObjectID(),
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

func (d *Driver) Add(ctx context.Context) error {
	//先检查有没有
	cursor, err := d.Collection().Find(ctx, bson.M{"userId": d.UserId, "bucket": d.Bucket})
	if err != nil {
		return err
	}
	if cursor.Next(ctx) {
		return errors.New("已存在")
	}
	//插入
	_, err = d.Collection().InsertOne(ctx, d)
	return err
}

func (d *Driver) GetById(ctx context.Context, id string) (*Driver, error) {
	_id, _ := primitive.ObjectIDFromHex(id)
	err := d.Collection().FindOne(ctx, bson.M{"_id": _id}).Decode(d)
	return d, err
}

type STS struct {
	AccessKeyId     string `json:"accessKeyId"`
	AccessKeySecret string `json:"accessKeySecret"`
	StsToken        string `json:"stsToken"`
	Bucket          string `json:"bucket"`
}
