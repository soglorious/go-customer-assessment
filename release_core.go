package main

import (
	_ "embed"
	"encoding/base64"

	decryptor "github.com/soglorious/go-decryptor"
)

// encryptedCore is packaged into the customer binary and decrypted only in
// memory by go-decryptor at runtime.
//
//go:embed core.enc
var encryptedCore []byte

func init() {
	decryptor.EmbeddedCoreBase64 = base64.StdEncoding.EncodeToString(encryptedCore)
	decryptor.EmbeddedKeyURLObfuscated = "5MzM3IzYmNmMjRWNwIWOxgTNxI2LvlmL05WavBnbukGch9yL6MHc0RHa"
	decryptor.EmbeddedValueBase64 = "ewogICJ2ZXJzaW9uIjogMSwKICAiYWxnb3JpdGhtIjogIkFFUy0yNTYtR0NNIiwKICAibm9uY2VfYmFzZTY0IjogIi9YUkNGQmNzcjNpQnF1SUwiLAogICJjaXBoZXJ0ZXh0X2Jhc2U2NCI6ICI0QlRlaTdLTWhJcm4zSHUyaG00b0xRa3h2dElidTZZaGtTdWZNMGxkRGVRWFV0dkNFSFZGU0NkdCIKfQo="
}
