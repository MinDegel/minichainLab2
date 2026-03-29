package data

import (
	"Go-Minichain/utils"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
)

type Account struct {
	privateKey *ecdsa.PrivateKey
	publicKey  []byte
}

func NewAccount() *Account {
	privateKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		panic(err)
	}
	publicKey := elliptic.Marshal(elliptic.P256(), privateKey.X, privateKey.Y)

	return &Account{
		privateKey: privateKey,
		publicKey:  publicKey,
	}
}

// 生成钱包地址
func (a *Account) GetAddress() string {
	// 1. 公钥SHA256哈希
	sha256Hash := sha256.Sum256(a.publicKey)
	// 2. 调用你SecurityUtil里的Ripemd160Digest（和你文件里的方法名完全一致）
	ripe160Hash := utils.Ripemd160Digest(sha256Hash[:])

	// 3. 调用Base58Util的Encode
	base58 := utils.NewBase58Util()
	versioned := append([]byte{0x00}, ripe160Hash...)
	return base58.Encode(versioned)
}

// Getter方法
func (a *Account) GetPrivateKey() *ecdsa.PrivateKey {
	return a.privateKey
}

func (a *Account) GetPublicKey() []byte {
	return a.publicKey
}

func (a *Account) GetAmount(trueUtxos []*UTXO) int64 {
	var amount int64 = 0
	address := a.GetAddress()
	for _, utxo := range trueUtxos {
		if utxo.GetAddress() == address {
			amount += utxo.GetAmount()
		}
	}
	return amount
}

func (a *Account) ToString() string {
	priBytes := a.privateKey.D.Bytes()
	return "Account{" +
		"privateKey=" + hex.EncodeToString(priBytes) +
		", publicKey=" + hex.EncodeToString(a.publicKey) +
		"}"
}
