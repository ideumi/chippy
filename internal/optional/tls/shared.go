/*
 *
 * Chippy - internal/optional/tls/shared.go
 *
 */

package tls

import "crypto/tls"

func applyMinVersion(config *tls.Config, minVersion float64) bool {
	switch {
	case minVersion == 1.2:
		config.MinVersion = tls.VersionTLS12
	case minVersion == 1.3:
		config.MinVersion = tls.VersionTLS13
	default:
		return false
	}
	return true
}
