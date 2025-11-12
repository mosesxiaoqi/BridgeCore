package v1

import (
	"eva-bridge-evm-go/api"
	"github.com/shopspring/decimal"
)

type OrderReq struct {
	Account string `json:"account" form:"account"`
	api.PageReq
}
type Order struct {
	FromAccount       string          `json:"from_account"`
	ToAccount         string          `json:"to_account"`
	Quantity          decimal.Decimal `json:"quantity"`
	QuantitySymbol    string          `json:"quantity_symbol"`
	Side              string          `json:"side"`
	Status            int8            `json:"status"`
	CreatedTime       int64           `json:"created_time"`
	SourceChainId     int64           `json:"source_chain_id"`
	TargetChainId     int64           `json:"target_chain_id"`
	QuantityPrecision int64           `json:"quantity_precision"`
}

type OrderResp struct {
	List       []Order         `json:"list"`
	Pagination *api.Pagination `json:"pagination"`
}
type TokenConfReq struct {
	api.PageReq
}
type TokenConf struct {
	InSym            string          `json:"in_sym"`
	InContract       string          `json:"in_contract"`
	BaseFee          decimal.Decimal `json:"base_fee"`
	BaseFeeSymbol    string          `json:"base_fee_symbol"`
	BaseFeePrecision int8            `json:"base_fee_precision"`
	FeeRate          int16           `json:"fee_rate"`
}

type TokenConfResp struct {
	List       []TokenConf     `json:"list"`
	Pagination *api.Pagination `json:"pagination"`
}

type ClaimWD struct {
	OrderId          int64  `json:"order_id"`
	Status           int8   `json:"status"`
	FromChainId      int64  `json:"from_chain_id"`
	ExpectedContract string `json:"expected_contract"`
}
