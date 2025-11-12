package main

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"log"
	"math/big"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"

	evm "eva-bridge-evm-go/evm"
)

func main() {
	// client, err := ethclient.Dial("https://tntrpc.evascan.io")
	client, err := ethclient.Dial("https://data-seed-prebsc-2-s1.bnbchain.org:8545")
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	chainID, err := client.ChainID(context.Background())
	if err != nil {
		log.Fatal("获取链ID失败: ", err)
	}

	// contractAddr := common.HexToAddress("0xbB30f0B2F68C794541303e9AD14fed362b41975A")
	contractAddr := common.HexToAddress("0x21c02467c9bAca24e49E9A82177cF5A99465732e")

	instance, err := evm.NewEvm(contractAddr, client)
	if err != nil {
		log.Fatal(err)
	}

	to := common.HexToAddress("0x2344898f78257F02454240837CDE1A6796D5CBdd")
	amount, _ := big.NewInt(0).SetString("10000000000000000", 10)

	// orderId := big.NewInt(101) // eva
	// fromChainId := big.NewInt(12248) // amax chainId
	// toChainId := big.NewInt(97)      // eva testnet chainId
	// https://testnet.evascan.io/tx/0xeff8818f8e3087e97bc475498d16edd2610bcec75d5ff5c65dcc47f4dd652ee1

	orderId := big.NewInt(200)     // bsc
	fromChainId := big.NewInt(97)  // eva testnet chainId
	toChainId := big.NewInt(12248) // amax chainId
	// https://testnet.bscscan.com/tx/0x76a2edb6a45134b85ba7a8d5bd99bf70baf3179f47cde02a54c910cc11ea63fa

	allSigners, sigs := evm.RefundSignatures(to, amount, orderId, fromChainId, toChainId, contractAddr)
	if sigs == nil {
		log.Fatal("Failed to generate signatures")
	}

	privateKey, err := crypto.HexToECDSA("92383f4f530b9cb92539ef3382b99a2374f2194b952167b2dddafe4de7af5c5f")
	if err != nil {
		log.Fatal(err)
	}

	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		log.Fatal("cannot assert type: publicKey is not of type *ecdsa.PublicKey")
	}

	fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)
	fmt.Println("fromAddress", fromAddress)
	nonce, err := client.PendingNonceAt(context.Background(), fromAddress)
	if err != nil {
		log.Fatal(err)
	}

	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	auth, err := bind.NewKeyedTransactorWithChainID(privateKey, chainID)
	if err != nil {
		log.Fatal("创建TransactOpts失败: ", err)
	}
	auth.Nonce = big.NewInt(int64(nonce))
	auth.Value = big.NewInt(0)     // 无ETH转账
	auth.GasLimit = uint64(500000) // 估算Gas Limit，根据合约调整
	auth.GasPrice = gasPrice

	// refund(uint256 orderId, address[] memory allSigners, bytes[] memory signatures)
	txn, err := instance.Refund(auth, orderId, allSigners, sigs)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Transaction submitted: %s\n", txn.Hash().Hex())

	// 等待交易被挖矿
	receipt, err := bind.WaitMined(context.Background(), client, txn)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Transaction mined in block %d with status %d\n", receipt.BlockNumber.Uint64(), receipt.Status)
}
