package main

import (
	"context"
	"errors"
	"net"
	"net/http"
	"os/exec"
	"strings"
	"time"
)

// newTransport returns an HTTP transport that can also reach ".local" names
// such as homeassistant.local.
//
// Why: the backend is built without C libraries (so it runs anywhere), and
// then Go's own name lookup only asks the DNS server (the router), which
// doesn't know ".local" names. Those are answered by mDNS (Avahi on the Pi),
// which the system's own lookup (`getent`) uses. So for ".local" names we
// ask `getent`; everything else, and Windows (no getent), works as before.
func newTransport() *http.Transport {
	t := http.DefaultTransport.(*http.Transport).Clone()
	dialer := &net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}
	t.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
		if host, port, err := net.SplitHostPort(addr); err == nil && strings.HasSuffix(host, ".local") {
			if ip, err := lookupWithSystem(ctx, host); err == nil {
				addr = net.JoinHostPort(ip, port)
			}
		}
		return dialer.DialContext(ctx, network, addr)
	}
	return t
}

// lookupWithSystem resolves host with the system's lookup (including mDNS).
func lookupWithSystem(ctx context.Context, host string) (string, error) {
	out, err := exec.CommandContext(ctx, "getent", "ahostsv4", host).Output()
	if err != nil {
		return "", err
	}
	return firstAddress(string(out))
}

// firstAddress picks the IP address from getent output such as
// "192.168.1.20    STREAM homeassistant.local".
func firstAddress(getentOutput string) (string, error) {
	fields := strings.Fields(getentOutput)
	if len(fields) == 0 || net.ParseIP(fields[0]) == nil {
		return "", errors.New("no address found")
	}
	return fields[0], nil
}
