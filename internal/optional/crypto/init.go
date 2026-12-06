/*
 *
 * Chippy - internal/optional/crypto/init.go
 *
 */

package crypto

import (
	"chip-go/internal/optional"
	"chip-go/internal/values"
)

const OptionalName = "crypto"

func init() {
	optional.RegisterFactory(OptionalName, GetSection)
}

func GetSection() (map[string]values.Value, map[string]values.Value) {
	return getFunctions(), getConstants()
}

func getFunctions() map[string]values.Value {
	return map[string]values.Value{
		optional.Prefixed(OptionalName, "aesgcm_encrypt"): values.NewBuiltInFunction(optional.Prefixed(OptionalName, "aesgcm_encrypt"), aesGcmEncryptFunction),
		optional.Prefixed(OptionalName, "aesgcm_decrypt"): values.NewBuiltInFunction(optional.Prefixed(OptionalName, "aesgcm_decrypt"), aesGcmDecryptFunction),
		optional.Prefixed(OptionalName, "argon2id"):       values.NewBuiltInFunction(optional.Prefixed(OptionalName, "argon2id"), argon2idFunction),
	}
}

func getConstants() map[string]values.Value {
	return map[string]values.Value{}
}
