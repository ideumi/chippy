/*
 *
 * Chippy - internal/optional/crypto/aesgcmdecrypt.go
 *
 */

package crypto

import (
	"chip-go/internal/builtins/shared"
	"chip-go/internal/constants"
	"chip-go/internal/optional"
	"chip-go/internal/values"
)

func aesGcmDecryptFunction(args []values.Value, ctx values.Ctx) values.RuntimeResult {
	res := values.NewRuntimeResult()

	if len(args) != 3 {
		return res.Fail(
			shared.Errors.InvalidArgCountWithHint(optional.Prefixed(OptionalName, "aesgcm_decrypt"), 3, "key, data, aad"))
	}

	aead, result := aesGcmNewCipher(args, optional.Prefixed(OptionalName, "aesgcm_decrypt"))

	if aead == nil {
		return result
	}

	data, ok := values.AsBytes(args[1])

	if !ok {
		return res.FailAt(2,
			shared.Errors.InvalidArgTypePositionalWithHint(optional.Prefixed(OptionalName, "aesgcm_decrypt"), shared.PositionSecond, shared.TypeBytes, "data"))
	}

	aad, ok := values.AsBytes(args[2])

	if !ok {
		return res.FailAt(3,
			shared.Errors.InvalidArgTypePositionalWithHint(optional.Prefixed(OptionalName, "aesgcm_decrypt"), shared.PositionThird, shared.TypeBytes, "aad"))
	}

	plaintext, err := aead.Open(nil, nil, data.Data, aad.Data)

	if err != nil {
		return res.Success(values.NewString(constants.STR_ERR))
	}

	return res.Success(values.NewBytes(plaintext))
}
