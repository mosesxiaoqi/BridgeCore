package main

import (
	"context"
	"fmt"
	"log"
	"math/big"
	"strings"

	evm "eva-bridge-evm-go/evm"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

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

func GetLog(blockNumber int64) {
	client, err := ethclient.Dial("https://tntrpc.evascan.io")
	if err != nil {
		log.Fatal(err)
	}

	contractAddress := common.HexToAddress("0xC7C5cd913d3b0f613265d4CE764Dd7053d2Ae4f2")
	query := ethereum.FilterQuery{
		FromBlock: big.NewInt(blockNumber),
		ToBlock:   big.NewInt(blockNumber),
		Addresses: []common.Address{
			contractAddress,
		},
	}

	logs, err := client.FilterLogs(context.Background(), query)
	if err != nil {
		log.Fatal(err)
	}

	contractAbi, err := abi.JSON(strings.NewReader(string(evm.EvmABI)))
	if err != nil {
		log.Fatal(err)
	}

	// event Deposit(address from, uint256 amount, uint256 orderId, uint256 chainId, string toAddress)
	logDepositSig := []byte("Deposit(address,uint256,uint256,uint256,string)")
	logDepositSigHash := crypto.Keccak256Hash(logDepositSig)

	// event DepositErc20(address from, address token, uint256 spentAmount, uint256 swapReturnAmount, uint256 orderId, uint256 chainId, string toAddress)
	logDepositErc20Sig := []byte("DepositErc20(address,address,uint256,uint256,uint256,uint256,string)")
	logDepositErc20SigHash := crypto.Keccak256Hash(logDepositErc20Sig)

	// event Withdraw(uint256 orderId, address to, uint256 amount, uint256 realAmount)
	logWithdrawSig := []byte("Withdraw(uint256,address,uint256,uint256)")
	logWithdrawSigHash := crypto.Keccak256Hash(logWithdrawSig)

	// event WithdrawERC20(uint256 orderId, address token, address to, uint256 amount, uint256 realAmount)
	logWithdrawErc20Sig := []byte("WithdrawERC20(uint256,address,address,uint256,uint256)")
	logWithdrawErc20SigHash := crypto.Keccak256Hash(logWithdrawErc20Sig)

	// event Refund(uint256 orderId)
	logRefundSig := []byte("Refund(uint256)")
	logRefundSigHash := crypto.Keccak256Hash(logRefundSig)

	// event OrderStatus(uint256 orderId, uint8 status)
	logOrderStatusSig := []byte("OrderStatus(uint256,uint8)")
	logOrderStatusSigHash := crypto.Keccak256Hash(logOrderStatusSig)

	for _, vLog := range logs {
		fmt.Printf("Log Block Number: %d\n", vLog.BlockNumber)
		// fmt.Printf("Log Index: %d\n", vLog.Index)
		// fmt.Printf("Log: %+v\n", vLog)

		switch vLog.Topics[0].Hex() {
		case logDepositSigHash.Hex():
			eventData, err := contractAbi.Unpack("Deposit", vLog.Data)
			if err != nil {
				log.Fatal(err)
			}
			fmt.Printf("Deposit: %v\n", eventData)
		case logDepositErc20SigHash.Hex():
			eventData, err := contractAbi.Unpack("DepositErc20", vLog.Data)
			if err != nil {
				log.Fatal(err)
			}
			fmt.Printf("DepositErc20: %v\n", eventData)
		case logWithdrawSigHash.Hex():
			eventData, err := contractAbi.Unpack("Withdraw", vLog.Data)
			if err != nil {
				log.Fatal(err)
			}
			fmt.Printf("Withdraw: %v\n", eventData)
		case logWithdrawErc20SigHash.Hex():
			eventData, err := contractAbi.Unpack("WithdrawERC20", vLog.Data)
			if err != nil {
				log.Fatal(err)
			}
			fmt.Printf("WithdrawERC20: %v\n", eventData)
		case logRefundSigHash.Hex():
			eventData, err := contractAbi.Unpack("Refund", vLog.Data)
			if err != nil {
				log.Fatal(err)
			}
			fmt.Printf("Refund: %v\n", eventData)
		case logOrderStatusSigHash.Hex():
			eventData, err := contractAbi.Unpack("OrderStatus", vLog.Data)
			if err != nil {
				log.Fatal(err)
			}
			fmt.Printf("OrderStatus: %v\n", eventData)
		default:
			fmt.Printf("Unknown event: %s\n", vLog.Topics[0].Hex())
		}

		fmt.Printf("\n\n")
	}
}

func main() {
	blocks := []int64{187985, 188165, 188201, 188225, 188368, 193166}

	for _, blockNumber := range blocks {
		fmt.Printf("Fetching logs for block number: %d\n", blockNumber)
		GetLog(blockNumber)
	}
}
