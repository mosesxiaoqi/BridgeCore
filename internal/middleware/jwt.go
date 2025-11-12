package middleware

import (
	"crypto/rsa"
	"errors"
	"eva-bridge-evm-go/internal/config"
	"eva-bridge-evm-go/internal/core/redis"
	"eva-bridge-evm-go/internal/model"
	"fmt"
	"log"
	"math"
	"net/http"
	"os"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt"
)

const TokenRedisKeyPrefix = "starnest_token:"

type MapClaims map[string]interface{}

type GinJWTMiddleware struct {
	Realm string

	// signing algorithm - possible values are HS256, HS384, HS512
	// Optional, default is HS256.
	SigningAlgorithm string

	// Secret key used for signing.
	Key []byte

	// Duration that a jwt token is valid. Optional, defaults to one hour.
	TTL time.Duration

	// This field allows clients to refresh their token until MaxRefresh has passed.
	// Note that clients can refresh their token in the last moment of MaxRefresh.
	// This means that the maximum validity timespan for a token is MaxRefresh + Timeout.
	// Optional, defaults to 0 meaning not refreshable.
	RefreshTTL time.Duration

	// Callback function that should perform the authentication of the user based on userID and
	// password. Must return true on success, false on failure. Required.
	// Option return user data, if so, user data will be stored in Claim Array.
	Authenticator func(ctx *gin.Context) (map[string]interface{}, error)

	// Callback function that should perform the authorization of the authenticated user. Called
	// only after an authentication success. Must return true on success, false on failure.
	// Optional, default to success.
	Authorizator func(data interface{}, ctx *gin.Context) bool

	// Callback function that will be called during login.
	// Using this function it is possible to add additional payload data to the webtoken.
	// The data is then made available during requests via c.Get("JWT_PAYLOAD").
	// Note that the payload is not encrypted.
	// The attributes mentioned on jwt.io can't be used as keys for the map.
	// Optional, by default no additional data will be set.
	PayloadFunc func(data interface{}) MapClaims

	// User can define own LoginResponse func.
	LoginResponse func(ctx *gin.Context, code int, token string, expire time.Time)

	// User can define own RefreshResponse func.
	RefreshResponse func(ctx *gin.Context, code int, token string, expire time.Time)

	// Set the identity handler function
	IdentityHandler func(claims jwt.MapClaims) interface{}

	// TokenLookup is a string in the form of "<source>:<name>" that is used
	// to extract token from the request.
	// Optional. Default value "header:Authorization".
	// Possible values:
	// - "header:<name>"
	// - "query:<name>"
	// - "cookie:<name>"
	TokenLookup string

	// TokenHeadName is a string in the header. Default value is "Bearer"
	TokenHeadName string

	// TimeFunc provides the current time. You can override it to use another time value. This is useful for testing or if your server uses a different time zone than your tokens.
	TimeFunc func() time.Time

	TimeFmt string

	// Private key file for asymmetric algorithms
	PrivKeyFile string

	// Public key file for asymmetric algorithms
	PubKeyFile string

	// Private key
	privKey *rsa.PrivateKey

	// Public key
	pubKey *rsa.PublicKey

	// Optionally return the token as a cookie
	SendCookie bool

	// Allow insecure cookies for development over http
	SecureCookie bool

	// Enable black list
	EnableBlackList bool

	// 检测token是否在黑名单中
	TokenInBlackList func(token string) bool
}

var (
	// ErrMissingRealm indicates Realm name is required
	ErrMissingRealm = errors.New("realm is missing")

	// ErrMissingSecretKey indicates Secret key is required
	ErrMissingSecretKey = errors.New("secret key is required")

	// ErrForbidden when HTTP status 403 is given
	ErrForbidden = errors.New("token verification failure")

	// ErrMissingAuthenticatorFunc indicates Authenticator is required
	ErrMissingAuthenticatorFunc = errors.New("ginJWTMiddleware.Authenticator func is undefined")

	// ErrFailedTokenCreation indicates JWT Token failed to create, reason unknown
	ErrFailedTokenCreation = errors.New("token create failure")

	// ErrExpiredToken indicates JWT token has expired. Can't refresh.
	ErrExpiredToken = errors.New("token is expired")

	// ErrEmptyAuthHeader can be thrown if authing with a HTTP header, the Auth header needs to be set
	ErrEmptyAuthHeader = errors.New("auth header is empty")

	// ErrInvalidAuthHeader indicates auth header is invalid, could for example have the wrong Realm name
	ErrInvalidAuthHeader = errors.New("auth header is invalid")

	// ErrEmptyQueryToken can be thrown if authing with URL Query, the query token variable is empty
	ErrEmptyQueryToken = errors.New("query token is empty")

	// ErrEmptyCookieToken can be thrown if authing with a cookie, the token cokie is empty
	ErrEmptyCookieToken = errors.New("cookie token is empty")

	// ErrInvalidSigningAlgorithm indicates signing algorithm is invalid, needs to be HS256, HS384, HS512, RS256, RS384 or RS512
	ErrInvalidSigningAlgorithm = errors.New("invalid signing algorithm")

	// ErrNoPrivKeyFile indicates that the given private key is unreadable
	ErrNoPrivKeyFile = errors.New("private key file unreadable")

	// ErrNoPubKeyFile indicates that the given public key is unreadable
	ErrNoPubKeyFile = errors.New("public key file unreadable")

	// ErrInvalidPrivKey indicates that the given private key is invalid
	ErrInvalidPrivKey = errors.New("private key invalid")

	// ErrInvalidPubKey indicates the the given public key is invalid
	ErrInvalidPubKey = errors.New("public key invalid")
)

func (mw *GinJWTMiddleware) privateKey() error {
	keyData, err := os.ReadFile(mw.PrivKeyFile)
	if err != nil {
		return ErrNoPrivKeyFile
	}
	key, err := jwt.ParseRSAPrivateKeyFromPEM(keyData)
	if err != nil {
		return ErrInvalidPrivKey
	}
	mw.privKey = key
	return nil
}

func (mw *GinJWTMiddleware) publicKey() error {
	keyData, err := os.ReadFile(mw.PubKeyFile)
	if err != nil {
		return ErrNoPubKeyFile
	}
	key, err := jwt.ParseRSAPublicKeyFromPEM(keyData)
	if err != nil {
		return ErrInvalidPubKey
	}
	mw.pubKey = key
	return nil
}

func (mw *GinJWTMiddleware) readKeys() error {
	err := mw.privateKey()
	if err != nil {
		return err
	}
	err = mw.publicKey()
	if err != nil {
		return err
	}
	return nil
}

func (mw *GinJWTMiddleware) usingPublicKeyAlgo() bool {
	switch mw.SigningAlgorithm {
	case "RS256", "RS512", "RS384":
		return true
	}
	return false
}

// MiddlewareInit initialize jwt configs.
func (mw *GinJWTMiddleware) MiddlewareInit() error {

	if mw.TokenLookup == "" {
		mw.TokenLookup = "header:Authorization"
	}

	if mw.SigningAlgorithm == "" {
		mw.SigningAlgorithm = "HS256"
	}

	if mw.TTL == 0 {
		mw.TTL = time.Hour
	}

	if mw.TimeFunc == nil {
		mw.TimeFunc = time.Now
	}

	if mw.TimeFmt == "" {
		//mw.TimeFmt = "2006-01-02 15:04:05"
		mw.TimeFmt = time.RFC3339
	}

	mw.TokenHeadName = strings.TrimSpace(mw.TokenHeadName)
	if len(mw.TokenHeadName) == 0 {
		mw.TokenHeadName = "Bearer"
	}

	if mw.Authorizator == nil {
		mw.Authorizator = func(data interface{}, c *gin.Context) bool {
			return true
		}
	}

	if mw.LoginResponse == nil {
		mw.LoginResponse = func(ctx *gin.Context, code int, token string, expire time.Time) {
			ctx.JSON(http.StatusOK, gin.H{
				"code": http.StatusOK,
				"data": map[string]interface{}{
					"token":  token,
					"expire": expire.Format(mw.TimeFmt),
				},
			})
		}
	}

	if mw.RefreshResponse == nil {
		mw.RefreshResponse = func(c *gin.Context, code int, token string, expire time.Time) {
			c.JSON(http.StatusOK, gin.H{
				"code": http.StatusOK,
				"data": map[string]interface{}{
					"token":  token,
					"expire": expire.Format(mw.TimeFmt),
				},
			})
		}
	}

	if mw.IdentityHandler == nil {
		mw.IdentityHandler = func(claims jwt.MapClaims) interface{} {
			return claims["id"]
		}
	}

	if mw.Realm == "" {
		return ErrMissingRealm
	}

	if mw.usingPublicKeyAlgo() {
		return mw.readKeys()
	}

	if mw.TokenInBlackList == nil {
		if mw.EnableBlackList {
			mw.TokenInBlackList = func(token string) bool {
				in, _ := redis.RedisDB.Client.Exists("BL:" + token).Result()
				return in > 0
			}
		} else {
			mw.TokenInBlackList = func(token string) bool {
				return false
			}
		}
	}

	if mw.Key == nil {
		jwtSecret := config.Manager.Config.Secret.JwtKey
		if jwtSecret != "" {
			mw.Key = []byte(jwtSecret)
		} else {
			return ErrMissingSecretKey
		}
	}
	return nil
}

// MiddlewareFunc makes GinJWTMiddleware implement the Middleware interface.
func (mw *GinJWTMiddleware) MiddlewareFunc() gin.HandlerFunc {
	if err := mw.MiddlewareInit(); err != nil {
		return func(ctx *gin.Context) {
			mw.unAuthorized(ctx, http.StatusOK, err)
		}
	}

	return func(ctx *gin.Context) {
		mw.middlewareImpl(ctx)
	}
}

func (mw *GinJWTMiddleware) middlewareImpl(ctx *gin.Context) {
	token, err := mw.parseToken(ctx)
	if err != nil {
		mw.unAuthorized(ctx, http.StatusUnauthorized, err)
		return
	}

	claims := token.Claims.(jwt.MapClaims)

	id := mw.IdentityHandler(claims)
	ctx.Set("JWT_PAYLOAD", claims)
	ctx.Set("userID", id)

	if !mw.Authorizator(id, ctx) {
		mw.unAuthorized(ctx, http.StatusForbidden, ErrForbidden)
		return
	}

	ctx.Next()
}

// LoginHandler can be used by clients to get a jwt token.
// Payload needs to be json in the form of {"username": "USERNAME", "password": "PASSWORD"}.
// Reply will be of the form {"token": "TOKEN"}.
func (mw *GinJWTMiddleware) LoginHandler(ctx *gin.Context) {

	// Initial middleware default setting.
	if err := mw.MiddlewareInit(); err != nil {
		mw.unAuthorized(ctx, http.StatusOK, err)
		return
	}

	if mw.Authenticator == nil {
		mw.unAuthorized(ctx, http.StatusOK, ErrMissingAuthenticatorFunc)
		return
	}

	data, err := mw.Authenticator(ctx)
	if err != nil {
		if mw.isApiErr(err) {
			var apiErr model.Error
			errors.As(err, &apiErr)
			mw.unAuthorized(ctx, http.StatusOK, apiErr)
		} else {
			mw.unAuthorized(ctx, http.StatusUnauthorized, err)
		}
		return
	}

	// Create the token
	token := jwt.New(jwt.GetSigningMethod(mw.SigningAlgorithm))
	claims := token.Claims.(jwt.MapClaims)

	if mw.PayloadFunc != nil {
		for key, value := range mw.PayloadFunc(data) {
			claims[key] = value
		}
	}

	if claims["id"] == nil {
		if userID, ok := data["id"]; ok {
			claims["id"] = userID
		}
	}

	if claims["role_id"] == nil {
		if roleID, ok := data["role_id"]; ok {
			claims["role_id"] = roleID
		}
	}
	expire := mw.TimeFunc().Add(mw.TTL).UTC()
	claims["exp"] = expire.Unix()
	claims["orig_iat"] = mw.TimeFunc().Unix()
	tokenString, err := mw.signedString(token)

	if err != nil {
		mw.unAuthorized(ctx, http.StatusUnauthorized, ErrFailedTokenCreation)
		return
	}

	// set cookie
	if mw.SendCookie {
		maxAge := int(expire.Unix() - time.Now().Unix())
		ctx.SetCookie(
			"JWTToken",
			tokenString,
			maxAge,
			"/",
			"",
			mw.SecureCookie,
			true,
		)
	}

	// set old token into blacklist and save new token to redis
	//userKey := strconv.Itoa(int(claims["id"].(uint64)))
	userKey := fmt.Sprintf("%v", claims["id"])
	rk := TokenRedisKeyPrefix + userKey
	PutJWT2BL(userKey)
	redis.RedisDB.Client.Set(rk, tokenString, mw.TTL)

	mw.LoginResponse(ctx, http.StatusOK, tokenString, expire)
}

// RefreshHandler can be used to refresh a token. The token still needs to be valid on refresh.
// Shall be put under an endpoint that is using the GinJWTMiddleware.
// Reply will be of the form {"token": "TOKEN"}.
func (mw *GinJWTMiddleware) RefreshHandler(ctx *gin.Context) {
	token, err := mw.parseToken(ctx)

	if err != nil {
		if !mw.isJwtErr(err) || err.(*jwt.ValidationError).Errors != jwt.ValidationErrorExpired {
			mw.unAuthorized(ctx, http.StatusUnauthorized, err)
			return
		}
	}

	claims := token.Claims.(jwt.MapClaims)

	origIat := int64(claims["orig_iat"].(float64))

	if origIat < mw.TimeFunc().Add(-mw.RefreshTTL).Unix() {
		mw.unAuthorized(ctx, http.StatusUnauthorized, ErrExpiredToken)
		return
	}

	// Create the token
	newToken := jwt.New(jwt.GetSigningMethod(mw.SigningAlgorithm))
	newClaims := newToken.Claims.(jwt.MapClaims)

	for key := range claims {
		newClaims[key] = claims[key]
	}

	expire := mw.TimeFunc().Add(mw.TTL).UTC()
	newClaims["id"] = claims["id"]
	newClaims["role_id"] = claims["role_id"]
	newClaims["exp"] = expire.Unix()
	newClaims["orig_iat"] = origIat
	tokenString, err := mw.signedString(newToken)

	if err != nil {
		mw.unAuthorized(ctx, http.StatusUnauthorized, ErrFailedTokenCreation)
		return
	}

	if mw.EnableBlackList {
		passAt := time.Unix(int64(claims["exp"].(float64)), 0)
		if diffSec := time.Since(passAt); diffSec < 0 {
			s := math.Abs(diffSec.Seconds())
			t := time.Second * time.Duration(s)
			redis.RedisDB.Client.Set("BL:"+token.Raw, claims["id"], t)
		}
	}

	// set cookie
	if mw.SendCookie {
		maxAge := int(expire.Unix() - time.Now().UTC().Unix())
		ctx.SetCookie(
			"JWTToken",
			tokenString,
			maxAge,
			"/",
			"",
			mw.SecureCookie,
			true,
		)
	}

	// set old token into blacklist and save new token to redis
	userKey := strconv.Itoa(int(claims["id"].(float64)))
	roleKey := strconv.Itoa(int(claims["role_id"].(float64)))
	rk := TokenRedisKeyPrefix + userKey + ":" + roleKey
	redis.RedisDB.Client.Set(rk, tokenString, mw.TTL)

	mw.RefreshResponse(ctx, http.StatusOK, tokenString, expire)
}

// TokenGenerator method that clients can use to get a jwt token.
func (mw *GinJWTMiddleware) TokenGenerator(userID string, data MapClaims) (string, time.Time, error) {
	token := jwt.New(jwt.GetSigningMethod(mw.SigningAlgorithm))
	claims := token.Claims.(jwt.MapClaims)

	if mw.PayloadFunc != nil {
		for key, value := range mw.PayloadFunc(data) {
			claims[key] = value
		}
	}

	expire := mw.TimeFunc().UTC().Add(mw.TTL)
	claims["id"] = userID
	claims["exp"] = expire.Unix()
	claims["orig_iat"] = mw.TimeFunc().Unix()
	tokenString, err := mw.signedString(token)
	if err != nil {
		return "", time.Time{}, err
	}

	return tokenString, expire, nil
}

func (mw *GinJWTMiddleware) signedString(token *jwt.Token) (string, error) {
	var tokenString string
	var err error
	if mw.usingPublicKeyAlgo() {
		tokenString, err = token.SignedString(mw.privKey)
	} else {
		tokenString, err = token.SignedString(mw.Key)
	}
	if err == nil {
	}
	return tokenString, err
}

func (mw *GinJWTMiddleware) jwtFromHeader(ctx *gin.Context, key string) (string, error) {
	authHeader := ctx.Request.Header.Get(key)

	if authHeader == "" {
		return "", ErrEmptyAuthHeader
	}

	parts := strings.SplitN(authHeader, " ", 2)
	if !(len(parts) == 2 && parts[0] == mw.TokenHeadName) {
		return "", ErrInvalidAuthHeader
	}

	return parts[1], nil
}

func (mw *GinJWTMiddleware) jwtFromQuery(ctx *gin.Context, key string) (string, error) {
	token, has := ctx.GetQuery(key)

	if !has || token == "" {
		return "", ErrEmptyQueryToken
	}

	return token, nil
}

func (mw *GinJWTMiddleware) jwtFromCookie(ctx *gin.Context, key string) (string, error) {
	cookie, _ := ctx.Cookie(key)

	if cookie == "" {
		return "", ErrEmptyCookieToken
	}

	return cookie, nil
}

func (mw *GinJWTMiddleware) parseToken(ctx *gin.Context) (*jwt.Token, error) {
	var token string
	var err error

	parts := strings.Split(mw.TokenLookup, ":")
	token, err = mw.jwtFromHeader(ctx, parts[1])
	switch parts[0] {
	case "header":
		token, err = mw.jwtFromHeader(ctx, parts[1])
	case "query":
		token, err = mw.jwtFromQuery(ctx, parts[1])
	case "cookie":
		token, err = mw.jwtFromCookie(ctx, parts[1])
	}

	if err != nil {
		return nil, err
	}

	if mw.TokenInBlackList(token) {
		return nil, model.Error{
			Code: 4012,
			Err:  errors.New("the token is invalid. Please log in again"),
		}
	}

	return jwt.Parse(token, func(t *jwt.Token) (interface{}, error) {
		if jwt.GetSigningMethod(mw.SigningAlgorithm) != t.Method {
			return nil, ErrInvalidSigningAlgorithm
		}
		if mw.usingPublicKeyAlgo() {
			return mw.pubKey, nil
		}

		// save token string if vaild
		ctx.Set("JWT_TOKEN", token)

		return mw.Key, nil
	})
}

func (mw *GinJWTMiddleware) unAuthorized(ctx *gin.Context, code int, err error) {
	if mw.Realm == "" {
		mw.Realm = "Api jwt"
	}

	ctx.Header("WWW-Authenticate", "JWT realm="+mw.Realm)
	ctx.Abort()

	if mw.isJwtErr(err) && err.(*jwt.ValidationError).Errors == jwt.ValidationErrorExpired {
		ctx.JSON(code, gin.H{
			"code":    4011,
			"message": err.Error(),
		})
	} else if mw.isApiErr(err) {
		ctx.JSON(code, gin.H{
			"code":    err.(model.Error).Code,
			"message": err.Error(),
		})
	} else {
		ctx.JSON(code, gin.H{
			"code":    code,
			"message": err.Error(),
		})
	}
}

func (mw GinJWTMiddleware) isJwtErr(err error) bool {
	return reflect.TypeOf(err).String() == "*jwt.ValidationError"
}

func (mw GinJWTMiddleware) isApiErr(err error) bool {
	return reflect.TypeOf(err).String() == "exception.Error"
}

// ExtractClaims help to extract the JWT claims
func ExtractClaims(ctx *gin.Context) jwt.MapClaims {
	claims, exists := ctx.Get("JWT_PAYLOAD")
	if !exists {
		return make(jwt.MapClaims)
	}

	return claims.(jwt.MapClaims)
}

// PutJWT2BL 通过redis key pattern批量加黑名单
func PutJWT2BL(userPattern string) {
	redisKeyPattern := TokenRedisKeyPrefix + userPattern
	log.Printf("key pattern: %s", redisKeyPattern)
	keys, _ := redis.RedisDB.Client.Keys(redisKeyPattern).Result()
	var mw = GinJWTMiddleware{
		Realm:      "Pmt Rest Api",
		TTL:        time.Hour * 24,
		RefreshTTL: time.Hour * 24 * 7,
	}
	err := mw.MiddlewareInit()
	if err == nil {
		for i := 0; i < len(keys); i++ {
			log.Printf("key is %s", keys[i])
			tokenStr, _ := redis.RedisDB.Client.Get(keys[i]).Result()
			token, err := ParseToken(tokenStr, mw)
			if err == nil {
				claims := token.Claims.(jwt.MapClaims)
				passAt := time.Unix(int64(claims["exp"].(float64)), 0)
				if diffSec := time.Since(passAt); diffSec < 0 {
					s := math.Abs(diffSec.Seconds())
					t := time.Second * time.Duration(s)
					redis.RedisDB.Client.Set("BL:"+token.Raw, claims["id"], t)
				}
			}
			redis.RedisDB.Client.Del(keys[i])
		}
	} else {
		log.Printf("error: %s", err)
	}
}

// ParseToken 解析token string 为token struct
func ParseToken(token string, mw GinJWTMiddleware) (*jwt.Token, error) {
	return jwt.Parse(token, func(t *jwt.Token) (interface{}, error) {
		if jwt.GetSigningMethod(mw.SigningAlgorithm) != t.Method {
			return nil, ErrInvalidSigningAlgorithm
		}
		if mw.usingPublicKeyAlgo() {
			return mw.pubKey, nil
		}

		return mw.Key, nil
	})
}
