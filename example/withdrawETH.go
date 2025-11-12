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
	client, err := ethclient.Dial("https://tntrpc.evascan.io")
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	chainID, err := client.ChainID(context.Background())
	if err != nil {
		log.Fatal("获取链ID失败: ", err)
	}

	contractAddr := common.HexToAddress("0x5e70ac1A6AFf2D6DD3779F67934795B02125Cf1B")
	instance, err := evm.NewEvm(contractAddr, client)
	if err != nil {
		log.Fatal(err)
	}

	to := common.HexToAddress("0x2344898f78257F02454240837CDE1A6796D5CBdd")
	amount, _ := big.NewInt(0).SetString("10000000000000000", 10)

	orderId := big.NewInt(202)

	fromChainId := big.NewInt(97)  // amax chainId
	toChainId := big.NewInt(12248) // eva testnet chainId

	// bsc -> eva amax
	// https://testnet.evascan.io/tx/0xe20abebe62b1bc1f28a1a4685f63b4f2f40e6c9b321a35ab6e8271bacb91e63a

	// keccak256(abi.encodePacked("ETHER", to, amount, orderId, fromChainId, address(this), block.chainid));
	allSigners, sigs := evm.WithdrawEthSignatures(to, amount, orderId, fromChainId, toChainId, contractAddr)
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
	auth.Value = big.NewInt(0)      // 无ETH转账
	auth.GasLimit = uint64(3000000) // 估算Gas Limit，根据合约调整
	auth.GasPrice = gasPrice

	// withdrawETH(address to, uint256 amount, uint256 expireTime, uint256 orderId, uint256 fromChainId, address[] allSigners, bytes[] signatures)
	txn, err := instance.Withdraw(auth, to, amount, orderId, fromChainId, allSigners, sigs)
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
