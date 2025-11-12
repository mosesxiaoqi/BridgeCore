package middleware

//
//import (
//	"encoding/json"
//	"errors"
//	v1 "eva-bridge-evm-go/api/v1"
//	"eva-bridge-evm-go/internal/config"
//	"eva-bridge-evm-go/internal/constant"
//	"eva-bridge-evm-go/internal/log"
//	"net/http"
//	"strings"
//
//	"github.com/gin-gonic/gin"
//	"github.com/parnurzeal/gorequest"
//)
//
//func AccountAuth() gin.HandlerFunc {
//	return func(ctx *gin.Context) {
//		accountAuth(ctx)
//		ctx.Next()
//	}
//}
//
//func accountAuth(ctx *gin.Context) {
//	token, err := getToken(ctx)
//	if err != nil {
//		unAuthorized(ctx, http.StatusUnauthorized, err)
//		return
//	}
//
//	// 获取用户信息
//	user, err := getUserInfo(token)
//	if err != nil {
//		unAuthorized(ctx, http.StatusUnauthorized, err)
//		return
//	}
//
//	if user.Code != 0 || user.Data.Account == "" {
//		unAuthorized(ctx, http.StatusUnauthorized, errors.New(constant.AccountNotExistMsg))
//		return
//	}
//
//	ctx.Set(constant.ContextWalletAddress, user.Data.Account)
//}
//
//func getToken(ctx *gin.Context) (string, error) {
//	var token string
//
//	header := strings.Split("header:Authorization", ":")
//	authHeader := ctx.Request.Header.Get(header[1])
//
//	if authHeader == "" {
//		return "", ErrEmptyAuthHeader
//	}
//
//	parts := strings.SplitN(authHeader, " ", 2)
//	if !(len(parts) == 2 && parts[0] == "Bearer") {
//		return "", ErrInvalidAuthHeader
//	}
//
//	token = parts[1]
//
//	return token, nil
//}
//
//func unAuthorized(ctx *gin.Context, code int, err error) {
//	ctx.Abort()
//	ctx.JSON(code, gin.H{
//		"code":    code,
//		"message": err.Error(),
//	})
//}
//
//func getUserInfo(token string) (v1.User, error) {
//	request := gorequest.New()
//	infoUrl := config.Manager.Config.Public.AppUserInfo
//
//	_, body, errs := request.Get(infoUrl).Set("Authorization", "Bearer "+token).End()
//	if len(errs) > 0 {
//		log.Logger.Errorf("get user info, url: %s, error: %v", infoUrl, errs)
//
//		return v1.User{}, errors.New("get account failed")
//	}
//
//	var user v1.User
//
//	err := json.Unmarshal([]byte(body), &user)
//	if err != nil {
//		return v1.User{}, err
//	}
//
//	return user, nil
//}
