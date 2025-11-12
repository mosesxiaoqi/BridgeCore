package model

import "github.com/shopspring/decimal"

type Order struct {
	FromAccount    string          `json:"from_account"`
	ToAccount      string          `json:"to_account"`
	Quantity       decimal.Decimal `json:"quantity"`
	QuantitySymbol string          `json:"quantity_symbol"`
	Side           string          `json:"side"`
	Status         int8            `json:"status"`
	CreatedTime    int64           `json:"created_time"`
}
