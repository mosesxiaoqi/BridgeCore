package events

import (
	"context"
	"strings"
	"time"
)

// ======================= 事 件 模 型 & 路 由 =======================

type OutboxRow struct {
	Order_id           string `json:"order_id"`
	Topic              string `json:"Topic"`
	Key                string `json:"Key"`
	Source_chain_id    int64  `json:"source_chain_id"`
	ChainID            int64  `json:"ChainID"`
	From_account       string `json:"from_account"`
	To_account         string `json:"to_account"`
	Quantity           string `json:"quantity"`
	Quantity_symbol    string `json:"quantity_symbol"`
	Quantity_precision int    `json:"quantity_precision"`
}

// 业务事件封装：包含 Kafka 元信息
type BizEvent struct {
	Topic      string
	Key        string
	Raw        []byte
	Payload    OutboxRow
	ReceivedAt time.Time
}

// 事件处理器接口
type Handler interface {
	Handle(ctx context.Context, ev BizEvent) error
	Name() string
}

// 路由：根据 topic0（事件签名哈希）分发到不同 Handler
type Router struct {
	// map[topic0Hex]Handler
	handlers map[string]Handler
	// fallback：没有命中的处理器
	defaultHandler Handler
}

func NewRouter() *Router {
	return &Router{
		handlers: map[string]Handler{},
	}
}

func (r *Router) Register(topic0 string, h Handler) {
	r.handlers[strings.ToLower(topic0)] = h
}

func (r *Router) SetDefault(h Handler) {
	r.defaultHandler = h
}

func (r *Router) Route(ev BizEvent) Handler {
	if h, ok := r.handlers[strings.ToLower(ev.Payload.Topic)]; ok {
		return h
	}
	return r.defaultHandler
}
