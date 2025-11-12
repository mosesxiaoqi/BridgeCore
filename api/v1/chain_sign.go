package v1

// SigVerifyReq FIXME: 新增的参数，用户找回账号时，会生成新的公私钥对，用新的私钥进行签名，验证签名如果用账号查找对应的公钥是老的公钥，所以这里传新的公钥，以验证新的公钥和新的私钥是否是一对的
type SigVerifyReq struct {
	Signature     string      `form:"signature" json:"signature" binding:"required"`
	Message       interface{} `form:"message" json:"message"`
	Authority     string      `form:"authority" json:"authority" binding:"required"` //账号对应的权限
	ChainId       string      `form:"chain_id" json:"chain_id"`
	WalletAddress string      `form:"wallet_address" json:"wallet_address"`
	Scope         string      `form:"scope" json:"scope"`                   // "anchor.link.d"
	ExPiration    string      `form:"expiration" json:"expiration"`         // "2022-10-09T03:33:13"
	NewPublicKey  string      `form:"new_public_key" json:"new_public_key"` // 用户新的公钥
}
