package service

import (
	v1 "eva-bridge-evm-go/api/v1"
	"eva-bridge-evm-go/internal/chain/amax"
	"eva-bridge-evm-go/internal/log"
	"time"

	"github.com/armoniax/eos-go"
)

func ClaimWD(in v1.ClaimWDReq, txOpts *eos.TxOptions) *eos.Transaction {

	asset, err := eos.NewAssetFromString(in.Quantity)
	if err != nil {
		log.Logger.Errorf("new asset err: %s, asset: %s", err.Error(), in.Quantity)
		return nil
	}

	data := amax.ClaimWDS{
		OrderId:          in.OrderId,
		ToAddress:        in.ToAddress,
		ExpectedContract: eos.Name(in.ExpectedContract),
		Quantity:         asset,
		FromChainId:      in.FromChainId,
	}

	txAction := amax.ClaimWD(eos.AN(in.Actor), eos.AN(in.Account), data)

	tx := eos.NewTransaction([]*eos.Action{txAction}, txOpts)
	tx.SetExpiration(5 * time.Minute)

	return tx
}
