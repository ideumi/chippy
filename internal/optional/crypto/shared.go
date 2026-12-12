/*
 *
 * Chippy - internal/optional/crypto/shared.go
 *
 */

package crypto

import (
	"chip-go/internal/builtins/shared"
	"chip-go/internal/values"

	"crypto/aes"
	"crypto/cipher"
)

const (
	aesGcmKeySize = 32 // Force AES-256
)

func aesGcmNewCipher(args []values.Value, fnName string) (cipher.AEAD, values.RuntimeResult) {
	res := values.NewRuntimeResult()

	key, ok := values.AsBytes(args[0])

	if !ok {
		return nil, res.FailAt(1,
			shared.Errors.InvalidArgTypePositionalWithHint(fnName, shared.PositionFirst, shared.TypeBytes, "key"))
	}

	if len(key.Data) != aesGcmKeySize {
		return nil, res.FailAt(1,
			shared.Errors.InvalidValue("Key must be exactly 32 bytes"))
	}

	block, err := aes.NewCipher(key.Data)

	if err != nil {
		return nil, res.FailAt(1, "Failed to create AES-256 cipher: "+err.Error())
	}

	aead, err := cipher.NewGCMWithRandomNonce(block)

	if err != nil {
		return nil, res.FailAt(1, "Failed to create GCM cipher: "+err.Error())
	}

	return aead, values.RuntimeResult{}
}
