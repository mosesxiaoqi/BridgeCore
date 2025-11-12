// cmd/processor/main.go
package indexer

import (
	"context"
	"crypto/ecdsa"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math/big"
	"strconv"
	"time"

	v1 "eva-bridge-evm-go/api/v1"
	evm "eva-bridge-evm-go/evm"
	"eva-bridge-evm-go/internal/config"
	configuration "eva-bridge-evm-go/internal/indexer/config"
	db "eva-bridge-evm-go/internal/indexer/db"
	events "eva-bridge-evm-go/internal/indexer/events"
	service "eva-bridge-evm-go/internal/service"

	"github.com/armoniax/eos-go"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/segmentio/kafka-go"
	"github.com/shopspring/decimal"
)

func refund(ctx context.Context, contractAddr common.Address, ev events.BizEvent, client *ethclient.Client) error {
	if client == nil {
		err := fmt.Errorf("nil rpc client")
		log.Printf("[processor] refund  error: %v", err)
		return err
	}
	if !common.IsHexAddress(ev.Payload.From_account) {
		err := fmt.Errorf("invalid to_account")
		log.Printf("[processor] refund  error: %v", err)
		return err
	}

	// 1️⃣ 从字符串解析 decimal
	decAmount, err := decimal.NewFromString(ev.Payload.Quantity)
	if err != nil {
		err := fmt.Errorf("invalid amount format: %v", err)
		log.Printf("[processor] refund error: %v", err)
		return err
	}

	// 2️⃣ 放大为整数 (例如乘以 10^18)
	scale := decimal.New(1, 18) // 等价于 10^18
	scaled := decAmount.Mul(scale)

	// 3️⃣ 转为 *big.Int（用于链上交互）
	uAmount := scaled.BigInt()

	orderId, ok := new(big.Int).SetString(ev.Payload.Order_id, 10)
	if !ok {
		err := fmt.Errorf("invalid order_id")
		log.Printf("[processor] refund  error: %v", err)
		return err
	}
	instance, err := evm.NewEvm(contractAddr, client)
	if err != nil {
		log.Printf("[processor] refund  error: %v", err)
		return err
	}
	chainID, err := client.ChainID(ctx)
	to := common.HexToAddress(ev.Payload.From_account)

	fromChainId := big.NewInt(ev.Payload.Source_chain_id) // amax chainId
	toChainId := big.NewInt(ev.Payload.ChainID)           // eva testnet chainId
	allSigners, sigs := evm.RefundSignatures(to, uAmount, orderId, fromChainId, toChainId, contractAddr)
	if sigs == nil {
		log.Printf("[processor] refund Failed to generate signatures")
	}
	// 暂时用这个私钥
	key := events.GetPrivate(config.Manager.Config.Secret.EvaContractConfig.Signer_1)
	if key == "" {
		key = "92383f4f530b9cb92539ef3382b99a2374f2194b952167b2dddafe4de7af5c5f"
	}
	privateKey, err := crypto.HexToECDSA(key)
	if err != nil {
		log.Printf("[processor] refund  error: %v", err)
	}

	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		log.Printf("[processor] refund cannot assert type: publicKey is not of type *ecdsa.PublicKey")
	}

	fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)
	log.Printf("[processor] refund Transaction fromAddress: %s\n", fromAddress.Hex())

	nonce, err := client.PendingNonceAt(context.Background(), fromAddress)
	if err != nil {
		log.Printf("[processor] refund  error: %v", err)
	}

	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		log.Printf("[processor] refund  error: %v", err)
	}

	auth, err := bind.NewKeyedTransactorWithChainID(privateKey, chainID)
	if err != nil {
		log.Printf("[processor] refund 创建TransactOpts失败: %v", err)
	}
	auth.Nonce = big.NewInt(int64(nonce))
	auth.Value = big.NewInt(0)      // 无ETH转账
	auth.GasLimit = uint64(1000000) // 估算Gas Limit，根据合约调整
	auth.GasPrice = gasPrice
	log.Printf("[processor] refund Transaction 11111111111111111111\n")
	// refund(uint256 orderId, address[] memory allSigners, bytes[] memory signatures)
	txn, err := instance.Refund(auth, orderId, allSigners, sigs)
	if err != nil {
		log.Printf("[processor] refund  error: %v", err)
	}
	log.Printf("[processor] refund Transaction submitted: %s\n", txn.Hash().Hex())

	// 等待交易被挖矿
	receipt, err := bind.WaitMined(context.Background(), client, txn)
	if err != nil {
		log.Printf("[processor] refund error: %v", err)
	}
	log.Printf("[processor] refund Transaction mined in block %d with status %d\n", receipt.BlockNumber.Uint64(), receipt.Status)
	return nil
}

// ======================= 处 理 器 存 根 =======================

// 你可以把这些拆到 /internal/processor/handlers/*.go

// 监听到deposit事件一般代表要调用目标链的withdraw方法，向用户在目标链上转账
// 需要对to地址做判断，不符合格式调用退款接口
type DepositHandler struct{}

func (h *DepositHandler) Name() string { return "DepositHandler" }
func (h *DepositHandler) Handle(ctx context.Context, ev events.BizEvent) error {
	// TODO: 在这里解析 ev.Payload.Data / ev.Payload.Topics，做你的业务处理
	// 例如：解析 Deposit(from, amount, orderId, chainId, toAddress)
	log.Printf("[processor] DepositHandler [%s] [topic=%s]", h.Name(), ev.Payload.Topic)
	client := events.GetClient()
	if ev.Payload.ChainID != 0 || !configuration.IsValidEosAccount(ev.Payload.To_account) {
		err := fmt.Errorf("unsupported chain: ChainID is not 0 or invalid to account")
		log.Printf("[processor] DepositHandler [%s] [topic=%s] %v", h.Name(), ev.Payload.Topic, err)
		refund(ctx, common.HexToAddress(config.Manager.Config.Secret.EvaContractConfig.Eva_bridge_pool), ev, client)
		return nil
	}

	orderInt, err := strconv.ParseInt(ev.Payload.Order_id, 10, 64)
	if err != nil {
		log.Printf("[processor] DepositHandler parse order_id failed: %v", err)
		return err
	}

	// evmAmount := new(big.Int)
	// evmAmount.SetString(ev.Payload.Quantity, 10)

	// // scale := new(big.Int).Exp(big.NewInt(10), big.NewInt(8), nil) // 10^10
	// // amaxAmount := new(big.Int).Div(evmAmount, scale)
	// scale := new(big.Int).Exp(big.NewInt(10), big.NewInt(8), nil)
	// amaxAmount := new(big.Int).Mul(evmAmount, scale)

	// 1️⃣ 从字符串解析 decimal
	decAmount, err := decimal.NewFromString(ev.Payload.Quantity)
	if err != nil {
		err := fmt.Errorf("invalid amount format: %v", err)
		log.Printf("[processor] refund error: %v", err)
		return err
	}
	// 2️⃣ 放大为整数 (例如乘以 10^18)
	scale := decimal.New(1, 8) // 等价于 10^18
	scaled := decAmount.Mul(scale)

	// 3️⃣ 转为 *big.Int（用于链上交互）
	amaxAmount := scaled.BigInt()

	asset := eos.Asset{
		Amount: eos.Int64(amaxAmount.Int64()), // ⚠️ 注意：int64 最大值约 9e18，够用
		Symbol: eos.Symbol{
			Precision: uint8(8),
			Symbol:    "AMAX",
		},
	}

	// 2) 组装请求参数
	req := v1.ClaimWDReq{
		OrderId:          orderInt,                   // 订单ID（字符串/数值转字符串皆可）
		ToAddress:        ev.Payload.To_account,      // 目标链地址
		ExpectedContract: "amax.token",               // AMAX 合约账号名
		Quantity:         asset.String(),             // 资产，必须是合法 Asset 字符串
		FromChainId:      ev.Payload.Source_chain_id, // 源链ID（比如 BSC testnet）
	}
	err = service.Bridge.ClaimWD(req, ctx)
	if err != nil {
		log.Printf("[processor] ClaimWD failed: %v", err)
		refund(ctx, common.HexToAddress(config.Manager.Config.Secret.EvaContractConfig.Eva_bridge_pool), ev, client)
	}
	return nil
}

type DepositErc20Handler struct{}

func (h *DepositErc20Handler) Name() string { return "DepositErc20Handler" }
func (h *DepositErc20Handler) Handle(ctx context.Context, ev events.BizEvent) error {
	var (
		contractAddr common.Address
		token        common.Address
		client       *ethclient.Client
	)

	switch ev.Payload.ChainID {
	case 56:
		client = events.GetBscClient() // 不同的链rpc不同
		contractAddr = common.HexToAddress(config.Manager.Config.Secret.BscContractConfig.Bsc_bridge_pool)
		token = common.HexToAddress(config.Manager.Config.Secret.BscContractConfig.Usdt)
		if ev.Payload.Source_chain_id != 2248 || !configuration.IsValidEvmAddress(ev.Payload.To_account) {
			err := fmt.Errorf("unsupported chain: ChainID is %d or invalid to account", ev.Payload.ChainID)
			log.Printf("[processor] DepositErc20Handler [%s] [topic=%s] %v", h.Name(), ev.Payload.Topic, err)
			refund(ctx, contractAddr, ev, client)
			return nil
		}
		if ev.Payload.Quantity_symbol == "AMAX" {
			err := fmt.Errorf("unsupported token: %s", ev.Payload.Quantity_symbol)
			log.Printf("[processor] DepositErc20Handler [%s] [topic=%s] %v", h.Name(), ev.Payload.Topic, err)
			refund(ctx, contractAddr, ev, client)
			return nil
		}
	case 97:
		client = events.GetBscClient() // 不同的链rpc不同
		contractAddr = common.HexToAddress(config.Manager.Config.Secret.BscContractConfig.Bsc_bridge_pool)
		token = common.HexToAddress(config.Manager.Config.Secret.BscContractConfig.Usdt)
		if ev.Payload.Source_chain_id != 12248 || !configuration.IsValidEvmAddress(ev.Payload.To_account) {
			err := fmt.Errorf("unsupported chain: ChainID is %d or invalid to account", ev.Payload.ChainID)
			log.Printf("[processor] DepositErc20Handler [%s] [topic=%s] %v", h.Name(), ev.Payload.Topic, err)
			refund(ctx, contractAddr, ev, client)
			return nil
		}
		if ev.Payload.Quantity_symbol == "AMAX" {
			err := fmt.Errorf("unsupported token: %s", ev.Payload.Quantity_symbol)
			log.Printf("[processor] DepositErc20Handler [%s] [topic=%s] %v", h.Name(), ev.Payload.Topic, err)
			refund(ctx, contractAddr, ev, client)
			return nil
		}
	case 2248:
		client = events.GetClient() // 不同的链rpc不同
		contractAddr = common.HexToAddress(config.Manager.Config.Secret.EvaContractConfig.Eva_bridge_pool)
		token = common.HexToAddress(config.Manager.Config.Secret.EvaContractConfig.Usdt)
		if ev.Payload.Source_chain_id != 56 || !configuration.IsValidEvmAddress(ev.Payload.To_account) {
			err := fmt.Errorf("unsupported chain: ChainID is %d or invalid to account", ev.Payload.ChainID)
			log.Printf("[processor] DepositErc20Handler [%s] [topic=%s] %v", h.Name(), ev.Payload.Topic, err)
			refund(ctx, contractAddr, ev, client)
			return nil
		}

	case 12248:
		client = events.GetClient() // 不同的链rpc不同
		contractAddr = common.HexToAddress(config.Manager.Config.Secret.EvaContractConfig.Eva_bridge_pool)
		token = common.HexToAddress(config.Manager.Config.Secret.EvaContractConfig.Usdt)
		if ev.Payload.Source_chain_id != 97 || !configuration.IsValidEvmAddress(ev.Payload.To_account) {
			err := fmt.Errorf("unsupported chain: ChainID is %d or invalid to account", ev.Payload.ChainID)
			log.Printf("[processor] DepositErc20Handler [%s] [topic=%s] %v", h.Name(), ev.Payload.Topic, err)
			refund(ctx, contractAddr, ev, client)
			return nil
		}

	default:
		// 🚫 其他任何未支持的链
		err := fmt.Errorf("unsupported chain: source_chain_id=%d (not in [56, 97, 12248])", ev.Payload.Source_chain_id)
		log.Printf("[processor] DepositErc20Handler [%s] [topic=%s] %v", h.Name(), ev.Payload.Topic, err)
		return err

	}

	chainID, err := client.ChainID(ctx)
	instance, err := evm.NewEvm(contractAddr, client)
	if err != nil {
		log.Printf("[processor] DepositErc20Handler [%s] error: %v", h.Name(), err)
	}

	to := common.HexToAddress(ev.Payload.To_account)
	// amount, _ := big.NewInt(0).SetString(ev.Payload.Quantity, 10)
	// scale := new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil)
	// uAmount := new(big.Int).Mul(amount, scale)

	// 1️⃣ 从字符串解析 decimal
	decAmount, err := decimal.NewFromString(ev.Payload.Quantity)
	if err != nil {
		err := fmt.Errorf("invalid amount format: %v", err)
		log.Printf("[processor] refund error: %v", err)
		return err
	}
	// 2️⃣ 放大为整数 (例如乘以 10^18)
	scale := decimal.New(1, 18) // 等价于 10^18
	scaled := decAmount.Mul(scale)

	// 3️⃣ 转为 *big.Int（用于链上交互）
	uAmount := scaled.BigInt()

	orderId, _ := big.NewInt(0).SetString(ev.Payload.Order_id, 10)

	fromChainId := big.NewInt(ev.Payload.Source_chain_id) // amax chainId
	toChainId := big.NewInt(ev.Payload.ChainID)           // eva testnet chainId

	allSigners, sigs := evm.WithdrawERC20Signatures(to, uAmount, orderId, fromChainId, toChainId, token, contractAddr)
	if sigs == nil {
		log.Printf("[processor] DepositErc20Handler Failed to generate signatures")
		return err
	}
	b1, _ := json.MarshalIndent(allSigners, "", "  ")
	b2, _ := json.MarshalIndent(sigs, "", "  ")

	log.Printf("[processor] DepositErc20Handler allSigners = %s\n", string(b1))
	log.Printf("[processor] DepositErc20Handler sigs = %s\n", string(b2))

	key := events.GetPrivate(config.Manager.Config.Secret.EvaContractConfig.Signer_1)
	if key == "" {
		key = "92383f4f530b9cb92539ef3382b99a2374f2194b952167b2dddafe4de7af5c5f"
	}
	privateKey, err := crypto.HexToECDSA(key)
	if err != nil {
		log.Printf("[processor] DepositErc20Handler [%s] error: %v", h.Name(), err)
		return err
	}

	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		log.Printf("[processor] DepositErc20Handler cannot assert type: publicKey is not of type *ecdsa.PublicKey")
		return err
	}

	fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)
	nonce, err := client.PendingNonceAt(context.Background(), fromAddress)
	if err != nil {
		log.Printf("[processor] DepositErc20Handler [%s] error: %v", h.Name(), err)
		return err
	}

	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		log.Printf("[processor] DepositErc20Handler [%s] error: %v", h.Name(), err)
		return err
	}

	auth, err := bind.NewKeyedTransactorWithChainID(privateKey, chainID)
	if err != nil {
		log.Printf("[processor] DepositErc20Handler 创建TransactOpts失败: %v", err)
		return err
	}
	auth.Nonce = big.NewInt(int64(nonce))
	auth.Value = big.NewInt(0)      // 无ETH转账
	auth.GasLimit = uint64(1000000) // 估算Gas Limit，根据合约调整
	auth.GasPrice = gasPrice

	// WithdrawErc20(to common.Address, amount *big.Int, token common.Address, expireTime *big.Int, orderId *big.Int, fromChainId *big.Int, allSigners []common.Address, signatures [][]byte)
	txn, err := instance.WithdrawErc20(auth, to, uAmount, token, orderId, fromChainId, allSigners, sigs)
	if err != nil {
		log.Printf("[processor] DepositErc20Handler [%s] error: %v", h.Name(), err)
		return err
	}
	fmt.Printf("[processor] DepositErc20Handler Transaction submitted: %s\n", txn.Hash().Hex())

	// 等待交易被挖矿
	receipt, err := bind.WaitMined(context.Background(), client, txn)
	if err != nil {
		log.Printf("[processor] DepositErc20Handler [%s] error: %v", h.Name(), err)
		return err
	}
	fmt.Printf("[processor] DepositErc20Handler Transaction mined in block %d with status %d\n", receipt.BlockNumber.Uint64(), receipt.Status)

	return nil
}

// 监听到withdraw事件，是链上这笔交易完成，可以修改保存数据的状态为success
// 同时调用源链的订单状态接口，保持状态统一
// 因为amax-》eva不用管，所以只需处理WithdrawErc20Handler(bsc-》eva)
type WithdrawHandler struct {
	db *db.DB
}

func NewWithdrawHandler(db *db.DB) *WithdrawHandler {
	return &WithdrawHandler{db: db}
}
func (h *WithdrawHandler) Name() string { return "WithdrawHandler" }
func (h *WithdrawHandler) Handle(ctx context.Context, ev events.BizEvent) error {
	o, err := h.db.UpdateOrderStatus(ctx, ev.Payload.Order_id, 2)
	if err != nil {
		return err
	}
	log.Printf("[processor] WithdrawHandler order_id=%d to_account=%s quantity=%s target_chain_id=%d source_chain_id=%d",
		o.Order_id, o.To_account, o.Quantity.String(), o.Target_chain_id, o.Source_chain_id)

	return nil
}

type WithdrawErc20Handler struct {
	db *db.DB
}

func NewWithdrawErc20Handler(db *db.DB) *WithdrawErc20Handler {
	return &WithdrawErc20Handler{db: db}
}
func (h *WithdrawErc20Handler) Name() string { return "WithdrawErc20Handler" }
func (h *WithdrawErc20Handler) Handle(ctx context.Context, ev events.BizEvent) error {
	var (
		contractAddr common.Address
		client       *ethclient.Client
	)
	o, err := h.db.UpdateOrderStatus(ctx, ev.Payload.Order_id, 2)
	if err != nil {
		return err
	}

	switch o.Source_chain_id {
	case 56:
		// 暂不支持bsc主网退狂
		contractAddr = common.HexToAddress(config.Manager.Config.Secret.BscContractConfig.Bsc_bridge_pool)
		client = events.GetBscClient() // 不同的链rpc不同()
	case 97:
		contractAddr = common.HexToAddress(config.Manager.Config.Secret.BscContractConfig.Bsc_bridge_pool)
		client = events.GetBscClient() // 不同的链rpc不同()
	case 2248:
		contractAddr = common.HexToAddress(config.Manager.Config.Secret.EvaContractConfig.Eva_bridge_pool)
		client = events.GetClient() // 不同的链rpc不同
	case 12248:
		contractAddr = common.HexToAddress(config.Manager.Config.Secret.EvaContractConfig.Eva_bridge_pool)
		client = events.GetClient() // 不同的链rpc不同

	default:
		// 🚫 其他任何未支持的链
		err := fmt.Errorf("unsupported chain: source_chain_id=%d (not in [56, 97, 12248])", ev.Payload.Source_chain_id)
		log.Printf("[processor] WithdrawErc20Handler [%s] [topic=%s] %v", h.Name(), ev.Payload.Topic, err)
		return err
	}
	chainID, err := client.ChainID(ctx)
	instance, err := evm.NewEvm(contractAddr, client)
	if err != nil {
		log.Printf("[processor] WithdrawErc20Handler [%s] error: %v", h.Name(), err)
		return err
	}

	to := common.HexToAddress(ev.Payload.To_account)

	// amount, _ := big.NewInt(0).SetString(ev.Payload.Quantity, 10)
	// scale := new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil)
	// uAmount := new(big.Int).Mul(amount, scale)

	// 1️⃣ 从字符串解析 decimal
	decAmount, err := decimal.NewFromString(ev.Payload.Quantity)
	if err != nil {
		err := fmt.Errorf("invalid amount format: %v", err)
		log.Printf("[processor] refund error: %v", err)
		return err
	}

	// 2️⃣ 放大为整数 (例如乘以 10^18)
	scale := decimal.New(1, 18) // 等价于 10^18
	scaled := decAmount.Mul(scale)

	// 3️⃣ 转为 *big.Int（用于链上交互）
	uAmount := scaled.BigInt()

	orderId, _ := big.NewInt(0).SetString(ev.Payload.Order_id, 10)

	fromChainId := big.NewInt(o.Source_chain_id) // amax chainId
	toChainId := big.NewInt(o.Target_chain_id)   // eva testnet chainId

	timeNow := time.Now().Add(1 * time.Hour).Unix()
	expireTime := big.NewInt(timeNow)
	fmt.Printf("[processor] WithdrawErc20Handler Expire Time (Unix): %d\n", expireTime.Int64())

	allSigners, sigs := evm.OrderStatusSignatures(to, uAmount, orderId, fromChainId, toChainId, contractAddr)
	if sigs == nil {
		log.Printf("[processor] WithdrawErc20Handler Failed to generate signatures")
		return err
	}

	key := events.GetPrivate(config.Manager.Config.Secret.EvaContractConfig.Signer_1)
	if key == "" {
		key = "92383f4f530b9cb92539ef3382b99a2374f2194b952167b2dddafe4de7af5c5f"
	}
	privateKey, err := crypto.HexToECDSA(key)
	if err != nil {
		log.Printf("[processor] WithdrawErc20Handler [%s] error: %v", h.Name(), err)
		return err
	}

	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		log.Printf("[processor] WithdrawErc20Handler cannot assert type: publicKey is not of type *ecdsa.PublicKey")
		return err
	}

	fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)
	nonce, err := client.PendingNonceAt(context.Background(), fromAddress)
	if err != nil {
		log.Printf("[processor] WithdrawErc20Handler [%s] error: %v", h.Name(), err)
		return err
	}

	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		log.Printf("[processor] WithdrawErc20Handler [%s] error: %v", h.Name(), err)
		return err
	}

	auth, err := bind.NewKeyedTransactorWithChainID(privateKey, chainID)
	if err != nil {
		log.Printf("[processor] WithdrawErc20Handler 创建TransactOpts失败: %v", err)
		return err
	}
	auth.Nonce = big.NewInt(int64(nonce))
	auth.Value = big.NewInt(0)      // 无ETH转账
	auth.GasLimit = uint64(1000000) // 估算Gas Limit，根据合约调整
	auth.GasPrice = gasPrice

	// orderStatus(uint256 orderId, uint8 status, address[] memory allSigners, bytes[] memory signatures)
	txn, err := instance.OrderStatus(auth, orderId, uint8(2), allSigners, sigs) // success
	if err != nil {
		log.Printf("[processor] WithdrawErc20Handler [%s] error: %v", h.Name(), err)
		return err
	}
	fmt.Printf("[processor] WithdrawErc20Handler Transaction submitted: %s\n", txn.Hash().Hex())

	// 等待交易被挖矿
	receipt, err := bind.WaitMined(context.Background(), client, txn)
	if err != nil {
		log.Printf("[processor] WithdrawErc20Handler [%s] error: %v", h.Name(), err)
		return err
	}
	fmt.Printf("[processor] WithdrawErc20Handler Transaction mined in block %d with status %d\n", receipt.BlockNumber.Uint64(), receipt.Status)

	return nil
}

type RefundHandler struct {
	db *db.DB
}

func NewRefundHandler(db *db.DB) *RefundHandler {
	return &RefundHandler{db: db}
}

func (h *RefundHandler) Name() string { return "RefundHandler" }
func (h *RefundHandler) Handle(ctx context.Context, ev events.BizEvent) error {
	_, err := h.db.UpdateOrderStatus(ctx, ev.Payload.Order_id, 3)
	if err != nil {
		log.Printf("[processor] RefundHandler: not find order %s error: %v", ev.Payload.Order_id, err)
		return err
	}
	log.Printf("[processor] RefundHandler: refund success %s\n", ev.Payload.Order_id)
	return nil
}

// 监听订单状态修改事件一般不做处理
type OrderStatusHandler struct{}

func (h *OrderStatusHandler) Name() string { return "OrderStatusHandler" }
func (h *OrderStatusHandler) Handle(ctx context.Context, ev events.BizEvent) error {
	// TODO:
	return nil
}

// 没有匹配到 topic0 的默认处理器（可观测）
type UnknownEventHandler struct{}

func (h *UnknownEventHandler) Name() string { return "UnknownEventHandler" }
func (h *UnknownEventHandler) Handle(ctx context.Context, ev events.BizEvent) error {
	log.Printf("[processor] Unknown topic0=%s", ev.Payload.Topic)
	return nil
}

// ======================= K a f k a 消 费 主 循 环 =======================

type Processor struct {
	cfg     configuration.WorkerConfig
	reader  *kafka.Reader
	dlq     *kafka.Writer // 可选
	router  *events.Router
	workers int
	retryN  int
	backoff time.Duration
	db      *db.DB
}

func NewProcessor(cfg configuration.WorkerConfig, router *events.Router) (*Processor, error) {
	// 1) 参数校验
	if len(cfg.Brokers) == 0 {
		return nil, fmt.Errorf("[processor] kafka brokers is empty")
	}
	if cfg.GroupID == "" {
		return nil, fmt.Errorf("[processor] kafka groupID is empty")
	}
	if len(cfg.Topics) == 0 || cfg.Topics[0] == "" {
		return nil, fmt.Errorf("[processor] kafka topics is empty")
	}

	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers: cfg.Brokers,
		GroupID: cfg.GroupID,
		Topic:   cfg.Topics[0], // kafka-go 的 Reader 一次消费一个 topic；多个 topic 可起多个 reader 或用循环创建
		// 你也可以起多个 reader，分别消费 confirmed/orphaned
		MinBytes: 10e3, // 10KB
		MaxBytes: 10e6, // 10MB
	})

	var dlq *kafka.Writer
	if cfg.DLQTopic != "" {
		dlq = &kafka.Writer{
			Addr:         kafka.TCP(cfg.Brokers...),
			Balancer:     &kafka.LeastBytes{},
			RequiredAcks: kafka.RequireAll,
			Async:        false,
			Topic:        cfg.DLQTopic,
		}
	}

	p := &Processor{
		cfg:     cfg,
		reader:  r,
		dlq:     dlq,
		router:  router,
		workers: max(1, cfg.Concurrency),
		retryN:  max(0, cfg.MaxRetry),
		backoff: time.Duration(max(100, cfg.RetryBackoffMs)) * time.Millisecond,
		db:      nil, // 视情况注入
	}
	log.Printf("[processor] brokers=%v topic=%s group=%s", cfg.Brokers, cfg.Topics[0], cfg.GroupID)
	return p, nil
}

func (p *Processor) Close() {
	_ = p.reader.Close()
	if p.dlq != nil {
		_ = p.dlq.Close()
	}
}

func (p *Processor) Run(ctx context.Context) error {
	// 简易 worker 池：N 个 goroutine 并发处理
	sem := make(chan struct{}, p.workers)

	for {
		m, err := p.reader.FetchMessage(ctx)
		if err != nil {
			if errors.Is(err, context.Canceled) {
				return err
			}
			// 可能是 rebalance / 超时；稍等再拉
			time.Sleep(300 * time.Millisecond)
			continue
		}
		log.Printf("[processor] message topic=%s partition=%d offset=%d key=%s value=%s",
			m.Topic, m.Partition, m.Offset, string(m.Key), string(m.Value))

		sem <- struct{}{}
		go func(msg kafka.Message) {
			defer func() { <-sem }()

			// 解析消息 → BizEvent
			var payload events.OutboxRow
			if err := json.Unmarshal(msg.Value, &payload); err != nil {
				log.Printf("[processor] bad json: %v", err)
				p.toDLQ(ctx, msg, fmt.Errorf("[processor] json: %w", err))
				_ = p.reader.CommitMessages(ctx, msg) // 提交偏移，避免卡死
				return
			}
			ev := events.BizEvent{
				Topic:      msg.Topic,
				Key:        string(msg.Key),
				Raw:        msg.Value,
				Payload:    payload,
				ReceivedAt: time.Now(),
			}
			b, _ := json.MarshalIndent(ev, "", "  ")
			log.Printf("[processor] new BizEvent:\n%s, to_account=%s", string(b), ev.Payload.To_account)

			// 路由到 handler
			h := p.router.Route(ev)
			err := p.tryHandle(ctx, h, ev)
			if err != nil {
				log.Printf("[processor] handle failed after retry: handler=%s key=%s err=%v", h.Name(), ev.Key, err)
				p.toDLQ(ctx, msg, err) // 失败最终进入 DLQ（可选）
				// 即使失败也要提交 offset，避免死循环；你也可以选择不提交，依赖 Kafka 重试
				_ = p.reader.CommitMessages(ctx, msg)
				return
			}

			// 处理成功，提交 offset
			if err := p.reader.CommitMessages(ctx, msg); err != nil {
				log.Printf("[processor] commit err: %v", err)
			}
		}(m)
	}
}

func (p *Processor) tryHandle(ctx context.Context, h events.Handler, ev events.BizEvent) error {
	var err error
	for i := 0; i <= p.retryN; i++ {
		if i > 0 {
			time.Sleep(p.backoff * time.Duration(i))
		}
		err = h.Handle(ctx, ev)
		if err == nil {
			return nil
		}
		log.Printf("[processor] handle err(retry=%d/%d) handler=%s key=%s err=%v",
			i, p.retryN, h.Name(), ev.Key, err)
	}
	return err
}

func (p *Processor) toDLQ(ctx context.Context, msg kafka.Message, cause error) {
	if p.dlq == nil {
		return
	}
	// 附带错误原因，放到 headers
	headers := append(msg.Headers, kafka.Header{Key: "error", Value: []byte(cause.Error())})
	_ = p.dlq.WriteMessages(ctx, kafka.Message{
		Key:     msg.Key,
		Value:   msg.Value,
		Headers: headers,
	})
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// ======================= 事 件 名 称 映 射（topic0 → 处理器） =======================

func BuildRouter(db *db.DB) *events.Router {
	r := events.NewRouter()

	// 你之前算过的 keccak(topic0) —— 注意替换成你实际的
	const (
		TopicDeposit       = "0x7e93f8be26fa1ac0d2690bbb8b57b3f13e751c3bdf3e76110413b95db2ca058c"
		TopicDepositErc20  = "0x3c01cc6b274049845069d5eada50e21b52612108f8d56b7fcb5dd2b4c94a4840"
		TopicWithdraw      = "0xb0ecf14e184effded5473bba77dcfab32b094b77ac1fbb36beec2aef55587970"
		TopicWithdrawErc20 = "0x5bdb58b9b26de90ff3e261c8c5e71fe6b8e8f6e76bbb765f81975ee069bef628"
		TopicRefund        = "0x2e1897b0591d764356194f7a795238a87c1987c7a877568e50d829d547c92b97"
		TopicOrderStatus   = "0xfae63a3763801e93d00852497ed1aae7d517e2823f60c050ac625933e24acb2f"
	)

	r.Register(TopicDeposit, &DepositHandler{})
	r.Register(TopicDepositErc20, &DepositErc20Handler{})
	r.Register(TopicWithdraw, NewWithdrawHandler(db))
	r.Register(TopicWithdrawErc20, NewWithdrawErc20Handler(db))
	r.Register(TopicRefund, NewRefundHandler(db))
	r.Register(TopicOrderStatus, &OrderStatusHandler{})

	r.SetDefault(&UnknownEventHandler{})
	return r
}
