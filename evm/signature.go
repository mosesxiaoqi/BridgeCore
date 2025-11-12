package evm

import (
	"crypto/ecdsa"
	"eva-bridge-evm-go/internal/config"
	events "eva-bridge-evm-go/internal/indexer/events"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// GenerateSignatures 生成多签名，用于 withdrawErc20 函数
// 参数：
// - to: 接收地址
// - amount: 金额 (uint256)
// - expireTime: 过期时间 (uint256)
// - orderId: 订单 ID (uint256)
// - contractAddr: 合约地址 (address(this))
// - fromChainId: 链 ID (uint256)
// - toChainId: 链 ID (uint256)
// - privateKeys: 签名者私钥列表 ([]*ecdsa.PrivateKey)
// 返回：
// - allSigners: 签名者地址列表 ([]common.Address)
// - signatures: 签名列表 ([][]byte)
func EthAbiPacked(to common.Address, amount, orderId, fromChainId, toChainId *big.Int, contractAddr common.Address) []byte {
	// "ETHER" -> []byte("ETHER")
	packed := []byte("ETHER")

	// to (address, 20 bytes)
	packed = append(packed, to.Bytes()...)

	// amount (uint256, 32 bytes)
	amountBytes := make([]byte, 32)
	amount.FillBytes(amountBytes)
	packed = append(packed, amountBytes...)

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

	return packed
}

func Erc20AbiPacked(to common.Address, amount, orderId, fromChainId, toChainId *big.Int, token, contractAddr common.Address) []byte {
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

	return packed
}

func PackedSigns(packed []byte, privateKeys []*ecdsa.PrivateKey) ([]common.Address, [][]byte, error) {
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

func WithdrawERC20Signatures(to common.Address, amount, orderId, fromChainId, toChainId *big.Int, token, contractAddr common.Address) ([]common.Address, [][]byte) {
	// to := common.HexToAddress("0x7ef564aFE9D4C5BFEB61F1a65b1bc3E222512Ca7")
	// amount, _ := big.NewInt(0).SetString("100000000000000000000", 10)
	// token := common.HexToAddress("0x44fe1AB958095a877029352E45E6F097c62A10dd")

	// timeNow := time.Now().Add(2 * time.Hour).Unix()
	// expireTime := big.NewInt(timeNow)
	// fmt.Printf("Expire Time (Unix): %d\n", expireTime.Int64())

	// orderId := big.NewInt(101)
	// contractAddr := common.HexToAddress("0xDA2AA25656958B3529dCEffA0D6356CaDcef1961")
	// fromChainId := big.NewInt(0)   // amax chainId
	// toChainId := big.NewInt(12248) // eva testnet chainId

	key1 := events.GetPrivate(config.Manager.Config.Secret.EvaContractConfig.Signer_1)
	if key1 == "" {
		key1 = "0x92383f4f530b9cb92539ef3382b99a2374f2194b952167b2dddafe4de7af5c5f"
	}
	privKeyHex1 := key1
	key2 := events.GetPrivate(config.Manager.Config.Secret.EvaContractConfig.Signer_2)
	if key2 == "" {
		key2 = "0x22ef499f6accebd0e8963eb82a39d738954669893c89bf3a12fd01764d9956ba"
	}
	privKeyHex2 := key2
	priv1, _ := crypto.HexToECDSA(privKeyHex1[2:])
	priv2, _ := crypto.HexToECDSA(privKeyHex2[2:])
	privateKeys := []*ecdsa.PrivateKey{priv1, priv2}

	packed := Erc20AbiPacked(to, amount, orderId, fromChainId, toChainId, token, contractAddr)

	allSigners, sigs, err := PackedSigns(packed, privateKeys)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return nil, nil
	}

	fmt.Printf("All Signers: %v\n", allSigners)
	for i, sig := range sigs {
		fmt.Printf("Signature %d: 0x%x\n", i, sig)
	}

	return allSigners, sigs
}

func WithdrawEthSignatures(to common.Address, amount, orderId, fromChainId, toChainId *big.Int, contractAddr common.Address) ([]common.Address, [][]byte) {
	key1 := events.GetPrivate(config.Manager.Config.Secret.EvaContractConfig.Signer_1)
	if key1 == "" {
		key1 = "0x92383f4f530b9cb92539ef3382b99a2374f2194b952167b2dddafe4de7af5c5f"
	}
	privKeyHex1 := key1
	key2 := events.GetPrivate(config.Manager.Config.Secret.EvaContractConfig.Signer_2)
	if key2 == "" {
		key2 = "0x22ef499f6accebd0e8963eb82a39d738954669893c89bf3a12fd01764d9956ba"
	}
	privKeyHex2 := key2
	priv1, _ := crypto.HexToECDSA(privKeyHex1[2:])
	priv2, _ := crypto.HexToECDSA(privKeyHex2[2:])
	privateKeys := []*ecdsa.PrivateKey{priv1, priv2}

	packed := EthAbiPacked(to, amount, orderId, fromChainId, toChainId, contractAddr)

	allSigners, sigs, err := PackedSigns(packed, privateKeys)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return nil, nil
	}

	fmt.Printf("All Signers: %v\n", allSigners)
	for i, sig := range sigs {
		fmt.Printf("Signature %d: 0x%x\n", i, sig)
	}

	return allSigners, sigs
}

// keccak256(abi.encodePacked("ORDER", order.to, order.amount, orderId, order.chainId, address(this), block.chainid))
func OrderAbiPacked(to common.Address, amount, orderId, fromChainId, toChainId *big.Int, contractAddr common.Address) []byte {
	// "ORDER" -> []byte("ORDER")
	packed := []byte("ORDER")

	// to (address, 20 bytes)
	// string 类型
	packed = append(packed, []byte(to.String())...)

	// amount (uint256, 32 bytes)
	amountBytes := make([]byte, 32)
	amount.FillBytes(amountBytes)
	packed = append(packed, amountBytes...)

	// orderId (uint256, 32 bytes)
	orderBytes := make([]byte, 32)
	orderId.FillBytes(orderBytes)
	packed = append(packed, orderBytes...)

	// toChainId (uint256, 32 bytes)
	toChainIdBytes := make([]byte, 32)
	toChainId.FillBytes(toChainIdBytes)
	packed = append(packed, toChainIdBytes...)

	// contractAddr (address, 20 bytes)
	packed = append(packed, contractAddr.Bytes()...)

	// fromChainId (uint256, 32 bytes)
	fromChainIdBytes := make([]byte, 32)
	fromChainId.FillBytes(fromChainIdBytes)
	packed = append(packed, fromChainIdBytes...)

	fmt.Printf("packed: %x\n", packed)

	return packed
}

func RefundSignatures(to common.Address, amount, orderId, fromChainId, toChainId *big.Int, contractAddr common.Address) ([]common.Address, [][]byte) {
	key1 := events.GetPrivate(config.Manager.Config.Secret.EvaContractConfig.Signer_1)
	if key1 == "" {
		key1 = "0x92383f4f530b9cb92539ef3382b99a2374f2194b952167b2dddafe4de7af5c5f"
	}
	privKeyHex1 := key1
	key2 := events.GetPrivate(config.Manager.Config.Secret.EvaContractConfig.Signer_2)
	if key2 == "" {
		key2 = "0x22ef499f6accebd0e8963eb82a39d738954669893c89bf3a12fd01764d9956ba"
	}
	privKeyHex2 := key2
	priv1, _ := crypto.HexToECDSA(privKeyHex1[2:])
	priv2, _ := crypto.HexToECDSA(privKeyHex2[2:])
	privateKeys := []*ecdsa.PrivateKey{priv1, priv2}

	packed := OrderAbiPacked(to, amount, orderId, fromChainId, toChainId, contractAddr)

	allSigners, sigs, err := PackedSigns(packed, privateKeys)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return nil, nil
	}

	fmt.Printf("All Signers: %v\n", allSigners)
	for i, sig := range sigs {
		fmt.Printf("Signature %d: 0x%x\n", i, sig)
	}

	return allSigners, sigs
}

func OrderStatusSignatures(to common.Address, amount, orderId, fromChainId, toChainId *big.Int, contractAddr common.Address) ([]common.Address, [][]byte) {
	key1 := events.GetPrivate(config.Manager.Config.Secret.EvaContractConfig.Signer_1)
	if key1 == "" {
		key1 = "0x92383f4f530b9cb92539ef3382b99a2374f2194b952167b2dddafe4de7af5c5f"
	}
	privKeyHex1 := key1
	key2 := events.GetPrivate(config.Manager.Config.Secret.EvaContractConfig.Signer_2)
	if key2 == "" {
		key2 = "0x22ef499f6accebd0e8963eb82a39d738954669893c89bf3a12fd01764d9956ba"
	}
	privKeyHex2 := key2
	priv1, _ := crypto.HexToECDSA(privKeyHex1[2:])
	priv2, _ := crypto.HexToECDSA(privKeyHex2[2:])
	privateKeys := []*ecdsa.PrivateKey{priv1, priv2}

	packed := OrderAbiPacked(to, amount, orderId, fromChainId, toChainId, contractAddr)

	allSigners, sigs, err := PackedSigns(packed, privateKeys)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return nil, nil
	}

	fmt.Printf("All Signers: %v\n", allSigners)
	for i, sig := range sigs {
		fmt.Printf("Signature %d: 0x%x\n", i, sig)
	}

	return allSigners, sigs
}
