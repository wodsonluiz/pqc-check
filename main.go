package main

import (
	"bufio"
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/chzyer/readline"
	"github.com/wodsonluiz/pqc-check/internal/probe"
)

var version = "dev"

type app struct {
	lang string
	last *probe.Report
	out  io.Writer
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
	switch r.Kind {
	case "hybrid":
		return a.tr("YES — hybrid post-quantum key exchange", "SIM — troca de chaves pós-quântica híbrida")
	case "pq":
		return a.tr("YES — post-quantum key exchange", "SIM — troca de chaves pós-quântica")
	case "classical":
		return a.tr("NO — classical key exchange in this connection", "NÃO — troca clássica nesta conexão")
	case "failed":
		switch r.Failure {
		case "certificate":
			return a.tr("INCONCLUSIVE — certificate validation failed", "INCONCLUSIVO — falha na validação do certificado")
		case "timeout":
			return a.tr("INCONCLUSIVE — timeout", "INCONCLUSIVO — tempo esgotado")
		case "canceled":
			return a.tr("INCONCLUSIVE — canceled", "INCONCLUSIVO — cancelado")
		default:
			return a.tr("INCONCLUSIVE — TLS connection failed", "INCONCLUSIVO — falha na conexão TLS")
		}
	default:
		return a.tr("UNKNOWN — unrecognized negotiated group", "DESCONHECIDO — grupo negociado não reconhecido")
	}
}
func (a *app) show() {
	r := a.last
	fmt.Fprintln(a.out, "\n"+r.Target.Address())
	fmt.Fprintln(a.out, a.tr("Used in this connection: ", "Usado nesta conexão: ")+a.status(r.Default))
	fmt.Fprintln(a.out, a.tr("Accepted when required: ", "Aceito quando exigido: ")+a.status(r.Required))
	fmt.Fprintln(a.out, a.tr("Verified: from this computer to the supplied address. Not verified: hops behind the gateway, other clients and post-quantum signatures.", "Verificado: deste computador até o endereço informado. Não verificado: trechos atrás do gateway, outros clientes e assinaturas pós-quânticas."))
	fmt.Fprintln(a.out, a.tr("TLS 1.3 and AES alone do not prove post-quantum key exchange. Failures do not establish lack of support. /details for technical details.", "TLS 1.3 e AES, sozinhos, não comprovam troca de chaves pós-quântica. Falhas não comprovam ausência de suporte. /details para detalhes técnicos."))
}
func (a *app) details() {
	if a.last == nil {
		fmt.Fprintln(a.out, a.tr("No test yet.", "Nenhum teste ainda."))
		return
	}
	fmt.Fprintf(a.out, "%s: %s\n%s: %s\n", a.tr("Target", "Alvo"), a.last.Target.Host, a.tr("Port", "Porta"), a.last.Target.Port)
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
		testCtx, stop := signal.NotifyContext(ctx, os.Interrupt)
		defer stop()
		r := probe.Check(testCtx, t, nil, 8*time.Second)
		a.last = &r
		a.show()
	}
	return false
}
func run(ctx context.Context, args []string, in *os.File, out io.Writer) int {
	a := &app{lang: "en", out: out}
	plain := false
	var target []string
	for _, s := range args {
		if s == "--plain" {
			plain = true
		} else {
			target = append(target, s)
		}
	}
	if len(target) > 1 {
		fmt.Fprintln(out, "Usage: pqc-check [--plain] [domain[:port] | HTTPS-URL]")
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
		if a.last.Default.Kind == "failed" || a.last.Required.Kind == "failed" || a.last.Default.Kind == "unknown" || a.last.Required.Kind == "unknown" {
			return 1
		}
		return 0
	}
	terminal := readline.IsTerminal(int(in.Fd())) && readline.IsTerminal(int(os.Stdout.Fd()))
	if os.Getenv("TERM") == "dumb" {
		plain = true
	}
	banner := func() {
		fmt.Fprintln(out, "PQC Check "+version+"\n"+a.tr("Did this connection use post-quantum key exchange?\n/help for commands; /exit to quit.", "Esta conexão usou troca de chaves pós-quântica?\n/help para comandos; /exit para sair."))
	}
	clear := func() {
		if terminal && !plain {
			fmt.Fprint(out, "\033[H\033[2J")
		}
		banner()
	}
	banner()
	if !plain && terminal {
		rl, err := readline.NewEx(&readline.Config{Prompt: "> ", Stdin: in, Stdout: out, Stderr: out, HistoryLimit: -1, InterruptPrompt: "^C", EOFPrompt: "/exit"})
		if err == nil {
			defer rl.Close()
			for {
				fmt.Fprintln(out, a.tr("Which domain do you want to test?", "Qual domínio você quer testar?"))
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
