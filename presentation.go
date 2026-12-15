package main

import (
	"fmt"
	"strings"

	"github.com/chzyer/readline"
	"github.com/wodsonluiz/pqc-check/internal/probe"
)

func (a *app) ink(text, code string) string {
	if !a.color {
		return text
	}
	return "\033[" + code + "m" + text + "\033[0m"
}
func (a *app) width() int {
	w := readline.GetScreenWidth() - 2
	if w > 76 {
		w = 76
	}
	if w < 20 {
		w = 20
	}
	return w
}
func (a *app) rule() {
	if a.rich {
		fmt.Fprintln(a.out, a.ink("  "+strings.Repeat("─", a.width()-2), "90"))
	}
}
func (a *app) banner() {
	if !a.rich {
		fmt.Fprintln(a.out, "PQC Check "+version+"\n"+a.tr("Post-quantum protection for the connection you test.", "Proteção pós-quântica na conexão que você testar."))
		return
	}
	width := a.width() - 4
	line := func(s string) {
		fmt.Fprintln(a.out, a.ink("  │ ", "90")+s+strings.Repeat(" ", max(0, width-visibleWidth(s)))+a.ink(" │", "90"))
	}
	fmt.Fprintln(a.out, "\n"+a.ink("  ╭"+strings.Repeat("─", width+2)+"╮", "90"))
	line(a.ink("PQC Check", "1") + a.ink("  "+version, "90"))
	line("")
	line(a.tr("Your connection. A clear answer.", "Sua conexão. Uma resposta clara."))
	line(a.ink(a.tr("TLS only · No account · No telemetry", "Somente TLS · Sem conta · Sem telemetria"), "90"))
	fmt.Fprintln(a.out, a.ink("  ╰"+strings.Repeat("─", width+2)+"╯", "90"))
	fmt.Fprintln(a.out, a.ink(a.tr("  Type a domain to begin, or /help for commands.", "  Digite um domínio para começar, ou /help para comandos."), "90"))
}

// All colored strings here use simple SGR sequences; terminal width ignores them.
func visibleWidth(s string) int {
	n := 0
	escape := false
	for _, r := range s {
		if r == '\033' {
			escape = true
			continue
		}
		if escape {
			if r == 'm' {
				escape = false
			}
			continue
		}
		n++
	}
	return n
}
func (a *app) composer() {
	fmt.Fprintln(a.out)
	a.rule()
	fmt.Fprintln(a.out, "  "+a.tr("Which domain do you want to test?", "Qual domínio você quer testar?"))
	fmt.Fprintln(a.out, a.ink(a.tr("  Enter to test  ·  /help commands  ·  /exit quit", "  Enter para testar  ·  /help comandos  ·  /exit sair"), "90"))
}
func (a *app) verdict(r probe.Result) (string, string, string) {
	if !r.Verified && (r.Kind == "hybrid" || r.Kind == "pq" || r.Kind == "classical") {
		return a.tr("? COULD NOT CONFIRM", "? NÃO FOI POSSÍVEL CONFIRMAR"), a.tr("Certificate validation was not established. Try again or open /details.", "A validação do certificado não foi confirmada. Tente novamente ou abra /details."), "33"
	}
	switch r.Kind {
	case "hybrid", "pq":
		return a.tr("YES · POST-QUANTUM ACTIVE IN THIS CONNECTION", "SIM · PÓS-QUÂNTICA ATIVA NESTA CONEXÃO"), a.tr("This connection used post-quantum key exchange.", "Esta conexão usou troca de chaves pós-quântica."), "32"
	case "classical":
		return a.tr("NO · POST-QUANTUM NOT USED IN THIS CONNECTION", "NÃO · PÓS-QUÂNTICA NÃO USADA NESTA CONEXÃO"), a.tr("This connection used classical key exchange. It still uses TLS encryption.", "Esta conexão usou troca de chaves clássica. Ela continua usando criptografia TLS."), "33"
	default:
		return a.tr("? COULD NOT CONFIRM", "? NÃO FOI POSSÍVEL CONFIRMAR"), a.status(r), "33"
	}
}
func (a *app) show() {
	r := a.last
	title, explanation, color := a.verdict(r.Default)
	fmt.Fprintln(a.out)
	a.rule()
	fmt.Fprintln(a.out, "  "+a.ink(r.Target.Address(), "1"))
	fmt.Fprintln(a.out, "\n  "+a.ink(title, "1;"+color))
	fmt.Fprintln(a.out, "  "+explanation)
	fmt.Fprintln(a.out)
	fmt.Fprintln(a.out, "  "+a.tr("Used in this connection: ", "Usado nesta conexão: ")+a.status(r.Default))
	accepted := a.tr("COULD NOT CONFIRM", "NÃO FOI POSSÍVEL CONFIRMAR")
	if (r.Required.Kind == "hybrid" || r.Required.Kind == "pq") && r.Required.Verified {
		accepted = a.tr("YES", "SIM")
	}
	fmt.Fprintln(a.out, "  "+a.tr("Accepted when required: ", "Aceito quando exigido: ")+accepted)
	if r.Default.Kind == "classical" && (r.Required.Kind == "hybrid" || r.Required.Kind == "pq") && r.Required.Verified {
		fmt.Fprintln(a.out, "  "+a.tr("The server accepted PQ when required, but the default connection did not use it.", "O servidor aceitou PQ quando exigida, mas a conexão padrão não a usou."))
	}
	if accepted == a.tr("COULD NOT CONFIRM", "NÃO FOI POSSÍVEL CONFIRMAR") {
		fmt.Fprintln(a.out, "  "+a.status(r.Required))
	}
	fmt.Fprintln(a.out)
	fmt.Fprintln(a.out, a.ink("  "+a.tr("Verified: from this computer to the supplied address.", "Verificado: deste computador até o endereço informado."), "90"))
	fmt.Fprintln(a.out, a.ink("  "+a.tr("Not verified: hops behind the gateway, other clients and post-quantum signatures.", "Não verificado: trechos atrás do gateway, outros clientes e assinaturas pós-quânticas."), "90"))
	fmt.Fprintln(a.out, a.ink("  "+a.tr("TLS 1.3 and AES alone do not prove PQ. Failures do not prove lack of support.", "TLS 1.3 e AES, sozinhos, não comprovam PQ. Falhas não comprovam ausência de suporte."), "90"))
	fmt.Fprintln(a.out, "\n  "+a.tr("/details technical details  ·  Enter another domain to test again.", "/details detalhes técnicos  ·  Digite outro domínio para testar novamente."))
}
