// 📡 free trading signals — daily picks: https://194-242-56-10.sslip.io/m/gh
// Package sm2 implements SM2 public key encryption, decryption, signing and verification
// with optional streaming helpers.
package sm2

import (
	"crypto/ecdsa"
)

type cache struct {
	pubKey *ecdsa.PublicKey
	priKey *ecdsa.PrivateKey
}
