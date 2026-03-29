package data

import (
	"Go-Minichain/utils"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

type UTXO struct {
	address       string
	amount        int64
	publicKeyHash []byte
	signature     []byte
}

// UTXO构造方法
func NewUTXO(address string, amount int64, publicKeyHash, signature []byte) *UTXO {
	return &UTXO{
		address:       address,
		amount:        amount,
		publicKeyHash: publicKeyHash,
		signature:     signature,
	}
}

func (u *UTXO) UnlockScript(publicKey *ecdsa.PublicKey, txData string) bool {
	// 验证公钥哈希
	sha256Hash := sha256.Sum256(elliptic.Marshal(elliptic.P256(), publicKey.X, publicKey.Y))
	hash160 := utils.Ripemd160Digest(sha256Hash[:])
	if hex.EncodeToString(hash160) != hex.EncodeToString(u.publicKeyHash) {
		return false
	}

	// 验证签名
	return utils.Verify([]byte(txData), u.signature, publicKey)
}

// Getter方法
func (u *UTXO) GetAddress() string {
	return u.address
}

func (u *UTXO) GetAmount() int64 {
	return u.amount
}

func (u *UTXO) GetPublicKeyHash() []byte {
	return u.publicKeyHash
}

func (u *UTXO) GetSignature() []byte {
	return u.signature
}

// ToString方法
func (u *UTXO) ToString() string {
	return "UTXO{" +
		"address=" + u.address +
		", amount=" + fmt.Sprintf("%d", u.amount) +
		", publicKeyHash=" + hex.EncodeToString(u.publicKeyHash) +
		"}"
}

func (u *UTXO) SetSignature(sign []byte) {
	u.signature = sign
}
