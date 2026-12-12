/*
 *
 * Chippy - internal/optional/tls/tlsopen.go
 *
 */

package tls

import (
	"chip-go/internal/builtins/shared"
	"chip-go/internal/constants"
	"chip-go/internal/optional"
	"chip-go/internal/values"
	"crypto/tls"
	"net"
	"strconv"
)

func tlsopenFunction(args []values.Value, ctx values.Ctx) values.RuntimeResult {
	res := values.NewRuntimeResult()

	if len(args) != 4 {
		return res.Fail(
			shared.Errors.InvalidArgCountWithHint(optional.Prefixed(OptionalName, "open"), 4, "host, port, verify, minVersion"))
	}

	hostStr, ok := values.AsString(args[0])

	if !ok {
		return res.FailAt(1,
			shared.Errors.InvalidArgTypePositionalWithHint(
				optional.Prefixed(OptionalName, "open"), shared.PositionFirst, shared.TypeString, "host"))
	}

	portNum := args[1]

	if !portNum.IsNumber() {
		return res.FailAt(2,
			shared.Errors.InvalidArgTypePositionalWithHint(
				optional.Prefixed(OptionalName, "open"), shared.PositionSecond, shared.TypeNumber, "port"))
	}

	port64, err := portNum.AsInt()

	if err != nil {
		return res.Failure(err)
	}

	port := int(port64)

	if port < 1 || port > 65535 {
		return res.FailAt(2, shared.Errors.InvalidValue("Port must be between 1 and 65535"))
	}

	verifyArg := args[2]

	if !verifyArg.IsNumber() {
		return res.FailAt(3,
			shared.Errors.InvalidArgTypePositionalWithHint(
				optional.Prefixed(OptionalName, "open"), shared.PositionThird, shared.TypeNumber, "verify"))
	}

	verify := verifyArg.IsTrue()

	minVersionArg := args[3]

	if !minVersionArg.IsNumber() {
		return res.FailAt(4,
			shared.Errors.InvalidArgTypePositionalWithHint(
				optional.Prefixed(OptionalName, "open"), shared.PositionFourth, shared.TypeNumber, "minVersion"))
	}

	minVersion := minVersionArg.AsFloat()

	tlsConfig := &tls.Config{
		InsecureSkipVerify: !verify,
		ServerName:         hostStr.Value,
	}

	if !applyMinVersion(tlsConfig, minVersion) {
		return res.FailAt(4, shared.Errors.InvalidValue("Minimum version must be 1.2 or 1.3"))
	}

	address := net.JoinHostPort(hostStr.Value, strconv.Itoa(port))
	conn, err := tls.Dial("tcp", address, tlsConfig)

	if err != nil {
		return res.Success(values.NewString(constants.STR_ERR))
	}

	handle := getNextTLSHandle(ctx)

	storeTLSHandle(ctx, handle, &TLSHandle{
		Conn:   conn,
		Mode:   "client",
		Closed: false,
	})

	return res.Success(values.NewNumber(handle))
}
