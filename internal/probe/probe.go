// Package probe performs only verified TLS-over-TCP handshakes.
package probe

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	_ "embed"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
	"time"
)

//go:embed probe.go
var Source string

type Target struct{ Host, Port string }

func (t Target) Address() string { return net.JoinHostPort(t.Host, t.Port) }

func Parse(input string) (Target, error) {
	s := strings.TrimSpace(input)
	if s == "" || strings.ContainsAny(s, "\r\n\t ") {
		return Target{}, fmt.Errorf("invalid target")
	}
	if !strings.Contains(s, "://") {
		s = "https://" + s
	}
	u, err := url.Parse(s)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Hostname() == "" {
		return Target{}, fmt.Errorf("use a domain, domain:port or HTTPS URL without credentials")
	}
	host := u.Hostname()
	if strings.ContainsAny(host, "%\\") {
		return Target{}, fmt.Errorf("invalid hostname")
	}
	if net.ParseIP(host) == nil {
		if len(host) > 253 {
			return Target{}, fmt.Errorf("hostname too long")
		}
		for _, label := range strings.Split(strings.TrimSuffix(host, "."), ".") {
			if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
				return Target{}, fmt.Errorf("invalid hostname")
			}
			for _, c := range label {
				if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-') {
					return Target{}, fmt.Errorf("use an ASCII hostname (punycode for international domains)")
				}
			}
		}
	}
	port := u.Port()
	if port == "" {
		if strings.HasSuffix(u.Host, ":") {
			return Target{}, fmt.Errorf("empty port")
		}
		port = "443"
	}
	n, e := strconv.Atoi(port)
	if e != nil || n < 1 || n > 65535 {
		return Target{}, fmt.Errorf("port must be 1–65535")
	}
	return Target{host, port}, nil
}

// HybridGroups contains all hybrid groups supported by the pinned Go toolchain.
var HybridGroups = []tls.CurveID{tls.X25519MLKEM768, tls.SecP256r1MLKEM768, tls.SecP384r1MLKEM1024}

type Result struct {
	Kind     string
	Version  uint16
	Group    tls.CurveID
	Verified bool
	Failure  string
	Error    string
}
type Report struct {
	Target            Target
	Default, Required Result
}

func Classify(g tls.CurveID) string {
	switch g {
	case tls.X25519MLKEM768, tls.SecP256r1MLKEM768, tls.SecP384r1MLKEM1024:
		return "hybrid"
	case tls.MLKEM1024:
		return "pq"
	case tls.X25519, tls.CurveP256, tls.CurveP384, tls.CurveP521:
		return "classical"
	default:
		return "unknown"
	}
}
func Check(ctx context.Context, t Target, roots *x509.CertPool, timeout time.Duration) Report {
	return Report{t, handshake(ctx, t, roots, timeout, false), handshake(ctx, t, roots, timeout, true)}
}
func handshake(ctx context.Context, t Target, roots *x509.CertPool, timeout time.Duration, required bool) Result {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	config := &tls.Config{ServerName: t.Host, RootCAs: roots, MinVersion: tls.VersionTLS12}
	if required {
		config.MinVersion = tls.VersionTLS13
		config.MaxVersion = tls.VersionTLS13
		config.CurvePreferences = append([]tls.CurveID(nil), HybridGroups...)
	}
	// No session cache: each probe performs a new, independent handshake.
	d := tls.Dialer{NetDialer: &net.Dialer{}, Config: config}
	c, err := d.DialContext(ctx, "tcp", t.Address())
	if err != nil {
		failure := "connection"
		var certErr *tls.CertificateVerificationError
		var netErr net.Error
		if errors.As(err, &certErr) {
			failure = "certificate"
		} else if errors.Is(err, context.Canceled) {
			failure = "canceled"
		} else if errors.Is(err, context.DeadlineExceeded) || errors.As(err, &netErr) && netErr.Timeout() {
			failure = "timeout"
		}
		return Result{Kind: "failed", Failure: failure, Error: err.Error()}
	}
	defer c.Close()
	state := c.(*tls.Conn).ConnectionState()
	return Result{Kind: Classify(state.CurveID), Version: state.Version, Group: state.CurveID, Verified: len(state.VerifiedChains) > 0}
}
