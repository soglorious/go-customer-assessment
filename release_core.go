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
}
