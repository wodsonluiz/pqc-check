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
Used in this connection: YES — hybrid post-quantum key exchange
Accepted when required: YES — hybrid post-quantum key exchange
```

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

Two independent, fresh TLS-over-TCP handshakes: client defaults, then TLS 1.3 offering only Go's supported hybrid groups (X25519MLKEM768, SecP256r1MLKEM768, SecP384r1MLKEM1024). Results use `crypto/tls.ConnectionState.CurveID`; the default probe also recognizes pure MLKEM1024. Certificates and hostname are validated against system trust roots; SNI is preserved for DNS names. No HTTP requests, port scans or application data. Each probe has an 8-second timeout; no session resumption. Different DNS/backend choices can produce different results between probes. Client defaults can be influenced by Go's `GODEBUG` settings.

Verified: **from this computer to the supplied address**. Not verified: hops behind the gateway, other clients, post-quantum signatures, or the overall security of the service. TLS 1.3 and AES alone do not prove post-quantum key exchange. Classical, failed validation/connection, and unknown groups are separate outcomes. A failed required-hybrid handshake is inconclusive; it never proves the server lacks PQ support. TLS details are unavailable when a handshake fails.

## Build and release (maintainers only)

Go **1.27.5**, Git, Bash, ZIP and `shasum` are build tools, not end-user requirements. MIT; see [LICENSE](LICENSE) and bundled [third-party notices](THIRD_PARTY_NOTICES.md).

```sh
go test -race ./...
go vet ./...
bash scripts/build.sh v0.1.0
# On clean main, exactly synchronized with origin/main:
bash scripts/release.sh v0.1.0
```

Build validates stable SemVer, embeds the version, and creates four CGO-free ZIPs plus `dist/SHA256SUMS`. Release checks main, clean tree, remote sync and unused tag, runs tests, creates an annotated tag and pushes **only that tag**. CI tests PRs on macOS, Windows and Linux; a version tag builds and creates a new GitHub Release via `GITHUB_TOKEN`. Existing tags/releases are never replaced. The tag is the published version source; no deployment server. Offline local TLS fixtures cover hybrid, classical, TLS 1.2 fallback, invalid certificate, timeout and cancellation; input and command tests require no public domain.
