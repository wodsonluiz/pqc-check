package main

import (
	"bufio"
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"os"

	"strings"

	"github.com/chzyer/readline"
	"github.com/wodsonluiz/pqc-check/internal/probe"
)

var version = "dev"

type app struct {
	lang  string
	last  *probe.Report
	out   io.Writer
	rich  bool
	color bool
}

func (a *app) tr(en, pt string) string {
	if a.lang == "pt" {
		return pt
	}
	return en
}
func (a *app) help() {
	fmt.Fprintln(a.out, a.tr(`Commands:
/help     commands and examples
/code     embedded TLS test source
/details  last test technical details
/lang en  English (default)
/lang pt  Português do Brasil
/clear    clear screen and return to input
/version  build version
/exit     exit
Examples: example.com | example.com:443 | https://example.com/path?ignored=true
--plain   plain text interface (startup flag)`, `Comandos:
/help     comandos e exemplos
/code     código-fonte embutido do teste TLS
/details  detalhes técnicos do último teste
/lang en  inglês (padrão)
/lang pt  português do Brasil
/clear    limpa a tela e volta à entrada
/version  versão da build
/exit     encerra o programa
Exemplos: example.com | example.com:443 | https://example.com/caminho?ignorado=true
--plain   interface de texto simples (opção ao iniciar)`))
}
func (a *app) status(r probe.Result) string {
	if !r.Verified && (r.Kind == "hybrid" || r.Kind == "pq" || r.Kind == "classical") {
		return a.tr("INCONCLUSIVE — certificate validation not established", "INCONCLUSIVO — validação do certificado não confirmada")
	}
	switch r.Kind {
	case "hybrid":
		return a.tr("YES — hybrid post-quantum key exchange", "SIM — troca de chaves pós-quântica híbrida")
	case "pq":
		return a.tr("YES — post-quantum key exchange", "SIM — troca de chaves pós-quântica")
	case "classical":
		return a.tr("NO — classical key exchange in this connection", "NÃO — troca clássica nesta conexão")
	case "failed":
		switch r.Failure {
		case "dns":
			return a.tr("INCONCLUSIVE — DNS lookup failed. Check the domain and DNS settings.", "INCONCLUSIVO — falha de DNS. Confira o domínio e o DNS.")
		case "refused":
			return a.tr("INCONCLUSIVE — connection refused. Check the port and service.", "INCONCLUSIVO — conexão recusada. Confira a porta e o serviço.")
		case "negotiation":
			return a.tr("INCONCLUSIVE — TLS negotiation failed. Review TLS settings in /details.", "INCONCLUSIVO — falha na negociação TLS. Veja /details e confira a configuração TLS.")
		case "certificate":
			return a.tr("INCONCLUSIVE — certificate validation failed. Check the hostname and certificate chain.", "INCONCLUSIVO — falha na validação do certificado. Confira o domínio e a cadeia do certificado.")
		case "timeout":
			return a.tr("INCONCLUSIVE — timeout. Check connectivity and retry.", "INCONCLUSIVO — tempo esgotado. Confira a rede e tente novamente.")
		case "canceled":
			return a.tr("INCONCLUSIVE — canceled. Retry the test.", "INCONCLUSIVO — cancelado. Repita o teste.")
		default:
			return a.tr("INCONCLUSIVE — cause unknown. Retry and see /details.", "INCONCLUSIVO — causa desconhecida. Repita e veja /details.")
		}
	default:
		return a.tr("UNKNOWN — unrecognized negotiated group. Check /details.", "DESCONHECIDO — grupo negociado não reconhecido. Veja /details.")
	}
}
func (a *app) details() {
	if a.last == nil {
		fmt.Fprintln(a.out, a.tr("No test yet.", "Nenhum teste ainda."))
		return
	}
	fmt.Fprintf(a.out, "%s: %s\n%s: %s\n", a.tr("Target", "Alvo"), a.last.Target.Host, a.tr("Port", "Porta"), a.last.Target.Port)
	if a.last.IP != "" {
		fmt.Fprintln(a.out, "IP:", a.last.IP)
	}
	for i, r := range []probe.Result{a.last.Default, a.last.Required} {
		label := a.tr("Default", "Padrão")
		if i == 1 {
			label = a.tr("Required hybrid", "Híbrido exigido")
		}
		tlsVersion := "—"
		if r.Version != 0 {
			tlsVersion = tls.VersionName(r.Version)
		}
		group := "—"
		if r.Group != 0 {
			group = fmt.Sprintf("%s (0x%04x)", r.Group, uint16(r.Group))
		}
		cert := a.tr("not established", "não estabelecida")
		if r.Verified {
			cert = a.tr("valid (trusted chain and hostname)", "válida (cadeia confiável e hostname)")
		}
		fmt.Fprintf(a.out, "%s: TLS=%s; %s=%s; %s=%s\n", label, tlsVersion, a.tr("group", "grupo"), group, a.tr("certificate validation", "validação do certificado"), cert)
		if r.Error != "" {
			fmt.Fprintln(a.out, a.tr("Technical error: ", "Erro técnico: ")+r.Error)
		}
	}
}
func (a *app) input(ctx context.Context, s string, clear func()) bool {
	s = strings.TrimSpace(s)
	if s == "" {
		return false
	}
	switch s {
	case "/exit":
		return true
	case "/help":
		a.help()
	case "/code":
		fmt.Fprintln(a.out, probe.Source)
	case "/details":
		a.details()
	case "/version":
		fmt.Fprintln(a.out, "PQC Check "+version)
	case "/lang en":
		a.lang = "en"
		fmt.Fprintln(a.out, "Language: English")
	case "/lang pt":
		a.lang = "pt"
		fmt.Fprintln(a.out, "Idioma: português do Brasil")
	case "/clear":
		clear()
	default:
		if strings.HasPrefix(s, "/") {
			fmt.Fprintln(a.out, a.tr("Unknown command. /help", "Comando desconhecido. /help"))
			return false
		}
		t, err := probe.Parse(s)
		if err != nil {
			fmt.Fprintln(a.out, a.tr("Invalid input. Use a domain, domain:port or HTTPS URL without credentials. ", "Entrada inválida. Use domínio, domínio:porta ou URL HTTPS sem credenciais. ")+err.Error())
			return false
		}
		fmt.Fprintln(a.out, a.tr("Testing two independent TLS connections…", "Testando duas conexões TLS independentes…"))
		r := measure(ctx, t)
		a.last = &r
		a.show()
	}
	return false
}
func run(ctx context.Context, args []string, in *os.File, out io.Writer) int {
	a := &app{lang: "en", out: out}
	plain, asJSON := false, false
	var target []string
	for _, s := range args {
		if s == "--json" {
			asJSON = true
		} else if s == "--plain" {
			plain = true
		} else {
			target = append(target, s)
		}
	}
	if asJSON {
		if len(target) == 1 {
			if t, err := probe.Parse(target[0]); err == nil {
				return writeReport(out, measure(ctx, t))
			}
		}
		fmt.Fprintln(out, `{"schema_version":1,"reason":{"code":"invalid_input"}}`)
		return 2
	}
	if len(target) > 1 {
		fmt.Fprintln(out, "Usage: pqc-check [--plain] [--json] [domain[:port] | HTTPS-URL]")
		return 2
	}
	if len(target) == 1 {
		if strings.HasPrefix(target[0], "/") {
			a.input(ctx, target[0], func() {})
			return 0
		}
		if _, err := probe.Parse(target[0]); err != nil {
			fmt.Fprintln(out, "Invalid target:", err)
			return 2
		}
		a.input(ctx, target[0], func() {})
		return exitCode(*a.last)
	}
	terminal := readline.IsTerminal(int(in.Fd())) && readline.IsTerminal(int(os.Stdout.Fd()))
	if os.Getenv("TERM") == "dumb" {
		plain = true
	}
	a.rich = terminal && !plain && readline.GetScreenWidth() >= 58
	a.color = a.rich && os.Getenv("NO_COLOR") == ""
	banner := a.banner
	clear := func() {
		if terminal && !plain {
			fmt.Fprint(out, "\033[H\033[2J")
		}
		banner()
	}
	banner()
	if !plain && terminal {
		rl, err := readline.NewEx(&readline.Config{Prompt: a.ink("  › ", "1"), Stdin: in, Stdout: out, Stderr: out, HistoryLimit: -1, InterruptPrompt: "^C", EOFPrompt: "/exit"})
		if err == nil {
			defer rl.Close()
			for {
				a.composer()
				s, e := rl.Readline()
				if e == readline.ErrInterrupt {
					continue
				}
				if e != nil {
					return 0
				}
				if a.input(ctx, s, clear) {
					return 0
				}
			}
		}
	}
	scanner := bufio.NewScanner(in)
	scanner.Buffer(make([]byte, 4096), 65536)
	for {
		fmt.Fprint(out, a.tr("Which domain do you want to test?\n> ", "Qual domínio você quer testar?\n> "))
		if !scanner.Scan() {
			break
		}
		if a.input(ctx, scanner.Text(), clear) {
			break
		}
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintln(out, err)
		return 1
	}
	return 0
}
func main() { os.Exit(run(context.Background(), os.Args[1:], os.Stdin, os.Stdout)) }
