package main

import (
	"crypto/ecdsa"
	"fmt"
	"log"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

const privateKeyHex = "92383f4f530b9cb92539ef3382b99a2374f2194b952167b2dddafe4de7af5c5f"

func main() {
	privKey, err := crypto.HexToECDSA(privateKeyHex)
	if err != nil {
		log.Fatal("加载私钥失败:", err)
	}

	// 操作哈希（bytes32）
	operationHash := common.HexToHash("d3f9d4f43543f3aa9608922c35b3303bcb52d96400a52c76fcdab0627c13439e")

	// 生成签名
	signature, err := signHash(privKey, operationHash)
	if err != nil {
		log.Fatal("签名失败:", err)
	}

	fmt.Printf("生成的签名 (hex): 0x%x\n", signature)
	fmt.Printf("签名长度: %d 字节\n", len(signature)) // 应为 65 字节

	// 可选：恢复地址验证
	recoveredAddr := recoverAddress(operationHash, signature)
	fmt.Printf("恢复的地址: %s\n", recoveredAddr.Hex())
}

// signHash 生成对 hash 的 ECDSA 签名（65 字节，v=27/28）
func signHash(priv *ecdsa.PrivateKey, hash [32]byte) ([]byte, error) {
	// 使用 go-ethereum 的 crypto.Sign 直接签名 hash（无 Ethereum 消息前缀）
	sig, err := crypto.Sign(hash[:], priv)
	if err != nil {
		return nil, err
	}

	// 调整 v 值：从 0/1 转换为 27/28
	sig[crypto.RecoveryIDOffset] += 27

	return sig, nil
}

// recoverAddress 从 hash 和签名恢复地址（模拟 Solidity 的 ECDSA.recover）
func recoverAddress(hash [32]byte, sig []byte) common.Address {
	// 调整 v 值回 0/1（用于 Go 的恢复）
	sigCopy := make([]byte, 65)
	copy(sigCopy, sig)
	sigCopy[crypto.RecoveryIDOffset] -= 27

	// 恢复公钥
	pubKey, err := crypto.SigToPub(hash[:], sigCopy)
	if err != nil {
		// 在实际中处理错误
		return common.Address{}
	}

	// 转换为地址
	return crypto.PubkeyToAddress(*pubKey)
}
