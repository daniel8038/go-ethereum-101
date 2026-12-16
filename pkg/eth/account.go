package eth

import (
	"crypto/ecdsa"
	"log"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

type Account struct {
	PrivateKey *ecdsa.PrivateKey
	Address    common.Address
}

func NewAccount(hexPrivateKey string) *Account {
	privateKey, err := crypto.HexToECDSA(hexPrivateKey)
	if err != nil {
		log.Fatal(err)
		panic(err)
	}
	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		log.Fatal("public key is not a valid ECDSA public key")
		panic("public key is not a valid ECDSA public key")
	}
	address := crypto.PubkeyToAddress(*publicKeyECDSA)
	return &Account{
		PrivateKey: privateKey,
		Address:    address,
	}
}
