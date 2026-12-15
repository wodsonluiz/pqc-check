# PQC Check

English · [Português do Brasil](README.pt-BR.md)

[![Build](https://img.shields.io/github/actions/workflow/status/wodsonluiz/pqc-check/ci.yml?branch=main&event=push&label=build)](https://github.com/wodsonluiz/pqc-check/actions/workflows/ci.yml)
[![Tests](https://img.shields.io/github/actions/workflow/status/wodsonluiz/pqc-check/ci.yml?branch=main&event=push&label=tests)](https://github.com/wodsonluiz/pqc-check/actions/workflows/ci.yml)
[![Version](https://img.shields.io/github/v/release/wodsonluiz/pqc-check?label=version)](https://github.com/wodsonluiz/pqc-check/releases/latest)

Did the connection I just tested use post-quantum key exchange? A small terminal app, with no account, AI, telemetry or runtime installation.

## Download and run

Download a ZIP and `SHA256SUMS` from [Releases](https://github.com/wodsonluiz/pqc-check/releases/latest). Extract it, then open a terminal in that folder:

| System | ZIP suffix | Run |
|---|---|---|
| macOS Apple Silicon | `darwin_arm64` | `./pqc-check` |
| macOS Intel | `darwin_amd64` | `./pqc-check` |
| Windows x64 | `windows_amd64` | `.\pqc-check.exe` |
| Windows ARM64 | `windows_arm64` | `.\pqc-check.exe` |

The binaries are unsigned and not notarized. Your OS may warn or block execution; review the source and checksums and follow your organization's security policy. Checksums detect download changes; they are not a publisher signature.

Verify the ZIP **before extraction**: on macOS, put all four ZIPs beside `SHA256SUMS` and run `shasum -a 256 -c SHA256SUMS`. For one ZIP, run `shasum -a 256 filename.zip` and compare its complete hash with the matching line. On Windows, use `Get-FileHash .\filename.zip -Algorithm SHA256` in PowerShell and compare the complete hash (case does not matter).

Enter a domain, `domain:port`, or HTTPS URL. Port defaults to 443. Paths and queries are discarded locally; HTTP URLs and credentials are rejected. International domains must use punycode. Test again in the same session; results stay visible until `/exit`, including on Windows. Normal editing and paste work in the terminal interface. Use `--plain` for simple text; redirected input and `TERM=dumb` select it automatically. No input history is saved. Ctrl+C cancels a test; `/exit` quits.

One-shot: `./pqc-check example.com` (Windows: `.\pqc-check.exe example.com`). Exit codes: 0 completed with known groups, 1 inconclusive/unknown, 2 invalid input. A classical result can return 1 if the required-hybrid probe fails.

```text
example.com:443

Did this connection use post-quantum key exchange?
YES · POST-QUANTUM ACTIVE IN THIS CONNECTION
This connection used post-quantum key exchange.

Accepted when required? YES

Tested: from this computer to the supplied address.
```

The interactive view uses a compact header, a prominent verdict and a separated input area inspired by coding terminals. `NO_COLOR=1` keeps the layout without colors; `--plain` removes terminal styling. The headline always describes the **default connection**: **YES**, **NO (classical TLS)**, or **COULD NOT CONFIRM**. Acceptance when PQ is required is a separate result; it never overrides that headline.

![Local TLS test](docs/demo.gif)

## JSON for CI

Run `pqc-check --json example.com`. Standard output contains one uncolored object. The exit codes above apply. Actual output for `localhost:8443` with a trusted local certificate follows.

```json
{
  "default": {
    "certificate": "valid",
    "group": "X25519MLKEM768",
    "kind": "hybrid",
    "tls": "TLS 1.3"
  },
  "ip": "127.0.0.1",
  "port": 8443,
  "required_hybrid": {
    "certificate": "valid",
    "group": "X25519MLKEM768",
    "kind": "hybrid",
    "tls": "TLS 1.3"
  },
  "schema_version": 1,
  "scope": "client_to_target_key_exchange_only",
  "target": "localhost"
}
```

If TCP never connects, `ip` is null and both results show the shared blocker. On failure inspect `reason.code`. An `unconfirmed` certificate means verification was not established. Invalid input returns only the schema version and `reason.code=invalid_input`. Codes include `dns`, `timeout`, `refused`, `certificate`, `negotiation`, `canceled`, `unknown`, `unknown_group`.

## Commands

| Command | Action |
|---|---|
| `/help` | Commands and examples |
| `/code` | Actual TLS test source, embedded from the compiled source file |
| `/details` | Last target, port, TLS version, group and certificate validation |
| `/lang en` | English (default) |
| `/lang pt` | Brazilian Portuguese |
| `/clear` | Clear screen and return to input (plain mode prints the header) |
| `/version` | Build version |
| `/exit` | Exit |

## What it proves

Two independent, fresh TLS-over-TCP handshakes: client defaults, then TLS 1.3 offering only Go's supported hybrid groups (X25519MLKEM768, SecP256r1MLKEM768, SecP384r1MLKEM1024). Results use `crypto/tls.ConnectionState.CurveID`; the default probe also recognizes pure MLKEM1024. Certificates and hostname are validated against system trust roots; SNI is preserved for DNS names. No HTTP requests, port scans or application data. Each probe has an 8-second timeout; no session resumption. One lookup per run. Only before TCP succeeds can another address be tried. Both connections use the same IP and port (see `/details`). Load balancing or anycast can still route them to different machines. Client defaults can be influenced by Go's `GODEBUG` settings.

Verified: **from this computer to the supplied address**. Not verified: hops behind the gateway, other clients, post-quantum signatures, or the overall security of the service. TLS 1.3 and AES alone do not prove post-quantum key exchange. Classical, failed validation/connection, and unknown groups are separate outcomes. A failed required-hybrid handshake is inconclusive; it never proves the server lacks PQ support. TLS details are unavailable when a handshake fails.

## Build and release (maintainers only)

Go **1.27.5**, Git, Bash, ZIP and `shasum` (plus Python 3 for release planning/tests) are build tools, not end-user requirements. MIT; see [LICENSE](LICENSE) and bundled [third-party notices](THIRD_PARTY_NOTICES.md).

```sh
go test -race ./...
go vet ./...
python3 -m unittest discover -s scripts -p 'test_*.py'
bash scripts/build.sh v0.1.0
# Optional manual release on clean main matching origin/main:
bash scripts/release.sh v0.1.0
```

Build validates stable SemVer, embeds the version, and creates four CGO-free ZIPs plus `dist/SHA256SUMS`. PRs run tests on macOS, Windows and Linux and build downloadable candidate ZIPs under **Actions → run → Artifacts** (GitHub sign-in required for PR artifacts).

**Every PR merged into `main` automatically publishes the next patch version**, starting with `v0.1.1` after `v0.1.0`. After tests pass, the workflow creates an annotated tag on the merge commit, builds all four packages, and publishes a release with a brief PR-title description, PR number and comparison link. Concurrent merges retry version allocation without replacing tags; reruns reuse the merge's tag and leave existing releases unchanged. The tag is the sole published version source. Only the release job receives `contents: write`; it uses `GITHUB_TOKEN` and needs no extra secret or deployment server. Direct pushes to main run CI but do not auto-release.

The optional `scripts/release.sh vX.Y.Z` checks main, clean tree, remote sync and an unused tag, runs tests, then pushes **only the annotated tag**. Manual tags still publish through CI. To recover an unpublished existing tag, run **Actions → CI and release → Run workflow**, using `main` and the existing tag. Existing releases are never overwritten.

Offline local TLS fixtures cover hybrid, classical, TLS 1.2 fallback, invalid certificate, timeout and cancellation. Verdict tests cover both languages and unverified/unknown results. Local bare-Git fixtures test patch numbering, annotated tags, concurrent releases and idempotent retries. No test requires a public domain.
