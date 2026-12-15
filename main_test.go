package main

import (
	"bytes"
	"context"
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
