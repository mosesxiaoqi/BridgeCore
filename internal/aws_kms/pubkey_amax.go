package aws_kms

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"

	"github.com/armoniax/eos-go/btcsuite/btcd/btcec"
	"github.com/armoniax/eos-go/btcsuite/btcutil/base58"
	"github.com/armoniax/eos-go/ecc"
	"golang.org/x/crypto/ripemd160"
)

var publicKeyPrefixCompat = "AM"
var publicKeyDataSize = new(int)

func init() {
	*publicKeyDataSize = 33
}

type innerPublicKey interface {
	key(content []byte) (*btcec.PublicKey, error)
	prefix() string
	keyMaterialSize() *int
}

type innerK1PublicKey struct{}

func newInnerK1PublicKey() innerPublicKey {
	return &innerK1PublicKey{}
}

func (p *innerK1PublicKey) key(content []byte) (*btcec.PublicKey, error) {
	key, err := btcec.ParsePubKey(content, btcec.S256())
	if err != nil {
		return nil, fmt.Errorf("parsePubKey: %w", err)
	}

	return key, nil
}

func (p *innerK1PublicKey) prefix() string {
	return publicKeyPrefixCompat
}

func (p *innerK1PublicKey) keyMaterialSize() *int {
	return publicKeyDataSize
}

type PublicKey struct {
	Curve   ecc.CurveID
	Content []byte
	Inner   innerPublicKey
}

func ripemd160checksum(in []byte, curve ecc.CurveID) []byte {
	h := ripemd160.New()
	_, _ = h.Write(in) // this implementation has no error path

	if curve != ecc.CurveK1 {
		_, _ = h.Write([]byte(curve.String()))
	}

	sum := h.Sum(nil)
	return sum[:4]
}

type publicKeyInfo struct {
	Raw       asn1.RawContent
	Algorithm pkix.AlgorithmIdentifier
	PublicKey asn1.BitString
}

// pem byte to public key byte
func PemPublicKeyByte(pemData []byte) (*ecdsa.PublicKey, error) {
	block, _ := pem.Decode(pemData)
	if block == nil {
		return nil, errors.New("failed to parse PEM block containing the public key")
	}

	pubkey, err := PublicKeyByData(block.Bytes)
	return pubkey, err
}

// public key byte
func PublicKeyByData(pkData []byte) (*ecdsa.PublicKey, error) {
	var pki publicKeyInfo
	_, err := asn1.Unmarshal(pkData, &pki)
	if err != nil {
		return nil, err
	}

	asn1Data := pki.PublicKey.RightAlign()
	_, xByte, yByte := asn1Data[0], asn1Data[1:33], asn1Data[33:]
	xBig := new(big.Int)
	xBig.SetBytes(xByte)
	yBig := new(big.Int)
	yBig.SetBytes(yByte)

	pubkey := &ecdsa.PublicKey{Curve: btcec.S256(), X: xBig, Y: yBig}
	return pubkey, nil
}

// ecdsa public key
func AmaxEcdsaPublicKey(pubkey *ecdsa.PublicKey) string {
	pubkeyByte := elliptic.MarshalCompressed(pubkey.Curve, pubkey.X, pubkey.Y)

	// ecc pub key
	eccpk := PublicKey{
		Curve:   ecc.CurveK1,
		Content: pubkeyByte,
		Inner:   newInnerK1PublicKey(),
	}

	hash := ripemd160checksum(eccpk.Content, eccpk.Curve)
	size := *publicKeyDataSize

	rawKey := make([]byte, size+4)
	copy(rawKey, eccpk.Content[:size])
	copy(rawKey[size:], hash[:4])

	pubkeyAm := publicKeyPrefixCompat + base58.Encode(rawKey)
	return pubkeyAm
}

// btcec public key
func AmaxBtcecPublicKey(pubkey *btcec.PublicKey) string {
	pubkeyByte := elliptic.MarshalCompressed(pubkey.Curve, pubkey.X, pubkey.Y)

	// ecc pub key
	eccpk := PublicKey{
		Curve:   ecc.CurveK1,
		Content: pubkeyByte,
		Inner:   newInnerK1PublicKey(),
	}

	hash := ripemd160checksum(eccpk.Content, eccpk.Curve)
	size := *publicKeyDataSize

	rawKey := make([]byte, size+4)
	copy(rawKey, eccpk.Content[:size])
	copy(rawKey[size:], hash[:4])

	pubkeyAm := publicKeyPrefixCompat + base58.Encode(rawKey)
	return pubkeyAm
}
