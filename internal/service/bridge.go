package service

import (
	"context"
	"encoding/json"
	"eva-bridge-evm-go/api"
	v1 "eva-bridge-evm-go/api/v1"
	"eva-bridge-evm-go/internal/config"
	"eva-bridge-evm-go/internal/dao"
	"eva-bridge-evm-go/internal/log"
	"eva-bridge-evm-go/internal/model"
	"fmt"
	log2 "log"
	"strconv"
	"strings"

	"github.com/bwmarrin/snowflake"
	"github.com/segmentio/kafka-go"
)

var Bridge = sBridge{}

type sBridge struct{}
type AOutboxRow struct {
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

func (s *sBridge) GetOrder(in v1.OrderReq) (v1.OrderResp, error) {
	offset := in.Size * (in.Page - 1)
	limit := in.Size
	order, count, err := dao.BridgeDao.QueryOrder(in.Account, limit, offset)
	pagination := api.NewPagination(count, in.Size, in.Page)

	if err != nil {
		log.Logger.Errorf("getOrder err: %s", err.Error())
		return v1.OrderResp{
			List:       []v1.Order{},
			Pagination: pagination,
		}, nil
	}
	if order == nil {
		return v1.OrderResp{
			List:       []v1.Order{},
			Pagination: pagination,
		}, nil
	}
	return v1.OrderResp{
		List:       order,
		Pagination: pagination,
	}, nil
}
func (s *sBridge) QueryTokenConf(in v1.TokenConfReq) (v1.TokenConfResp, error) {
	offset := in.Size * (in.Page - 1)
	limit := in.Size
	order, count, err := dao.BridgeDao.QueryTokenConf(limit, offset)
	pagination := api.NewPagination(count, in.Size, in.Page)

	if err != nil {
		log.Logger.Errorf("QueryTokenConf err: %s", err.Error())
		return v1.TokenConfResp{
			List:       []v1.TokenConf{},
			Pagination: pagination,
		}, nil
	}
	if order == nil {
		return v1.TokenConfResp{
			List:       []v1.TokenConf{},
			Pagination: pagination,
		}, nil
	}
	return v1.TokenConfResp{
		List:       order,
		Pagination: pagination,
	}, nil
}

func (s *sBridge) GerOrderId() (int64, error) {
	node, err := snowflake.NewNode(1)
	if err != nil {
		fmt.Println(err)
		log.Logger.Errorf("GerOrderId 获取id失败: %s", err.Error())

		return 0, err
	}

	// 生成一个ID
	id := node.Generate()
	return id.Int64(), nil
}

func (s *sBridge) ClaimWD(in v1.ClaimWDReq, ctx context.Context) error {
	// 调用bridge合约

	in.Account = config.Manager.Config.Secret.AmaxContractConfig.ContractConfig.ClaimContract
	in.Actor = config.Manager.Config.Secret.AmaxContractConfig.OracleAdmin
	api, txOpts, err := GetApi(ctx)
	if err != nil {
		log.Logger.Errorf("ClaimWD 获取api失败: %s", err.Error())
		return err
	}

	tx := ClaimWD(in, txOpts)
	if tx == nil {
		log.Logger.Errorf("ClaimWD上链失败")
		return nil
	}
	log2.Printf("[processor] ClaimWD tx=%+v", tx)

	amaxApi := &model.AmaxApi{
		Api:          api,
		TxOpts:       txOpts,
		Tx:           tx,
		AdminAccount: in.Actor,
	}

	_, err = RetryPush(ctx, amaxApi)
	if err != nil {
		log.Logger.Errorf("ClaimWD上链重试失败: %s", err.Error())
		return err
	}
	return nil

}

func (s *sBridge) UpdateOrderStatus(ctx context.Context) error {
	//获取不可逆区块
	irreversible, err := dao.BridgeDao.QueryFillStatus()

	if err != nil {
		log.Logger.Errorf("UpdateOrderStatus err: %s", err.Error())
	}
	//查询不可逆区块之前的交易
	wd, err := dao.BridgeDao.QueryClaimWD(irreversible)
	if err != nil {
		log.Logger.Errorf("UpdateOrderStatus err: %s", err.Error())
	}
	brokers := config.Manager.Config.Secret.EvaContractConfig.KafkaBrokers
	// 用一个 writer，动态改 Topic 时每条 message 里设置 Topic
	w := &kafka.Writer{
		Addr:         kafka.TCP(strings.Split(brokers, ",")...),
		Topic:        "events.bridge",
		Balancer:     &kafka.LeastBytes{},
		RequiredAcks: kafka.RequireAll,
		Async:        false,
		// 不设置 Topic（我们按每条记录指定）
	}
	defer w.Close()

	// 发送到 Kafka
	msgs := make([]kafka.Message, 0, len(wd))
	for i := range wd {
		//TODO发送消息
		var r AOutboxRow
		r.Order_id = strconv.FormatInt(wd[i].OrderId, 10)
		r.Topic = "0xb0ecf14e184effded5473bba77dcfab32b094b77ac1fbb36beec2aef55587970" // TopicWithdraw
		r.Key = "amax-claimwd"
		r.Source_chain_id = wd[i].FromChainId
		r.ChainID = 12248
		r.From_account = " "
		r.To_account = " "
		r.Quantity = " "
		r.Quantity_symbol = "AMAX"
		r.Quantity_precision = 18

		valueBytes, err := json.Marshal(r)
		if err != nil {
			log2.Printf("[serivce] marshal outbox wd err: %v", err)
			continue
		}
		msgs = append(msgs, kafka.Message{
			Key:   []byte(r.Key),
			Value: valueBytes,
		})
		log2.Printf("[dispatcher] new kafka msg key=%s value=%s", r.Key, string(valueBytes))

		//更改数据库状态
		updateErr := dao.BridgeDao.UpdateClaimWDStatus(wd[i].OrderId)
		if updateErr != nil {
			log.Logger.Errorf("UpdateOrderStatus err: %s ,%s need manual handle", updateErr.Error(), wd[i].OrderId)
		}

	}
	if err := w.WriteMessages(ctx, msgs...); err != nil {
		log2.Printf("[dispatcher] write messages err: %v", err)
	}
	return err
}
