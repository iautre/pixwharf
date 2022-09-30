package middleware

import (
	"fmt"
	"strings"

	"github.com/dgrijalva/jwt-go"
	"github.com/gin-gonic/gin"
	"github.com/iautre/gowk"
)

type AuthType string

const (
	Basic, Brear, Api AuthType = "basic", "brear", "api"
)
const (
	A_ID, U_ID string = "A_ID", "U_ID"
)

func (a AuthType) toString() string {
	return fmt.Sprint(a)
}

type AuthConfig struct {
	AuthType      []AuthType
	AuthInterface AuthInterface
	KeyName       string
	JwtSecret     []byte
}

type AuthInterface interface {
	CheckByUsernameAndPassword(username string, password string) (string, bool)
	CheckApiKey(key string) (string, bool)
}

func New(ai AuthInterface, keyName string, jwtSecret []byte, at ...AuthType) *AuthConfig {
	return &AuthConfig{
		AuthType:      at,
		AuthInterface: ai,
		KeyName:       keyName,
		JwtSecret:     jwtSecret,
	}
}

func AuthMiddleware(ac *AuthConfig) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		authorization := ctx.Request.Header.Get(gowk.AUTHORIZATION)
		if authorization != "" {
			authorizations := strings.Split(authorization, " ")
			tokenType := strings.ToLower(authorizations[0])
			if has := checkAuthType(ac.AuthType, tokenType); has {
				token := strings.Join(authorizations[1:], " ")
				switch tokenType {
				case Basic.toString(): //基础认证
					username, password, ok := ctx.Request.BasicAuth()
					if !ok {
						gowk.Panic(gowk.ERR_AUTH, "获取认证信息异常")
					}
					id, ok := ac.AuthInterface.CheckByUsernameAndPassword(username, password)
					if !ok {
						gowk.Panic(gowk.ERR_AUTH, "校验失败")
					}
					//校验成功
					ctx.Set(U_ID, id)
					ctx.Next()
					return
				case Brear.toString():
					claim, err := jwt.ParseWithClaims(token, &jwt.StandardClaims{}, func(token *jwt.Token) (interface{}, error) {
						return ac.JwtSecret, nil
					})
					if err != nil {
						if ve, ok := err.(*jwt.ValidationError); ok {
							// ValidationErrorMalformed是一个uint常量，表示token不可用
							if ve.Errors&jwt.ValidationErrorMalformed != 0 {
								gowk.Panic(gowk.ERR_AUTH, "token不可用")
								// ValidationErrorExpired表示Token过期
							} else if ve.Errors&jwt.ValidationErrorExpired != 0 {
								gowk.Panic(gowk.ERR_AUTH, "token过期")
								// ValidationErrorNotValidYet表示无效token
							} else if ve.Errors&jwt.ValidationErrorNotValidYet != 0 {
								gowk.Panic(gowk.ERR_AUTH, "无效的token")
							} else {
								gowk.Panic(gowk.ERR_AUTH, "token不可用")
							}
						}
						gowk.Panic(gowk.ERR_AUTH, "token失败")
					}
					claims, ok := claim.Claims.(*jwt.StandardClaims)
					if !ok || !claim.Valid {
						gowk.Panic(gowk.ERR_AUTH, "校验失败了")
					}
					//校验成功了
					ctx.Set(U_ID, claims.Id)
					ctx.Next()
				default:
				}
			}
		}
		if has := checkAuthType(ac.AuthType, Api.toString()); has {
			key := ctx.Request.Header.Get(ac.KeyName)
			if key == "" {
				key = ctx.Query(ac.KeyName)
			}
			id, ok := ac.AuthInterface.CheckApiKey(key)
			if !ok {
				gowk.Panic(gowk.ERR_AUTH, "校验失败")
			}
			//校验成功
			ctx.Set(A_ID, id)
			ctx.Next()
			return
		}
		gowk.Panic(gowk.ERR_AUTH, "校验失败")
	}
}

func checkAuthType(ats []AuthType, tokenType string) bool {
	for _, v := range ats {
		if tokenType == v.toString() {
			return true
		}
	}
	return false
}
