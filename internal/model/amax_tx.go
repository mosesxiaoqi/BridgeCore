package model

import "github.com/armoniax/eos-go"

type AmaxApi struct {
	Api          *eos.API         `json:"api"`
	TxOpts       *eos.TxOptions   `json:"txOpts"`
	Tx           *eos.Transaction `json:"tx"`
	AdminAccount string           `json:"admin_account"` // 操作合约的账号
}
