package indexer

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log"
	"math"
	"math/big"
	"strings"
	"time"

	evm "eva-bridge-evm-go/evm"
	"eva-bridge-evm-go/internal/config"
	db "eva-bridge-evm-go/internal/indexer/db"
	events "eva-bridge-evm-go/internal/indexer/events"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	gethtypes "github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
)

type ScanConfig struct {
	RPCURL       string        // 节点rpc地址
	DBDSN        string        // 数据库连接字符串
	StartBlock   uint64        // 开始扫描的区块号
	ScanBatch    uint64        // 批量扫描的区块数
	PollInterval time.Duration // 扫描间隔时间
	ChainID      *big.Int      // 链ID
}

func ScanLoadConfig(ctx context.Context, rpc string, StartBlock uint64) ScanConfig {
	cfg := ScanConfig{
		RPCURL:       rpc,
		DBDSN:        config.Manager.Config.Secret.EvaContractConfig.Db_dsn,
		StartBlock:   StartBlock,
		ScanBatch:    config.Manager.Config.Secret.EvaContractConfig.ScanBatch,
		PollInterval: config.Manager.Config.Secret.EvaContractConfig.PollInterval,
	}
	cli, err := ethclient.DialContext(ctx, cfg.RPCURL)
	if err != nil {
		log.Fatalf("[scanner] dial rpc: %v", err)
	}
	defer cli.Close()

	id, err := cli.ChainID(ctx)
	if err != nil {
		log.Fatalf("[scanner] chain id: %v", err)
	}
	cfg.ChainID = id
	return cfg
}

// =============== 扫链器 ===================

type Scanner struct {
	cfg    ScanConfig
	db     *db.DB
	rpc    *ethclient.Client
	quitCh chan struct{}
}

func NewScanner(cfg ScanConfig, db *db.DB, rpc *ethclient.Client) *Scanner {
	return &Scanner{
		cfg:    cfg,
		db:     db,
		rpc:    rpc,
		quitCh: make(chan struct{}),
	}
}

func (s *Scanner) Run(ctx context.Context, contractaddr string) error {
	log.Printf("[scanner] start: chainID=%s start=%d batch=%d", s.cfg.ChainID.String(), s.cfg.StartBlock, s.cfg.ScanBatch)

	contractAbi, err := abi.JSON(strings.NewReader(string(evm.EvmABI)))
	if err != nil {
		log.Fatal(err)
	}

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		head, err := s.head(ctx)
		if err != nil {
			log.Printf("[scanner] head err: %v", err)
			time.Sleep(s.cfg.PollInterval)
			continue
		}
		last, err := s.db.GetLastScanned(ctx, s.cfg.ChainID.Int64())
		if err != nil {
			log.Printf("[scanner] getLastScanned err: %v", err)
			time.Sleep(s.cfg.PollInterval)
			continue
		}
		log.Printf("[scanner] chain=%s last=%d start=%d head=%d",
			s.cfg.ChainID.String(), last, s.cfg.StartBlock, head)
		from := maxU64(maxU64(last+1, s.cfg.StartBlock), 0)
		if from == 0 {
			from = s.cfg.StartBlock
		}
		if from > head {
			time.Sleep(s.cfg.PollInterval)
			continue
		}
		to := minU64(from+s.cfg.ScanBatch-1, head)
		log.Printf("[scanner] next range: from=%d to=%d (batch=%d)",
			from, to, s.cfg.ScanBatch)

		if err := s.scanRange(ctx, contractAbi, s.cfg.ChainID.Int64(), from, to, contractaddr); err != nil {
			log.Printf("[scanner] scanRange(%d..%d) err: %v", from, to, err)
			// 小退避避免打满节点
			time.Sleep(s.cfg.PollInterval)
			continue
		}

		if err := s.db.UpdateLastScanned(ctx, s.cfg.ChainID.Int64(), to); err != nil {
			log.Printf("[scanner] updateLastScanned err: %v", err)
			time.Sleep(s.cfg.PollInterval)
			continue
		}
	}
}

func (s *Scanner) head(ctx context.Context) (uint64, error) {
	h, err := s.rpc.HeaderByNumber(ctx, nil)
	if err != nil {
		return 0, err
	}
	return h.Number.Uint64(), nil
}

func (s *Scanner) scanRange(ctx context.Context, contractAbi abi.ABI, chainID int64, from, to uint64, contractaddr string) error {
	q := ethereum.FilterQuery{
		FromBlock: big.NewInt(int64(from)),
		ToBlock:   big.NewInt(int64(to)),
		Addresses: []common.Address{
			common.HexToAddress(contractaddr), // 只扫这个
		},
	}

	log.Printf("[scanner] filtering logs: %d..%d chainID=%d", from, to, chainID)
	logs, err := s.rpc.FilterLogs(ctx, q)
	if err != nil {
		return err
	}
	if len(logs) == 0 {
		return nil
	}

	id, _ := s.rpc.ChainID(ctx)
	for i, l := range logs {
		if i >= 5 {
			break
		} // 只打印前5条
		log.Printf("[scanner] Log[%d] block=%d tx=%s topics=%v\n", i, l.BlockNumber, l.TxHash.Hex(), l.Topics)
	}
	// 轻度并发：限制每批并发量，避免压爆 DB
	sem := make(chan struct{}, 16)
	errCh := make(chan error, len(logs))

	for i := range logs {
		lg := logs[i]
		sem <- struct{}{}
		go func(l gethtypes.Log) {
			defer func() { <-sem }()
			if err := s.handleLog(ctx, l, contractAbi, id); err != nil {
				errCh <- err
			}
		}(lg)
	}

	for i := 0; i < cap(sem); i++ {
		sem <- struct{}{}
	}
	close(errCh)

	var firstErr error
	for e := range errCh {
		if firstErr == nil {
			firstErr = e
		}
	}
	return firstErr
}

func (s *Scanner) handleLog(ctx context.Context, lg gethtypes.Log, parsed abi.ABI, id *big.Int) error {
	// 只有有 topic0 的事件
	if len(lg.Topics) == 0 {
		log.Printf("[scanner] skip log (no topics) block=%d tx=%s addr=%s",
			lg.BlockNumber, lg.TxHash.Hex(), lg.Address.Hex())
		return nil
	}
	log.Printf("[scanner] processing log block=%d tx=%s addr=%s topic0=%s",
		lg.BlockNumber, lg.TxHash.Hex(), lg.Address.Hex(), lg.Topics[0].Hex())
	event, err := parsed.EventByID(lg.Topics[0])
	if err != nil {
		log.Printf("[scanner] unknown event topic0=%s addr=%s (no ABI match)",
			lg.Topics[0].Hex(), lg.Address.Hex())
		return nil
	}
	log.Printf("[scanner] matched event=%s block=%d tx=%s addr=%s",
		event.Name, lg.BlockNumber, lg.TxHash.Hex(), lg.Address.Hex())
	switch event.Name {
	case "Deposit":
		var ev events.LogDeposit
		if err := parsed.UnpackIntoInterface(&ev, event.Name, lg.Data); err != nil {
			log.Printf("[scanner] decode Deposit failed: %v", err)
			return err
		}
		log.Printf("[scanner] Deposit: from=%s amount=%s orderId=%s chainId=%s to=%s\n",
			ev.From.Hex(), ev.Amount, ev.OrderId, ev.ChainId, ev.ToAddress)

		// decimals := big.NewInt(0).Exp(big.NewInt(10), big.NewInt(18), nil) // 10^18
		// amountNoDecimals := new(big.Int).Div(ev.Amount, decimals)

		amount := events.ConvertToDecimalAmount(ev.Amount, 18)

		row := db.EventRow{
			Order_id:           ev.OrderId,
			Target_chain_id:    ev.ChainId.Int64(),
			Source_chain_id:    id.Int64(),
			Side:               "withdraw",
			From_account:       ev.From,
			To_account:         ev.ToAddress,
			Quantity:           amount,
			Quantity_symbol:    "AMAX",
			Quantity_precision: 18,
			Token:              common.Address{},
			Status:             1,
			Block_num:          lg.BlockNumber,
			Created_time:       time.Now().UTC(),
			Topic0:             lg.Topics[0],
			TxHash:             lg.TxHash,
			LogIndex:           uint(lg.Index),
			Confirmed:          false,
		}

		return s.db.InsertEventAndOutbox(ctx, row)

	case "DepositErc20":
		var ev events.LogDepositErc20
		if err := parsed.UnpackIntoInterface(&ev, event.Name, lg.Data); err != nil {
			log.Printf("[scanner] decode DepositErc20 failed: %v", err)
			return err
		}
		log.Printf("[scanner] DepositErc20: from=%s token=%s orderId=%s chainId=%s to=%s\n",
			ev.From.Hex(), ev.Token.Hex(), ev.OrderId, ev.ChainId, ev.ToAddress)

		// decimals := big.NewInt(0).Exp(big.NewInt(10), big.NewInt(18), nil) // 10^18
		// amountNoDecimals := new(big.Int).Div(ev.SpentAmount, decimals)

		amount := events.ConvertToDecimalAmount(ev.SpentAmount, 18)

		row := db.EventRow{
			Order_id:           ev.OrderId,
			Target_chain_id:    ev.ChainId.Int64(),
			Source_chain_id:    id.Int64(),
			Side:               "withdraw",
			From_account:       ev.From,
			To_account:         ev.ToAddress,
			Quantity:           amount,
			Quantity_symbol:    "USDT",
			Quantity_precision: 18,
			Token:              ev.Token,
			Status:             1,
			Block_num:          lg.BlockNumber,
			Created_time:       time.Now().UTC(),
			Topic0:             lg.Topics[0],
			TxHash:             lg.TxHash,
			LogIndex:           uint(lg.Index),
			Confirmed:          false,
		}

		return s.db.InsertEventAndOutbox(ctx, row)

	case "Withdraw":
		var ev events.LogWithdraw
		if err := parsed.UnpackIntoInterface(&ev, event.Name, lg.Data); err != nil {
			log.Printf("[scanner] decode Withdraw failed: %v", err)
			return err
		}
		log.Printf("[scanner] Withdraw: orderId=%s to=%s amount=%s realAmount=%s\n",
			ev.OrderId, ev.To.Hex(), ev.Amount, ev.RealAmount)

	case "WithdrawERC20":
		var ev events.LogWithdrawERC20
		if err := parsed.UnpackIntoInterface(&ev, event.Name, lg.Data); err != nil {
			log.Printf("[scanner] decode WithdrawERC20 failed: %v", err)
			return err
		}
		log.Printf("[scanner] WithdrawERC20: orderId=%s token=%s to=%s amount=%s realAmount=%s\n",
			ev.OrderId, ev.Token.Hex(), ev.To.Hex(), ev.Amount, ev.RealAmount)

		key := fmt.Sprintf("%s:%d", lg.TxHash.Hex(), lg.Index)

		// decimals := big.NewInt(0).Exp(big.NewInt(10), big.NewInt(18), nil) // 10^18
		// amountNoDecimals := new(big.Int).Div(ev.Amount, decimals)

		amount := events.ConvertToDecimalAmount(ev.Amount, 18)

		row := db.OutboxRow{
			Topic:             lg.Topics[0],
			Key:               key,
			ToAccount:         ev.To,
			ChainID:           id.Int64(),
			Quantity:          amount,
			QuantitySymbol:    "USDT",
			QuantityPrecision: 18,
			NeedsConfirm:      true,
			BlockNum:          lg.BlockNumber,
			CreatedAt:         time.Now().UTC(),
			Order_id:          ev.OrderId,
		}

		return s.db.InsertOutboxWithConfirm(ctx, row)

	case "Refund":
		var ev events.LogRefund
		if err := parsed.UnpackIntoInterface(&ev, event.Name, lg.Data); err != nil {
			log.Printf("[scanner] decode Refund failed: %v", err)
			return err
		}
		log.Printf("[scanner] Refund: orderId=%s\n", ev.OrderId)

		key := fmt.Sprintf("%s:%d", lg.TxHash.Hex(), lg.Index)
		o, err := s.db.UpdateOrderStatus(ctx, ev.OrderId.String(), 1)
		if err != nil {
			log.Printf("[scanner] Refund: not find oreder\n %v", err)
			return err
		}

		row := db.OutboxRow{
			Topic:             lg.Topics[0],
			Key:               key,
			ToAccount:         common.HexToAddress(o.To_account),
			ChainID:           id.Int64(),
			Quantity:          o.Quantity,
			QuantitySymbol:    o.Quantity_symbol,
			QuantityPrecision: 18,
			NeedsConfirm:      true,
			BlockNum:          lg.BlockNumber,
			CreatedAt:         time.Now().UTC(),
			Order_id:          ev.OrderId,
		}

		return s.db.InsertOutboxWithConfirm(ctx, row)

	case "OrderStatus":
		var ev events.LogOrderStatus
		if err := parsed.UnpackIntoInterface(&ev, event.Name, lg.Data); err != nil {
			log.Printf("[scanner] decode OrderStatus failed: %v", err)
			return err
		}
		log.Printf("[scanner] OrderStatus: orderId=%s status=%d\n", ev.OrderId, ev.Status)
	}
	return nil
}

func hashesToHex(h []common.Hash) []string {
	out := make([]string, len(h))
	for i := range h {
		out[i] = h[i].Hex()
	}
	return out
}

func shortHash(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:8])
}

func maxU64(a, b uint64) uint64 {
	if a > b {
		return a
	}
	return b
}

func minU64(a, b uint64) uint64 {
	return uint64(math.Min(float64(a), float64(b)))
}
