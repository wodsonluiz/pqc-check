package probe

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"math/big"
	"net"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

func TestParse(t *testing.T) {
	for _, s := range []string{"example.com", "example.com:8443", "https://example.com/path?secret=abc#fragment", "https://[::1]:443/"} {
		got, e := Parse(s)
		if e != nil {
			t.Fatal(s, e)
		}
		if strings.Contains(got.Address(), "secret") {
			t.Fatal("path leaked")
		}
	}
	for _, s := range []string{"", "http://example.com", "https://u:p@example.com", "example.com:0", "example.com:65536", "https://example.com:", "bad host", "https://", "https://example.com:abc", "-bad.com", "a..b", "ftp://example.com", "https://a%0a.com", "https://example.com\\evil"} {
		if _, e := Parse(s); e == nil {
			t.Errorf("accepted %q", s)
		}
	}
	got, _ := Parse("https://example.com:8443/secret?token=a")
	if got != (Target{"example.com", "8443"}) {
		t.Fatal(got)
	}
}
func certificate(t *testing.T) (tls.Certificate, *x509.CertPool) {
	t.Helper()
	key, e := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	template := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "localhost"}, DNSNames: []string{"localhost"}, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour), KeyUsage: x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}, IsCA: true, BasicConstraintsValid: true}
	der, e := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if e != nil {
		t.Fatal(e)
	}
	cert, e := x509.ParseCertificate(der)
	if e != nil {
		t.Fatal(e)
	}
	roots := x509.NewCertPool()
	roots.AddCert(cert)
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}, roots
}
func server(t *testing.T, groups []tls.CurveID, max uint16, expected ...string) (Target, *x509.CertPool, *int, *int, *sync.Mutex) {
	t.Helper()
	cert, roots := certificate(t)
	ln, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	name := "localhost"
	if len(expected) > 0 {
		name = expected[0]
	}
	count, bytes := 0, 0
	mu := &sync.Mutex{}
	var wg sync.WaitGroup
	go func() {
		for {
			c, e := ln.Accept()
			if e != nil {
				return
			}
			wg.Add(1)
			go func() {
				defer wg.Done()
				defer c.Close()
				_ = c.SetDeadline(time.Now().Add(time.Second))
				conn := tls.Server(c, &tls.Config{Certificates: []tls.Certificate{cert}, CurvePreferences: groups, MinVersion: tls.VersionTLS12, MaxVersion: max, GetConfigForClient: func(hello *tls.ClientHelloInfo) (*tls.Config, error) {
					mu.Lock()
					defer mu.Unlock()
					count++
					if hello.ServerName != name {
						t.Error("SNI not preserved")
					}
					return nil, nil
				}})
				if conn.Handshake() == nil {
					b := make([]byte, 32)
					n, _ := conn.Read(b)
					mu.Lock()
					bytes += n
					mu.Unlock()
				}
			}()
		}
	}()
	t.Cleanup(func() { ln.Close(); wg.Wait() })
	_, port, _ := net.SplitHostPort(ln.Addr().String())
	return Target{"localhost", port}, roots, &count, &bytes, mu
}
func TestLocalHandshakes(t *testing.T) {
	for _, tc := range []struct {
		name     string
		groups   []tls.CurveID
		max      uint16
		want     string
		required string
	}{
		{"hybrid", HybridGroups, tls.VersionTLS13, "hybrid", "hybrid"},
		{"classical", []tls.CurveID{tls.X25519}, tls.VersionTLS13, "classical", "failed"},
		{"fallback TLS12", []tls.CurveID{tls.CurveP256}, tls.VersionTLS12, "classical", "failed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			target, roots, count, bytes, mu := server(t, tc.groups, tc.max)
			r := Check(context.Background(), target, roots, time.Second)
			if r.Default.Kind != tc.want || r.Required.Kind != tc.required {
				t.Fatalf("%+v", r)
			}
			if !r.Default.Verified {
				t.Fatal("not verified")
			}
			if r.Default.Kind == "hybrid" && !r.Required.Verified {
				t.Fatal("required not verified")
			}
			mu.Lock()
			defer mu.Unlock()
			if *count != 2 {
				t.Fatalf("handshakes=%d", *count)
			}
			if *bytes != 0 {
				t.Fatal("sent application bytes")
			}
		})
	}
}
func TestInvalidCertificate(t *testing.T) {
	target, _, _, _, _ := server(t, HybridGroups, tls.VersionTLS13)
	r := Check(context.Background(), target, x509.NewCertPool(), time.Second)
	for _, v := range []Result{r.Default, r.Required} {
		if v.Kind != "failed" || v.Failure != "certificate" || v.Verified {
			t.Fatalf("%+v", v)
		}
	}
}
func TestTimeoutAndCancellation(t *testing.T) {
	ln, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	defer ln.Close()
	done := make(chan struct{})
	defer close(done)
	go func() {
		for {
			c, e := ln.Accept()
			if e != nil {
				return
			}
			go func() { defer c.Close(); <-done }()
		}
	}()
	_, port, _ := net.SplitHostPort(ln.Addr().String())
	target := Target{"localhost", port}
	r := Check(context.Background(), target, nil, 30*time.Millisecond)
	for _, v := range []Result{r.Default, r.Required} {
		if v.Failure != "timeout" {
			t.Fatalf("%+v", v)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	r = Check(ctx, target, nil, time.Second)
	if r.Default.Failure != "canceled" || r.Required.Failure != "canceled" {
		t.Fatal(r)
	}
}
func TestClassification(t *testing.T) {
	for g, want := range map[tls.CurveID]string{tls.X25519: "classical", tls.CurveP384: "classical", tls.X25519MLKEM768: "hybrid", tls.SecP256r1MLKEM768: "hybrid", tls.SecP384r1MLKEM1024: "hybrid", tls.MLKEM1024: "pq", 0: "unknown", 999: "unknown"} {
		if got := Classify(g); got != want {
			t.Fatal(g, got)
		}
	}
	if !strings.Contains(Source, "state.CurveID") {
		t.Fatal("source not embedded")
	}
}

func TestPinnedAddress(t *testing.T) {
	for _, tc := range []struct{ name, host, first, second string }{
		{"success", "localhost", "", ""},
		{"second refused", "localhost", "", "refused"},
		{"wrong hostname", "wrong.test", "certificate", "certificate"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			target, roots, _, _, _ := server(t, HybridGroups, tls.VersionTLS13, tc.host)
			target.Host = tc.host
			calls, attempts := 0, 0
			lookup := func(_ context.Context, host string) ([]net.IPAddr, error) {
				calls++
				if host != tc.host {
					t.Fatal(host)
				}
				return []net.IPAddr{{IP: net.ParseIP("127.0.0.2")}, {IP: net.ParseIP("127.0.0.1")}, {IP: net.ParseIP("127.0.0.3")}}, nil
			}
			dial := func(ctx context.Context, network, addr string) (net.Conn, error) {
				attempts++
				if attempts == 1 {
					return nil, syscall.ECONNREFUSED
				}
				if addr != "127.0.0.1:"+target.Port || attempts > 3 {
					t.Fatal(addr)
				}
				if attempts == 3 && tc.second == "refused" {
					return nil, syscall.ECONNREFUSED
				}
				return (&net.Dialer{}).DialContext(ctx, network, addr)
			}
			r := check(context.Background(), target, roots, time.Second, lookup, dial)
			if calls != 1 || attempts != 3 || r.IP != "127.0.0.1" || r.Default.Failure != tc.first || r.Required.Failure != tc.second {
				t.Fatalf("%+v calls=%d attempts=%d", r, calls, attempts)
			}
		})
	}
}

func TestDNSFailure(t *testing.T) {
	r := check(context.Background(), Target{"bad.test", "443"}, nil, time.Second, func(context.Context, string) ([]net.IPAddr, error) { return nil, &net.DNSError{IsNotFound: true} }, nil)
	if r.IP != "" || r.Default.Failure != "dns" || r.Required.Failure != "dns" {
		t.Fatal(r)
	}
}
