package service

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"eva-bridge-evm-go/internal/aws_kms"
	"eva-bridge-evm-go/internal/config"
	"eva-bridge-evm-go/internal/constant"
	"eva-bridge-evm-go/internal/core/aes_crypto"
	"eva-bridge-evm-go/internal/global"
	"eva-bridge-evm-go/internal/log"
	"eva-bridge-evm-go/internal/model"
	"fmt"
	"strings"
	"time"

	"github.com/armoniax/eos-go"
	"github.com/armoniax/eos-go/ecc"
)

func SignAndPush(ctx context.Context, amaxApi *model.AmaxApi) (string, error) {
	_, packedTrx, err := SignTransaction(ctx, amaxApi)
	if err != nil {
		log.Logger.Errorf("sign transaction err: %s", err.Error())
		return "", err
	}

	txHash, err := PushTransaction(ctx, amaxApi.Api, packedTrx)
	if err != nil {
		log.Logger.Warnf("push transaction err: %s", err.Error())
		return "", err
	}

	return txHash, nil
}

func SignTransaction(ctx context.Context, amaxApi *model.AmaxApi) (*eos.SignedTransaction, *eos.PackedTransaction, error) {
	var (
		packed *eos.PackedTransaction
		signed *eos.SignedTransaction
		err    error
	)

	kmsKeyId := config.Manager.Config.Secret.AmaxContractConfig.KmsKeyId
	signType := strings.ToLower(config.Manager.Config.Secret.AmaxContractConfig.SignType)
	// 加密私钥的密钥
	enSecretKey := config.Manager.Config.Secret.AmaxContractConfig.EncryptSecretKey
	// aes加密后的密文
	encryptKey := getPrivatekey(amaxApi.AdminAccount)

	accPrivatekey, err := aes_crypto.ParseAesEncrypt(encryptKey, enSecretKey)
	if err != nil {
		log.Logger.Errorf("parse encrypt private key err: %s", err.Error())
		return nil, nil, err
	}

	if accPrivatekey == "" {
		log.Logger.Error("parse aes enccrypt private key is nil")
		return nil, nil, err
	}

	switch signType {
	case constant.SignTypeLocal:
		keyBag := &eos.KeyBag{}
		err = keyBag.ImportAmaxPrivateKey(ctx, accPrivatekey)
		if err != nil {
			log.Logger.Errorf("account: %s, import private key err: %s", amaxApi.AdminAccount, err.Error())
			return nil, nil, err
		}
		amaxApi.Api.SetSigner(keyBag)
		signed, packed, err = amaxApi.Api.SignTransaction(ctx, amaxApi.Tx, amaxApi.TxOpts.ChainID, eos.CompressionNone)
		if err != nil {
			return nil, nil, err
		}
	case constant.SignTypeKms:
		stx := eos.NewSignedTransaction(amaxApi.Tx)
		txdata, cfd, err := stx.PackedTransactionAndCFD()
		if err != nil {
			return nil, nil, err
		}
		sigDigest := eos.SigDigest(amaxApi.TxOpts.ChainID, txdata, cfd)

		_, signature, err := aws_kms.KmsSignResult(kmsKeyId, sigDigest)
		if err != nil {
			return nil, nil, err
		}

		if signature == "" {
			return nil, nil, errors.New("kms signature is null")
		}

		sig := ecc.MustNewAMASignature(signature)
		stx.Signatures = append(stx.Signatures, sig)
		packed, err = stx.Pack(eos.CompressionNone)
		if err != nil {
			return nil, nil, err
		}
	}

	return signed, packed, nil
}

func PushTransaction(ctx context.Context, api *eos.API, packedTrx *eos.PackedTransaction) (string, error) {
	response, err := api.PushTransaction(ctx, packedTrx)
	if err != nil {
		return "", err
	}

	txHash := strings.ToUpper(hex.EncodeToString(response.Processed.ID))

	return txHash, nil
}

func GetApi(ctx context.Context) (api *eos.API, txOpts *eos.TxOptions, err error) {
	rpc := global.AmaxRpc
	api = eos.New(rpc)
	txOpts = &eos.TxOptions{}
	if err := txOpts.FillFromChain(ctx, api); err != nil {
		log.Logger.Errorf("filling tx opts: %s", err.Error())
		return nil, nil, err
	}

	return api, txOpts, nil
}

func getPrivatekey(account string) string {
	if privakey, ok := global.ContracPrivateKeyMap[account]; ok {
		return privakey
	} else {
		return ""
	}
}

func unpackTrx(packedTrx string) *eos.PackedTransaction {
	var packedTx *eos.PackedTransaction
	err := json.Unmarshal(packedTrxData(packedTrx), &packedTrx)
	if err != nil {
		log.Logger.Errorf("unmarshaling to PackedTransaction: %s, packedTx: %s", err.Error(), packedTrx)
	}

	return packedTx
}

func packedTrxData(packedTrx string) []byte {
	return []byte(fmt.Sprintf(`
		{
		"signatures": [
		  "SIG_K1_KVS4F5btPjNoM26Zp1nSGj31L4CS9YLw2czvkZL5X5FZS2boKBPCntvVnXqx9grmGt5jpbtTpqZb6wCTi2jsximyH2JnG6"
		],
		"compression": "none",
		"packed_context_free_data": "",
		"packed_trx": "%v"
	  }
	`, packedTrx))
}

// RetryPush 重试提交交易
func RetryPush(ctx context.Context, amaxApi *model.AmaxApi) (string, error) {
	var txid string
	var err error

	for i := 0; i < 3; i++ {
		txid, err = SignAndPush(ctx, amaxApi)
		if err != nil {
			time.Sleep(time.Millisecond * 500)
		}

		if txid != "" {
			break
		}
	}

	return txid, err
}
