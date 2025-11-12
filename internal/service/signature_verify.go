package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	v1 "eva-bridge-evm-go/api/v1"
	"eva-bridge-evm-go/internal/constant"
	"eva-bridge-evm-go/internal/global"
	"eva-bridge-evm-go/internal/log"
	"strings"

	"github.com/armoniax/eos-go"
	"github.com/armoniax/eos-go/ecc"
)

func SignatureVerify(ctx context.Context, in v1.SigVerifyReq) (bool, error) {
	// EOS/AMAX chain
	// 签名 -》公钥 -》验证公钥 -》验证签名
	sig := ecc.MustNewAMASignature(in.Signature)
	var digest []byte

	msg, err := json.Marshal(in.Message)
	if err != nil {
		return false, err
	}

	if in.Scope != "" && in.ExPiration != "" {
		digest = NewTxSignDigest(in.WalletAddress, in.Scope, in.Authority, in.ExPiration, in.ChainId)
	} else {
		digest = sigDigest(msg)
	}

	pk, err := sig.PublicKey(digest)
	if err != nil {
		log.Logger.Errorf("sign to pubkey error: %v", err)
		return false, err
	}

	var verified bool
	amaxUrl := global.AmaxRpc
	client := eos.New(amaxUrl)

	// 公钥验证下，用以realme找回账号时，签名是新生成的pubkey来签名
	if strings.HasPrefix(in.NewPublicKey, "AM") && len(in.NewPublicKey) == 52 {
		if pk.String() == in.NewPublicKey {
			verified = true
		}
	} else {
		account, err := client.GetAccount(ctx, eos.AccountName(in.WalletAddress))
		if err != nil {
			log.Logger.Errorf("GetAccount, account: %s, error: %v", in.WalletAddress, err)
			return false, err
		}

	OuterLoop:
		for _, permission := range account.Permissions {
			for _, key := range permission.RequiredAuth.Keys {
				if key.PublicKey.String() == pk.String() {
					verified = true
					break OuterLoop
				}
			}
		}
	}

	//验证签名
	ok := sig.Verify(digest, pk)
	if ok {
		verified = true
	}

	return verified, nil
}

func sigDigest(payload []byte) []byte {
	h := sha256.New()
	_, _ = h.Write(payload)

	digest := h.Sum(nil)
	return digest
}

// NewTxSignDigest 构造交易签名验证方法
func NewTxSignDigest(address, scope, authority, expiration, chainId string) []byte {
	abi, err := eos.NewABI(strings.NewReader(constant.AbiString))
	if err != nil {
		log.Logger.Errorf("new amax abi error: %v", err)
		return nil
	}

	signAction := NewSignAction(eos.AN(address), "", abi, scope, authority)

	tx := eos.NewTransaction([]*eos.Action{signAction}, nil)
	tx.Expiration, _ = eos.ParseJSONTime(expiration)

	signedTx := eos.NewSignedTransaction(tx)

	txdata, _, err := signedTx.PackedTransactionAndCFD()
	if err != nil {
		log.Logger.Errorf("packed sign tx error: %s", err.Error())
		return nil
	}

	chainID, err := hex.DecodeString(chainId)
	if err != nil {
		log.Logger.Errorf("hex decode chainId error: %s", err.Error())
		return nil
	}

	digest := eos.SigDigest(chainID, txdata, nil)

	return digest
}

func NewSignAction(payer, account eos.AccountName, abi *eos.ABI, scope, authority string) *eos.Action {
	identity := constant.Identity{
		Scope: eos.Name(scope),
		Permission: eos.PermissionLevel{
			Actor:      payer,
			Permission: eos.PN(authority),
		},
	}

	abiData, err := json.Marshal(identity)
	if err != nil {
		log.Logger.Errorf("json marshal error: %v", err)
		return nil
	}

	data, err := abi.EncodeStruct("identity", abiData)
	if err != nil {
		log.Logger.Errorf("encode action error: %v", err)
		return nil
	}

	actionData := eos.NewActionData(hex.EncodeToString(data))

	return &eos.Action{
		Account: account,
		Name:    eos.ActN("identity"),
		Authorization: []eos.PermissionLevel{
			{Actor: payer, Permission: eos.PN(authority)},
		},
		ActionData: actionData,
	}
}
