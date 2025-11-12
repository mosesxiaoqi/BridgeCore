package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Base struct {
}

type Response struct {
	Msg  string      `json:"msg"`
	Code int         `json:"code"`
	Data interface{} `json:"data"`
}

func (c *Base) Error(ctx *gin.Context, text string, errCode int) {
	ctx.JSON(http.StatusOK, &Response{
		Msg:  text,
		Code: errCode,
		Data: "",
	})
}

func (c *Base) Ok(ctx *gin.Context, res interface{}) {
	ctx.JSON(http.StatusOK, &Response{
		Msg:  "success",
		Code: 200,
		Data: res,
	})
}
