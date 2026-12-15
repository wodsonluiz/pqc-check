package main

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"github.com/wodsonluiz/pqc-check/internal/probe"
	"strings"
	"testing"
)

func TestCommands(t *testing.T) {
	var b bytes.Buffer
	a := &app{lang: "en", out: &b}
	cleared := false
	for _, s := range []string{"/help", "/code", "/details", "/lang pt", "/details", "/help", "/lang en", "/clear", "/version", "/unknown", "http://example.com"} {
		if a.input(context.Background(), s, func() { cleared = true }) {
			t.Fatal(s)
		}
	}
	if !cleared || !a.input(context.Background(), "/exit", func() {}) {
		t.Fatal("command failed")
	}
	for _, s := range []string{"/exit", "/details", "/code", "state.CurveID", "Nenhum", "Unknown command", "Invalid input", "PQC Check"} {
		if !strings.Contains(b.String(), s) {
			t.Errorf("missing %s", s)
		}
	}
	a.last = &probe.Report{Target: probe.Target{Host: "localhost", Port: "443"}, Default: probe.Result{Kind: "classical"}, Required: probe.Result{Kind: "failed", Failure: "certificate", Error: "bad cert"}}
	a.show()
	a.details()
	if !strings.Contains(b.String(), "INCONCLUSIVE") || !strings.Contains(b.String(), "bad cert") {
		t.Fatal(b.String())
	}
	a.lang = "pt"
	a.show()
	a.details()
	if !strings.Contains(b.String(), "Não verificado") {
		t.Fatal(b.String())
	}
}
func TestStatus(t *testing.T) {
	a := &app{lang: "en"}
	for _, r := range []probe.Result{{Kind: "failed", Failure: "timeout"}, {Kind: "failed", Failure: "certificate"}, {Kind: "failed", Failure: "connection"}, {Kind: "failed", Failure: "canceled"}} {
		if !strings.Contains(a.status(r), "INCONCLUSIVE") {
			t.Fatal(r)
		}
	}
	if !strings.Contains(a.status(probe.Result{Kind: "unknown"}), "UNKNOWN") {
		t.Fatal("unknown")
	}
}

// A prominent verdict must describe the default connection, never the forced
// probe or a successful key exchange without certificate verification.
func TestConnectionVerdicts(t *testing.T) {
	for _, lang := range []string{"en", "pt"} {
		for _, tc := range []struct {
			name, kind string
			verified   bool
			required   string
			want       string
		}{
			{"hybrid", "hybrid", true, "hybrid", "YES · POST-QUANTUM ACTIVE"},
			{"pure PQ", "pq", true, "hybrid", "YES · POST-QUANTUM ACTIVE"},
			{"classical with support", "classical", true, "hybrid", "NO · POST-QUANTUM NOT USED"},
			{"classical forced fails", "classical", true, "failed", "NO · POST-QUANTUM NOT USED"},
			{"timeout but forced succeeds", "failed", false, "hybrid", "? COULD NOT CONFIRM"},
			{"unknown", "unknown", true, "hybrid", "? COULD NOT CONFIRM"},
			{"unverified", "hybrid", false, "hybrid", "? COULD NOT CONFIRM"},
		} {
			t.Run(lang+"/"+tc.name, func(t *testing.T) {
				var b bytes.Buffer
				a := &app{lang: lang, out: &b, last: &probe.Report{Target: probe.Target{Host: "example.test", Port: "443"}, Default: probe.Result{Kind: tc.kind, Verified: tc.verified}, Required: probe.Result{Kind: tc.required, Verified: tc.required == "hybrid"}}}
				title, _, _ := a.verdict(a.last.Default)
				want := tc.want
				if lang == "pt" {
					want = strings.NewReplacer("YES · POST-QUANTUM ACTIVE", "SIM · PÓS-QUÂNTICA ATIVA", "NO · POST-QUANTUM NOT USED", "NÃO · PÓS-QUÂNTICA NÃO USADA", "? COULD NOT CONFIRM", "? NÃO FOI POSSÍVEL CONFIRMAR").Replace(want)
				}
				if !strings.HasPrefix(title, want) {
					t.Fatalf("got %q, want %q", title, want)
				}
				a.show()
				if strings.Contains(b.String(), "\033") {
					t.Fatal("plain output contains escape codes")
				}
				if tc.kind == "classical" && tc.required == "hybrid" && !strings.Contains(b.String(), a.tr("default connection did not use it", "conexão padrão não a usou")) {
					t.Fatal(b.String())
				}
			})
		}
	}
}
func TestTerminalPresentation(t *testing.T) {
	var b bytes.Buffer
	a := &app{lang: "pt", out: &b, rich: true, color: true}
	a.banner()
	a.composer()
	for _, s := range []string{"╭", "PQC Check", "Sua conexão", "Qual domínio", "/help", "/exit"} {
		if !strings.Contains(b.String(), s) {
			t.Fatal(s)
		}
	}
	if visibleWidth(a.ink("PQC Check", "1")) != 9 {
		t.Fatal("ANSI width")
	}
}

func TestJSON(t *testing.T) {
	var b bytes.Buffer
	for _, input := range []string{"https://secret:pass@example.test", "/help"} {
		b.Reset()
		if run(context.Background(), []string{"--json", input}, nil, &b) != 2 || !json.Valid(b.Bytes()) || strings.Contains(b.String(), "secret") {
			t.Fatal(b.String())
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	b.Reset()
	if run(ctx, []string{"--json", "https://127.0.0.1:443/secret?q=secret"}, nil, &b) != 1 || !json.Valid(b.Bytes()) || strings.Contains(b.String(), "secret") || !strings.Contains(b.String(), `"code":"canceled"`) {
		t.Fatal(b.String())
	}
	b.Reset()
	r := probe.Report{Target: probe.Target{Host: "localhost", Port: "443"}, IP: "127.0.0.1", Default: probe.Result{Verified: true, Kind: "classical", Version: tls.VersionTLS13, Group: tls.X25519}, Required: probe.Result{Kind: "failed", Failure: "timeout", Error: "secret"}}
	if writeReport(&b, r) != 1 || !json.Valid(b.Bytes()) || strings.Contains(b.String(), "secret") {
		t.Fatal(b.String())
	}
	for _, want := range []string{`"schema_version":1`, `"ip":"127.0.0.1"`, `"group":"X25519"`, `"certificate":"valid"`, `"code":"timeout"`, `"required_hybrid"`} {
		if !strings.Contains(b.String(), want) {
			t.Fatal(b.String())
		}
	}
}

func TestMessages(t *testing.T) {
	for _, lang := range []string{"pt", "en"} {
		var b bytes.Buffer
		a := app{lang: lang, out: &b, last: &probe.Report{IP: "::1"}}
		for code, want := range map[string]string{"dns": "DNS", "timeout": a.tr("timeout", "tempo esgotado"), "refused": a.tr("refused", "recusada"), "certificate": a.tr("certificate", "certificado"), "negotiation": a.tr("negotiation", "negociação"), "unknown": a.tr("cause unknown", "causa desconhecida")} {
			b.Reset()
			a.last.Required = probe.Result{Kind: "failed", Failure: code}
			a.show()
			a.details()
			for _, part := range []string{want, "IP: ::1", a.tr("Accepted when required?", "Aceitou quando exigida?"), a.tr("Tested: from", "Testado: deste")} {
				if !strings.Contains(b.String(), part) {
					t.Fatal(b.String())
				}
			}
		}
	}
}
