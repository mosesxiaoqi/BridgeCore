package v1

type ClaimWDReq struct {
	OrderId          int64  `json:"order_id"`
	ToAddress        string `json:"to_address"`
	ExpectedContract string `json:"expected_contract"`
	Quantity         string `json:"quantity"`
	FromChainId      int64  `json:"from_chain_id"`
	Actor            string `json:"actor"`
	Account          string `json:"account"`
}
