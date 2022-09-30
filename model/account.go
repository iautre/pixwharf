package model

import (
	"context"

	"github.com/iautre/gowk"
	"github.com/iautre/gowk/conf"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type Account struct {
	Key    string `json:"key" bson:"key"`
	Secret string `json:"secret" bson:"secret"`
}

func (f *Account) Database() string {
	return conf.Mongo.Name
}
func (f *Account) Table() string {
	return "account"
}
func (a *Account) Collection() *mongo.Collection {
	return gowk.DBs[*mongo.Client]().Database(a.Database()).Collection(a.Table())
}

func NewAccont() *Account {
	return &Account{}
}

func (a *Account) InitAccount() ([]*Account, error) {
	cursor, err := a.Collection().Find(context.TODO(), bson.D{{}})
	if err != err {
		return nil, err
	}
	var results []*Account
	if err = cursor.All(context.TODO(), &results); err != nil {
		return nil, err
	}
	return results, nil
}
