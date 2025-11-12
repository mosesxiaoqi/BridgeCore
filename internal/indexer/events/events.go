package events

import (
	"eva-bridge-evm-go/internal/config"
	"eva-bridge-evm-go/internal/core/aes_crypto"
	"eva-bridge-evm-go/internal/global"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/shopspring/decimal"
)

var ethCli *ethclient.Client
var bscCli *ethclient.Client

// Deposit(address from, uint256 amount, uint256 orderId, uint256 chainId, string toAddress)
type LogDeposit struct {
	From      common.Address
	Amount    *big.Int
	OrderId   *big.Int
	ChainId   *big.Int
	ToAddress string
}

// DepositErc20(address from, address token, uint256 spentAmount, uint256 swapReturnAmount, uint256 orderId, uint256 chainId, string toAddress)
type LogDepositErc20 struct {
	From             common.Address
	Token            common.Address
	SpentAmount      *big.Int
	SwapReturnAmount *big.Int
	OrderId          *big.Int
	ChainId          *big.Int
	ToAddress        string
}

// event Withdraw(uint256 orderId, address to, uint256 amount, uint256 realAmount)
type LogWithdraw struct {
	OrderId    *big.Int
	To         common.Address
	Amount     *big.Int
	RealAmount *big.Int
}

// event WithdrawERC20(uint256 orderId, address token, address to, uint256 amount, uint256 realAmount)
type LogWithdrawERC20 struct {
	OrderId    *big.Int
	Token      common.Address
	To         common.Address
	Amount     *big.Int
	RealAmount *big.Int
}

// event Refund(uint256 orderId)
type LogRefund struct {
	OrderId *big.Int
}

// event OrderStatus(uint256 orderId, uint8 status)
type LogOrderStatus struct {
	OrderId *big.Int
	Status  uint8
}

func Init(evacli *ethclient.Client, bsccli *ethclient.Client) {
	ethCli = evacli
	bscCli = bsccli
}

func GetClient() *ethclient.Client {
	return ethCli
}

func GetBscClient() *ethclient.Client {
	return bscCli
}

func ConvertToDecimalAmount(rawAmount *big.Int, tokenDecimals uint8) decimal.Decimal {
	// 10^decimals
	base := decimal.New(1, int32(tokenDecimals)) // 10^decimals
	return decimal.NewFromBigInt(rawAmount, 0).Div(base)
}
func GetPrivate(signer string) string {
	// 加密私钥的密钥
	enSecretKey := config.Manager.Config.Secret.EvaContractConfig.EncryptSecretKey

	if encryptKey, ok := global.ContracPrivateKeyMap[signer]; ok {
		accPrivatekey, _ := aes_crypto.ParseAesEncrypt(encryptKey, enSecretKey)
		return accPrivatekey
	} else {
		return ""
	}
}
