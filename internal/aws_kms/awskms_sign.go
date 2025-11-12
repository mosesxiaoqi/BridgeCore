package aws_kms

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"fmt"
	"log"
	"math/big"
	"time"

	"github.com/armoniax/eos-go/btcsuite/btcd/btcec"
	"github.com/armoniax/eos-go/btcsuite/btcutil/base58"
	"github.com/armoniax/eos-go/ecc"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/kms"
	"golang.org/x/crypto/ripemd160"
)

var N *big.Int
var NHalf *big.Int

func init() {
	N = big.NewInt(0)
	N.SetString("FFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFEBAAEDCE6AF48A03BBFD25E8CD0364141", 16)

	NHalf = big.NewInt(0)
	NHalf.Div(N, big.NewInt(2))
}

type KMSEncryptAPI interface {
	Sign(ctx context.Context,
		params *kms.SignInput,
		optFns ...func(*kms.Options)) (*kms.SignOutput, error)
}

func ripemd160checksumHashCurve(in []byte, curve ecc.CurveID) []byte {
	h := ripemd160.New()
	_, _ = h.Write(in) // this implementation has no error path

	// FIXME: this seems to be only rolled out to the `SIG_` things..
	// proper support for importing `EOS` keys isn't rolled out into `dawn4`.
	_, _ = h.Write([]byte(curve.String())) // conditionally ?
	sum := h.Sum(nil)
	return sum[:4]
}

func innerK1Signature(content []byte) string {
	checksum := ripemd160checksumHashCurve(content, ecc.CurveK1)
	buf := append(content[:], checksum...)
	return "SIG_K1_" + base58.Encode(buf)
}

func isCanonical(compactSig []byte) bool {
	// From EOS's codebase, our way of doing Canonical sigs.
	// https://steemit.com/steem/@dantheman/steem-and-bitshares-cryptographic-security-update
	//
	// !(c.data[1] & 0x80)
	// && !(c.data[1] == 0 && !(c.data[2] & 0x80))
	// && !(c.data[33] & 0x80)
	// && !(c.data[33] == 0 && !(c.data[34] & 0x80));

	d := compactSig
	t1 := (d[1] & 0x80) == 0
	t2 := !(d[1] == 0 && ((d[2] & 0x80) == 0))
	t3 := (d[33] & 0x80) == 0
	t4 := !(d[33] == 0 && ((d[34] & 0x80) == 0))
	return t1 && t2 && t3 && t4
}

// 请求aws kms api签名
func EncryptData(c context.Context, api KMSEncryptAPI, input *kms.SignInput) (*kms.SignOutput, error) {
	return api.Sign(c, input)
}

// VRS列表 27 28
func signatureVList(signature *btcec.Signature) ([][]byte, []int64) {
	vlist := []int64{27, 28}
	var list [][]byte
	for _, v := range vlist {
		var signBuffer bytes.Buffer
		signBuffer.Write(big.NewInt(v).Bytes())
		signBuffer.Write(signature.R.Bytes())
		signBuffer.Write(signature.S.Bytes())
		list = append(list, signBuffer.Bytes())
	}
	return list, vlist
}

// aws kms签名结果
// 可能请求多次接口
// 计算匹配的public key和vrs signature
func KmsSignResult(keyID string, msg []byte) (*btcec.Signature, string, error) {
	_start := time.Now().UnixMilli()

	cfg, err := config.LoadDefaultConfig(context.TODO())
	if err != nil {
		log.Println("[E]LoadDefaultConfig", err.Error())
		return nil, "", err
	}

	client := kms.NewFromConfig(cfg)

	// 获取kms公钥
	pubKeyOut, err := client.GetPublicKey(context.TODO(), &kms.GetPublicKeyInput{
		KeyId: &keyID,
	})
	if err != nil {
		log.Println("[E]GetPublicKey", err.Error())
		return nil, "", err
	}

	// get public key
	pubkey, err := PublicKeyByData(pubKeyOut.PublicKey)
	if err != nil {
		log.Println("[E]PublicKeyByByte", err.Error())
		return nil, "", err
	}

	pubkeyAmStr := AmaxEcdsaPublicKey(pubkey)

	input := &kms.SignInput{
		KeyId:            &keyID,
		Message:          msg,
		SigningAlgorithm: "ECDSA_SHA_256",
		MessageType:      "DIGEST",
	}

	loop := 1
	var signature *btcec.Signature
	isMatch := false
	var sigK1Sign string

	// 请求kms api签名(可能多次)
	for {
		kmsOut, err := EncryptData(context.TODO(), client, input)
		if err != nil {
			log.Println("[E]EncryptData", err.Error())
			continue
		}

		signature, err = btcec.ParseSignature(kmsOut.Signature, btcec.S256())
		if err != nil {
			log.Println("[E]ParseSignature=>" + err.Error())
			continue
		}

		// if signature.R.Cmp(NHalf) == 1 {
		// 	signature.R = N.Sub(N, signature.R)
		// }
		if signature.S.Cmp(NHalf) == 1 {
			signature.S = N.Sub(N, signature.S)
		}

		signLists, _ := signatureVList(signature)

		for k, v := range signLists {
			isOk := isCanonical(signLists[k])
			if !isOk {
				continue
			}
			isVerify := SignVerify(pubkey, msg, kmsOut.Signature)
			if !isVerify {
				continue
			}

			pubKey, _, err := btcec.RecoverCompact(btcec.S256(), v, msg)
			if pubKey == nil {
				continue
			}
			if err != nil {
				log.Println("[E]RecoverCompact=>" + err.Error())
				continue
			}

			amaxPkStr := AmaxBtcecPublicKey(pubKey)
			fmt.Println("AmaxPubKey", pubkeyAmStr, amaxPkStr, isOk, isVerify)

			if amaxPkStr == pubkeyAmStr && isOk && isVerify {
				sigK1Sign = innerK1Signature(v)
				// fmt.Println("sigK1Sign=>", sigK1Sign, signV[k], signature)
				isMatch = true
				break
			}
		}
		if isMatch == true {
			break
		}

		loop += 1
		if loop >= 100 {
			break
		}
	}
	_end := time.Now().UnixMilli()
	fmt.Printf("Run time %.4f s / Loop %d \n", float64(_end-_start)/1000.0, loop)
	return signature, sigK1Sign, nil
}

// ecdsa 验证签名
func SignVerify(pubkey *ecdsa.PublicKey, msg []byte, sigByte []byte) bool {
	valid := ecdsa.VerifyASN1(
		pubkey,
		msg,
		sigByte,
	)
	return valid
}
