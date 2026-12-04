//go:build android

package platform

import (
	"context"
	"net"
	"time"
)

// init configures a pure-Go UDP resolver unconditionally on Android.
// We intentionally avoid os.Stat("/etc/resolv.conf") guards because PLT
// preloads inside sandboxed environments can intercept stat while pure-Go
// CGO_ENABLED=0 binaries still fail raw syscall lookups to [::1]:53.
func init() {
	net.DefaultResolver = &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			d := net.Dialer{Timeout: 4 * time.Second}
			conn, err := d.DialContext(ctx, "udp", "1.1.1.1:53")
			if err != nil {
				return d.DialContext(ctx, "udp", "8.8.8.8:53")
			}
			return conn, nil
		},
	}
}
