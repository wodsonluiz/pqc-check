package main

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"io"
	"os"
	"os/signal"
	"strconv"
	"time"

	"github.com/wodsonluiz/pqc-check/internal/probe"
)

func measure(ctx context.Context, t probe.Target) probe.Report {
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt)
	defer stop()
	return probe.Check(ctx, t, nil, 8*time.Second)
}

func exitCode(r probe.Report) int {
	if !r.Default.Verified || !r.Required.Verified || r.Default.Kind == "unknown" || r.Required.Kind != "hybrid" {
		return 1
	}
	return 0
}

func jsonResult(r probe.Result) map[string]any {
	result := map[string]any{"kind": r.Kind, "tls": nil, "group": nil, "certificate": "unconfirmed"}
	if r.Version != 0 {
		result["tls"] = tls.VersionName(r.Version)
	}
	if r.Group != 0 {
		result["group"] = r.Group.String()
	}
	if r.Verified {
		result["certificate"] = "valid"
	} else if r.Failure == "certificate" {
		result["certificate"] = "invalid"
	}
	// Keep raw diagnostic strings in /details only.
	if r.Failure != "" {
		result["reason"] = map[string]string{"code": r.Failure}
	}
	if r.Kind == "unknown" {
		result["reason"] = map[string]string{"code": "unknown_group"}
	}
	return result
}

func writeReport(out io.Writer, r probe.Report) int {
	port, _ := strconv.Atoi(r.Target.Port)
	data := map[string]any{"schema_version": 1, "target": r.Target.Host, "port": port, "ip": nil,
		"scope":   "client_to_target_key_exchange_only",
		"default": jsonResult(r.Default), "required_hybrid": jsonResult(r.Required)}
	if r.IP != "" {
		data["ip"] = r.IP
	}
	if json.NewEncoder(out).Encode(data) != nil {
		return 1
	}
	return exitCode(r)
}
