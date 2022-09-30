package service

import (
	"github.com/gin-gonic/gin"
)

type Account struct {
}

func NewAccount() *Account {
	return &Account{}
}

func (a *Account) CheckByUsernameAndPassword(username string, password string) (string, bool) {
	if username == "abcd" && password == "123456" {
		return "aaaaaa", false
	}
	return "", false
}
func (a *Account) CheckApiKey(key string) (string, bool) {
	if key == "abcd" {
		return "aaaaaa", true
	}
	return "", true
}

func (a *Account) Login(ctx *gin.Context) {

}
