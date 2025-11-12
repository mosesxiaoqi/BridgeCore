package amax

import (
	"github.com/armoniax/eos-go"
)

type ClaimWDS struct {
	OrderId          int64     `json:"order_id"`
	ToAddress        string    `json:"to_address"`
	ExpectedContract eos.Name  `json:"expected_contract"`
	Quantity         eos.Asset `json:"quantity"`
	FromChainId      int64     `json:"from_chain_id"`
}

func ClaimWD(actor, account eos.AccountName, data ClaimWDS) *eos.Action {

	return &eos.Action{
		Account: account,
		Name:    eos.ActN("claimwd"),
		Authorization: []eos.PermissionLevel{
			{Actor: actor, Permission: eos.PN("active")},
		},
		ActionData: eos.NewActionData(data),
	}
}
