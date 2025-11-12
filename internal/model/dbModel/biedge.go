package dbModel

import "time"

type Order struct {
	ID        int64      `json:"id" gorm:"primary_key"`
	ChainName string     `json:"chain_name" gorm:"chain_name"`
	RpcUrl    string     `json:"rpc_url" gorm:"rpc_url"`
	WsUrl     string     `json:"ws_url" gorm:"ws_url"`
	Sort      int        `json:"sort" gorm:"sort"`
	Status    int        `json:"status" gorm:"status"`
	Network   int        `json:"network" gorm:"network"` // 网络
	MemoZh    string     `json:"memo_zh" gorm:"memo_zh"`
	MemoEn    string     `json:"memo_en" gorm:"memo_en"`
	CreatedAt time.Time  `json:"created_at" gorm:"created_at"`
	UpdatedAt time.Time  `json:"updated_at" gorm:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at" gorm:"deleted_at"`
}

func (t Order) TableName() string {
	return "chain_config"
}
