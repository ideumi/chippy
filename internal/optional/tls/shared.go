/*
 *
 * Chippy - internal/optional/tls/shared.go
 *
 */

package tls

import "crypto/tls"

func applyVersionPolicy(config *tls.Config, forceTls13 bool) {
	if forceTls13 {
		config.MinVersion = tls.VersionTLS13
		config.MaxVersion = tls.VersionTLS13
	} else {
		config.MinVersion = tls.VersionTLS12
	}
}
