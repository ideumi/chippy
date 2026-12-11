/*
 *
 * Chippy - internal/optional/crypto/argon2id.go
 *
 */

package crypto

import (
	"chip-go/internal/builtins/shared"
	"chip-go/internal/optional"
	"chip-go/internal/values"

	"golang.org/x/crypto/argon2"
)

// https://datatracker.ietf.org/doc/html/rfc9106

const (
	argon2idTimeCostMin        = 1               // RFC 9106: t is at least 1
	argon2idTimeCostMax        = 100             // DoS cap: RFC allows up to 2^32-1
	argon2idThreadsMin         = 1               // RFC 9106: p is at least 1
	argon2idThreadsMax         = 255             // Go: x/crypto's IDKey takes threads as a uint8
	argon2idKeyLenMin          = 4               // RFC 9106: tag length is at least 4 bytes
	argon2idKeyLenMax          = 64 * 1024       // DoS cap: RFC allows up to 2^32-1
	argon2idMinMemoryPerThread = 8               // RFC 9106: m >= 8p
	argon2idMemoryMaxKiB       = 2 * 1024 * 1024 // DoS cap: RFC allows up to 2^32-1 KiB
)

func argon2idFunction(args []values.Value, ctx values.Ctx) values.RuntimeResult {
	res := values.NewRuntimeResult()

	if len(args) != 6 {
		return res.Fail(
			shared.Errors.InvalidArgCountWithHint(optional.Prefixed(OptionalName, "argon2id"), 6, "password, salt, timeCost, memoryKiB, threads, keyLen"))
	}

	password, ok := values.AsString(args[0])

	if !ok {
		return res.FailAt(1,
			shared.Errors.InvalidArgTypePositionalWithHint(optional.Prefixed(OptionalName, "argon2id"), shared.PositionFirst, shared.TypeString, "password"))
	}

	salt, ok := values.AsBytes(args[1])

	if !ok {
		return res.FailAt(2,
			shared.Errors.InvalidArgTypePositionalWithHint(optional.Prefixed(OptionalName, "argon2id"), shared.PositionSecond, shared.TypeBytes, "salt"))
	}

	timeRaw, err := args[2].AsInt()

	if err != nil {
		return res.FailAt(3,
			shared.Errors.InvalidArgTypePositionalWithHint(optional.Prefixed(OptionalName, "argon2id"), shared.PositionThird, shared.TypeNumber, "timeCost"))
	}

	memoryRaw, err := args[3].AsInt()

	if err != nil {
		return res.FailAt(4,
			shared.Errors.InvalidArgTypePositionalWithHint(optional.Prefixed(OptionalName, "argon2id"), shared.PositionFourth, shared.TypeNumber, "memoryKiB"))
	}

	threadsRaw, err := args[4].AsInt()

	if err != nil {
		return res.FailAt(5,
			shared.Errors.InvalidArgTypePositionalWithHint(optional.Prefixed(OptionalName, "argon2id"), shared.PositionFifth, shared.TypeNumber, "threads"))
	}

	keyLenRaw, err := args[5].AsInt()

	if err != nil {
		return res.FailAt(6,
			shared.Errors.InvalidArgTypePositionalWithHint(optional.Prefixed(OptionalName, "argon2id"), shared.PositionSixth, shared.TypeNumber, "keyLen"))
	}

	if timeRaw < argon2idTimeCostMin || timeRaw > argon2idTimeCostMax {
		return res.FailAt(3, shared.Errors.InvalidValue("Time cost must be between 1 and 100"))
	}

	if threadsRaw < argon2idThreadsMin || threadsRaw > argon2idThreadsMax {
		return res.FailAt(5, shared.Errors.InvalidValue("Thread count must be between 1 and 255"))
	}

	// The block count m' is m rounded down to a multiple of 4p, which the algorithm
	// applies internally

	if memoryRaw < argon2idMinMemoryPerThread*threadsRaw || memoryRaw > argon2idMemoryMaxKiB {
		return res.FailAt(4, shared.Errors.InvalidValue("Memory must be between 8 times the thread count and 2 * 1024 * 1024"))
	}

	if keyLenRaw < argon2idKeyLenMin || keyLenRaw > argon2idKeyLenMax {
		return res.FailAt(6, shared.Errors.InvalidValue("Key length must be between 4 and 65536"))
	}

	key := argon2.IDKey([]byte(password.Value), salt.Data, uint32(timeRaw), uint32(memoryRaw), uint8(threadsRaw), uint32(keyLenRaw))

	return res.Success(values.NewBytes(key))
}
