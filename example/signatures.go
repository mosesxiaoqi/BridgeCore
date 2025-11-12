package main

import (
	"crypto/ecdsa"
	"fmt"
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// GenerateSignatures 生成多签名，用于 withdrawErc20 函数
// 参数：
// - to: 接收地址
// - amount: 金额 (uint256)
// - token: ERC20 代币地址
// - expireTime: 过期时间 (uint256)
// - orderId: 订单 ID (uint256)
// - contractAddr: 合约地址 (address(this))
// - fromChainId: 链 ID (uint256)
// - toChainId: 链 ID (uint256)
// - privateKeys: 签名者私钥列表 ([]*ecdsa.PrivateKey)
// 返回：
// - allSigners: 签名者地址列表 ([]common.Address)
// - signatures: 签名列表 ([][]byte)
func GenerateSignatures(to common.Address, amount, expireTime, orderId, fromChainId, toChainId *big.Int, token, contractAddr common.Address, privateKeys []*ecdsa.PrivateKey) ([]common.Address, [][]byte, error) {
	// "ERC20" -> []byte("ERC20")
	packed := []byte("ERC20")

	// to (address, 20 bytes)
	packed = append(packed, to.Bytes()...)

	// amount (uint256, 32 bytes)
	amountBytes := make([]byte, 32)
	amount.FillBytes(amountBytes)
	packed = append(packed, amountBytes...)

	// token (address, 20 bytes)
	packed = append(packed, token.Bytes()...)

	// expireTime (uint256, 32 bytes)
	expireBytes := make([]byte, 32)
	expireTime.FillBytes(expireBytes)
	packed = append(packed, expireBytes...)

	// orderId (uint256, 32 bytes)
	orderBytes := make([]byte, 32)
	orderId.FillBytes(orderBytes)
	packed = append(packed, orderBytes...)

	// fromChainId (uint256, 32 bytes)
	fromChainIdBytes := make([]byte, 32)
	fromChainId.FillBytes(fromChainIdBytes)
	packed = append(packed, fromChainIdBytes...)

	// contractAddr (address, 20 bytes)
	packed = append(packed, contractAddr.Bytes()...)

	// toChainId (uint256, 32 bytes)
	toChainIdBytes := make([]byte, 32)
	toChainId.FillBytes(toChainIdBytes)
	packed = append(packed, toChainIdBytes...)

	fmt.Printf("packed: %x\n", packed)

	hash := crypto.Keccak256(packed)
	fmt.Printf("hash: %x\n", hash)

	ethHash := crypto.Keccak256([]byte("\x19Ethereum Signed Message:\n32"), hash)
	fmt.Printf("ethHash: %x\n", ethHash)

	var allSigners []common.Address
	var signatures [][]byte

	for _, priv := range privateKeys {
		// 签名
		sig, err := crypto.Sign(ethHash, priv)
		if err != nil {
			return nil, nil, fmt.Errorf("sign error: %v", err)
		}
		// 调整 v 值：从 0/1 转换为 27/28
		sig[crypto.RecoveryIDOffset] += 27

		// 恢复签名者地址（用于验证）
		sigCopy := make([]byte, 65)
		copy(sigCopy, sig)
		sigCopy[crypto.RecoveryIDOffset] -= 27

		signer, err := crypto.Ecrecover(ethHash, sigCopy)
		if err != nil {
			return nil, nil, fmt.Errorf("recover error: %v", err)
		}
		keccakHashRecovered := crypto.Keccak256(signer[1:])           // 哈希 x + y (64 字节)
		signerAddr := common.BytesToAddress(keccakHashRecovered[12:]) // 哈希后 20 字节
		fmt.Println("signerAddr (corrected)", signerAddr)

		allSigners = append(allSigners, signerAddr)
		signatures = append(signatures, sig)
	}

	return allSigners, signatures, nil
}

func main() {
	to := common.HexToAddress("0x7ef564aFE9D4C5BFEB61F1a65b1bc3E222512Ca7")
	amount, _ := big.NewInt(0).SetString("100000000000000000000", 10)
	token := common.HexToAddress("0x44fe1AB958095a877029352E45E6F097c62A10dd")
	// expireTime := big.NewInt(1760341840)

	timeNow := time.Now().Add(2 * time.Hour).Unix()
	expireTime := big.NewInt(timeNow)
	fmt.Printf("Expire Time (Unix): %d\n", expireTime.Int64())

	orderId := big.NewInt(101)
	contractAddr := common.HexToAddress("0xDA2AA25656958B3529dCEffA0D6356CaDcef1961")
	fromChainId := big.NewInt(0)   // amax chainId
	toChainId := big.NewInt(12248) // eva testnet chainId

	privKeyHex1 := "0x92383f4f530b9cb92539ef3382b99a2374f2194b952167b2dddafe4de7af5c5f"
	privKeyHex2 := "0x22ef499f6accebd0e8963eb82a39d738954669893c89bf3a12fd01764d9956ba"
	priv1, _ := crypto.HexToECDSA(privKeyHex1[2:])
	priv2, _ := crypto.HexToECDSA(privKeyHex2[2:])
	privateKeys := []*ecdsa.PrivateKey{priv1, priv2}

	allSigners, sigs, err := GenerateSignatures(to, amount, expireTime, orderId, fromChainId, toChainId, token, contractAddr, privateKeys)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("All Signers: %v\n", allSigners)
	for i, sig := range sigs {
		fmt.Printf("Signature %d: 0x%x\n", i, sig)
	}
}
