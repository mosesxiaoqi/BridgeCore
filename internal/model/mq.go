package model

type IMessage interface {
	GetTopic() string
	GetPackedTrx() string
	GetAccount() string
	GetData() TicketCancell
}

type TicketCancell struct {
	Account   string `json:"account"`    // 用户账号
	TicketId  string `json:"ticket_Id"`  // 门票id
	PackedTrx string `json:"packed_trx"` // 签名打包后的交易
}

type TicketCancellMsg struct {
	Topic string        `json:"topic"`
	Data  TicketCancell `json:"data"`
}

func (m TicketCancellMsg) GetTopic() string {
	return m.Topic
}

func (m TicketCancellMsg) GetPackedTrx() string {
	return m.Data.PackedTrx
}

func (m TicketCancellMsg) GetAccount() string {
	return m.Data.Account
}

func (m TicketCancellMsg) GetData() TicketCancell {
	return m.Data
}
