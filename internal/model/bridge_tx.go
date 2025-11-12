package model

type WithdrawRequest struct {
	Coin      string `json:"coin"`       // 币种代号
	Address   string `json:"Address"`    //提现地址
	Amount    string `json:"amount"`     //提现数额,【注意要提前乘以相应币种的decimal】, 例如提现1BTC， amount传100000000
	RequestId string `json:"request_id"` //提现申请Id 【确认您提现请求的唯一标识，应与您的用户提币行为一一对应，防止重发！！！大于等于18字符 小于等于120字符】
	Memo      string `json:"memo"`       //交易memo(在某些币种里面也叫tag), 当提现EOS, XRP, IOST等币时，根据情况传入
}
