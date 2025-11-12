package constant

import (
	"crypto/rand"
	"eva-bridge-evm-go/internal/global"
	"math/big"
	"regexp"

	"github.com/armoniax/eos-go"
)

const (
	InternalError        = 9000
	BindParamsError      = 9001
	VerifySignError      = 10002
	UserNameExistError   = 10003
	UnderReviewError     = 10004
	SigVerifyFailedError = 10005
	UploadLimitError     = 10006
	UploadTypeError      = 10007
	MusicNotExistError   = 10008
	AccountNotExistError = 10009
	MusicNotPassError    = 10010
	AccSongVotedError    = 10011
)

const (
	BannerRedisKey = "starnest_banner_config_%v_%v"
	RatesRedisKey  = "starnest_token:rates"
	SignTypeLocal  = "local" // 本地私钥签名
	SignTypeKms    = "kms"   // kms签名

	ContextWalletAddress = "wallet-address"
	ContextChainID       = "chain-id"
	HeaderContextChainID = "header-chain-id"

	ProdChainId        = "2403d6f602a87977f898aa3c62c79a760f458745904a15b3cd63a106f62adc16"
	DevChainId         = "49e0b3cb94bf3308ff65219b6c12e5ab96fdaee52cc2a47366e17a2bbcb157fc"
	IPfsXdao           = "https://xdao.mypinata.cloud/ipfs/"
	InternalErrMsg     = "internal error"
	ParamsErrorMsg     = "the request parameter is illegal"
	NameExistMsg       = "the name must not be repeated"
	UnderReviewMsg     = "under review, please do not repeat submission"
	SigVerifyFailedMsg = "signature verification failed"
	UploadLimitMsg     = "the uploaded file exceeds the limit"
	UploadTypeMsg      = "the file type does not match"
	MusicNotExistMsg   = "the music not exist"
	AccountNotExistMsg = "the account not exist"
	MusicNotPassMsg    = "the music not pass"
	AccVotedMsg        = "the song had voted"
)

var numPattern = regexp.MustCompile(`^\d+$|^\d+[.]\d+$`)

func IsNumber(s string) bool {
	return numPattern.MatchString(s)
}

func RandInt64(min, max int64) int64 {
	if min >= max || max == 0 {
		return max
	}

	result, _ := rand.Int(rand.Reader, big.NewInt(max-min))

	return result.Int64() + min
}

var AbiString = `
{
    "version": "amax::abi/1.1", 
    "types": [
        {
            "new_type_name": "chain_alias", 
            "type": "uint8"
        }, 
        {
            "new_type_name": "chain_id", 
            "type": "checksum256"
        }, 
        {
            "new_type_name": "request_flags", 
            "type": "uint8"
        }
    ], 
    "structs": [
        {
            "base": "", 
            "name": "permission_level", 
            "fields": [
                {
                    "name": "actor", 
                    "type": "name"
                }, 
                {
                    "name": "permission", 
                    "type": "name"
                }
            ]
        }, 
        {
            "base": "", 
            "name": "action", 
            "fields": [
                {
                    "name": "account", 
                    "type": "name"
                }, 
                {
                    "name": "name", 
                    "type": "name"
                }, 
                {
                    "name": "authorization", 
                    "type": "permission_level[]"
                }, 
                {
                    "name": "data", 
                    "type": "identity"
                }
            ]
        }, 
        {
            "base": "", 
            "name": "identity", 
            "fields": [
                {
                    "name": "scope", 
                    "type": "name"
                }, 
                {
                    "name": "permission", 
                    "type": "permission_level?"
                }
            ]
        }
    ], 
    "actions": [ ], 
    "tables": [ ], 
    "ricardian_clauses": [ ], 
    "error_messages": [ ], 
    "abi_extensions": [ ], 
    "variants": [
        {
            "name": "variant_id", 
            "types": [
                "chain_alias", 
                "chain_id"
            ]
        }, 
        {
            "name": "variant_req", 
            "types": [
                "action", 
                "action[]", 
                "transaction", 
                "identity"
            ]
        }
    ]
}
`

type Identity struct {
	Scope      eos.Name            `json:"scope"`
	Permission eos.PermissionLevel `json:"permission"`
}

func IsAuType(ext string) bool {
	var isAuType bool
	if _, ok := global.AuTypes[ext]; ok {
		isAuType = true
	}

	return isAuType
}

func IsAvType(ext string) bool {
	var isAvType bool
	if _, ok := global.AvTypes[ext]; ok {
		isAvType = true
	}

	return isAvType
}

func IsImageType(ext string) bool {
	var isImageType bool
	if _, ok := global.ImageTypes[ext]; ok {
		isImageType = true
	}

	return isImageType
}
