/*
 *
 * Chippy - internal/optional/tls/tlsinfo.go
 *
 */

package tls

import (
	"chip-go/internal/builtins/shared"
	"chip-go/internal/constants"
	"chip-go/internal/optional"
	"chip-go/internal/values"
	"crypto/tls"
	"fmt"
	"net"
	"strconv"
)

func tlsinfoFunction(args []values.Value, ctx values.Ctx) values.RuntimeResult {
	res := values.NewRuntimeResult()

	if len(args) != 1 {
		return res.Fail(
			shared.Errors.InvalidArgCountWithHint(optional.Prefixed(OptionalName, "info"), 1, "handle"))
	}

	handleNum := args[0]

	if !handleNum.IsNumber() {
		return res.FailAt(1,
			shared.Errors.InvalidArgTypeWithHint(
				optional.Prefixed(OptionalName, "info"), shared.TypeNumber, "handle"))
	}

	handle64, err := handleNum.AsInt()

	if err != nil {
		return res.Failure(err)
	}

	handle := int(handle64)
	tlsHandle, ok := getTLSHandle(ctx, handle)

	if !ok {
		return res.FailAt(1, shared.Errors.InvalidValue("Invalid TLS handle"))
	}

	if tlsHandle.Closed || tlsHandle.Conn == nil {
		return res.FailAt(1, shared.Errors.InvalidValue("TLS connection is closed"))
	}

	localIp, localPort, err := tlsAddrToIPPort(tlsHandle.Conn.LocalAddr())

	if err != nil {
		return res.Success(values.NewString(constants.STR_ERR))
	}

	remoteIp, remotePort, err := tlsAddrToIPPort(tlsHandle.Conn.RemoteAddr())

	if err != nil {
		return res.Success(values.NewString(constants.STR_ERR))
	}

	state := tlsHandle.Conn.ConnectionState()

	versionNum, err := tlsVersionNumber(state.Version)

	if err != nil {
		return res.Success(values.NewString(constants.STR_ERR))
	}

	cipherSuite := tls.CipherSuiteName(state.CipherSuite)

	if cipherSuite == "" {
		return res.Success(values.NewString(constants.STR_ERR))
	}

	keys := []string{
		"mode",
		"localIp",
		"localPort",
		"remoteIp",
		"remotePort",
		"serverName",
		"version",
		"cipherSuite",
		"group",
	}

	entries := map[string]values.Value{
		"mode":        values.NewString("tls-" + tlsHandle.Mode),
		"localIp":     values.NewString(localIp),
		"localPort":   values.NewNumber(localPort),
		"remoteIp":    values.NewString(remoteIp),
		"remotePort":  values.NewNumber(remotePort),
		"serverName":  values.NewString(state.ServerName),
		"version":     versionNum,
		"cipherSuite": values.NewString(cipherSuite),
		"group":       values.NewString(state.CurveID.String()),
	}

	result := values.NewMapFromEntries(keys, entries)

	return res.Success(result)
}

func tlsVersionNumber(version uint16) (values.Value, error) {
	// These range technically from VersionSSL30 to VersionTLS13, but we can
	// only reach those two
	switch version {
	case tls.VersionTLS12:
		return values.NewNumberFromFloat(1.2)
	case tls.VersionTLS13:
		return values.NewNumberFromFloat(1.3)
	default:
		return values.Value{}, fmt.Errorf("Unknown TLS version: %d", version)
	}
}

func tlsAddrToIPPort(addr net.Addr) (string, int, error) {
	if addr == nil {
		return "", 0, fmt.Errorf("TLS address is unavailable")
	}

	switch typed := addr.(type) {

	case *net.TCPAddr:
		return typed.IP.String(), typed.Port, nil

	case *net.UDPAddr:
		return typed.IP.String(), typed.Port, nil
	}

	host, portStr, err := net.SplitHostPort(addr.String())

	if err != nil {
		return "", 0, fmt.Errorf("Cannot parse TLS address: %s", addr.String())
	}

	port, err := strconv.Atoi(portStr)

	if err != nil {
		return "", 0, fmt.Errorf("Cannot parse TLS port: %s", portStr)
	}

	return host, port, nil
}
