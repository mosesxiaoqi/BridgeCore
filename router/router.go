package router

import (
	"eva-bridge-evm-go/router/routers"

	"github.com/chenjiandongx/ginprom"
	"github.com/gin-contrib/cors"
	"github.com/gin-contrib/pprof"
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func Init(ginEngine *gin.Engine) {
	// 跨域
	ginEngine.Use(cors.New(cors.Config{
		AllowAllOrigins:  true,
		AllowMethods:     []string{"*"},
		AllowHeaders:     []string{"*"},
		AllowCredentials: false,
	}))

	ginEngine.Use(gin.Logger(), gin.Recovery())

	initGinPprof(ginEngine)
	initGinPrometheus(ginEngine)

	v1 := ginEngine.Group("api/eva/v1")
	// 回调
	routers.Index(v1)

}

func initGinPprof(ginEngine *gin.Engine) {
	pprof.Register(ginEngine)
}

func initGinPrometheus(ginEngine *gin.Engine) {
	ginEngine.Use(ginprom.PromMiddleware(nil))
	ginEngine.GET("/metrics", ginprom.PromHandler(promhttp.Handler()))
}
