package controller

import (
	v1 "eva-bridge-evm-go/api/v1"
	"eva-bridge-evm-go/internal/constant"
	"eva-bridge-evm-go/internal/global"
	"eva-bridge-evm-go/internal/log"
	"eva-bridge-evm-go/internal/service"
	"github.com/armoniax/eos-go"
	"github.com/gin-gonic/gin"
)

type cBridge struct {
	Base
}

var Bridge = &cBridge{}

func (c *cBridge) GetOrder(ctx *gin.Context) {

	req := v1.OrderReq{}
	if err := ctx.ShouldBindQuery(&req); err != nil {
		log.Logger.Warnf("params err: %s", err.Error())
		c.Error(ctx, constant.ParamsErrorMsg, constant.BindParamsError)
		return
	}
	list, err := service.Bridge.GetOrder(req)
	if err != nil {
		errmsg := global.GetErrMsg(constant.InternalError, "zh_CN", constant.InternalErrMsg)
		c.Error(ctx, errmsg, constant.InternalError)
		return
	}
	c.Ok(ctx, list)
}

func (c *cBridge) QueryTokenConf(ctx *gin.Context) {

	req := v1.TokenConfReq{}
	if err := ctx.ShouldBindQuery(&req); err != nil {
		log.Logger.Warnf("params err: %s", err.Error())
		c.Error(ctx, constant.ParamsErrorMsg, constant.BindParamsError)
		return
	}
	list, err := service.Bridge.QueryTokenConf(req)
	if err != nil {
		errmsg := global.GetErrMsg(constant.InternalError, "zh_CN", constant.InternalErrMsg)
		c.Error(ctx, errmsg, constant.InternalError)
		return
	}
	c.Ok(ctx, list)
}

func (c *cBridge) GerOrderId(ctx *gin.Context) {

	list, err := service.Bridge.GerOrderId()
	if err != nil {
		errmsg := global.GetErrMsg(constant.InternalError, "zh_CN", constant.InternalErrMsg)
		c.Error(ctx, errmsg, constant.InternalError)
		return
	}
	c.Ok(ctx, list)
}
func (c *cBridge) ClaimWD(ctx *gin.Context) {
	asset := eos.Asset{
		Amount: eos.Int64(1), // ⚠️ 注意：int64 最大值约 9e18，够用
		Symbol: eos.Symbol{
			Precision: uint8(8),
			Symbol:    "AMAX",
		},
	}

	// 2) 组装请求参数
	req := v1.ClaimWDReq{
		OrderId:          22,             // 订单ID（字符串/数值转字符串皆可）
		ToAddress:        "ad",           // 目标链地址
		ExpectedContract: "amax.token",   // AMAX 合约账号名
		Quantity:         asset.String(), // 资产，必须是合法 Asset 字符串
		FromChainId:      12248,          // 源链ID（比如 BSC testnet）
	}
	err := service.Bridge.ClaimWD(req, ctx)
	if err != nil {
		errmsg := global.GetErrMsg(constant.InternalError, "zh_CN", constant.InternalErrMsg)
		c.Error(ctx, errmsg, constant.InternalError)
		return
	}
	c.Ok(ctx, "ok")
}
