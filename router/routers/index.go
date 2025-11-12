package routers

import (
	"eva-bridge-evm-go/internal/controller"

	"github.com/gin-gonic/gin"
)

func Index(app *gin.RouterGroup) {
	api := app.Group("index")
	api.GET("/order_list", controller.Bridge.GetOrder)
	api.GET("/token_list", controller.Bridge.QueryTokenConf)
	api.GET("/order_id", controller.Bridge.GerOrderId)
	api.GET("/test", controller.Bridge.ClaimWD)

}
