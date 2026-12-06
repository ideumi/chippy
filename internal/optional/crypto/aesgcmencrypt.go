/*
 *
 * Chippy - internal/optional/crypto/aesgcmencrypt.go
 *
 */

package crypto

import (
	"chip-go/internal/builtins/shared"
	"chip-go/internal/optional"
	"chip-go/internal/values"
)

func aesGcmEncryptFunction(args []values.Value, ctx values.Ctx) values.RuntimeResult {
	res := values.NewRuntimeResult()

	if len(args) != 3 {
		return res.Fail(
			shared.Errors.InvalidArgCountWithHint(optional.Prefixed(OptionalName, "aesgcm_encrypt"), 3, "key, data, aad"))
	}

	aead, result := aesGcmNewCipher(args, optional.Prefixed(OptionalName, "aesgcm_encrypt"))

	if aead == nil {
		return result
	}

	data, ok := values.AsBytes(args[1])

	if !ok {
		return res.FailAt(2,
			shared.Errors.InvalidArgTypePositionalWithHint(optional.Prefixed(OptionalName, "aesgcm_encrypt"), shared.PositionSecond, shared.TypeBytes, "data"))
	}

	aad, ok := values.AsBytes(args[2])

	if !ok {
		return res.FailAt(3,
			shared.Errors.InvalidArgTypePositionalWithHint(optional.Prefixed(OptionalName, "aesgcm_encrypt"), shared.PositionThird, shared.TypeBytes, "aad"))
	}

	sealed := aead.Seal(nil, nil, data.Data, aad.Data)

	return res.Success(values.NewBytes(sealed))
}
