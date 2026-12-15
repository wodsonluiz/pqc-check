# PQC Check

[English](README.md) · Português do Brasil

[![Build](https://img.shields.io/github/actions/workflow/status/wodsonluiz/pqc-check/ci.yml?branch=main&event=push&label=build)](https://github.com/wodsonluiz/pqc-check/actions/workflows/ci.yml)
[![Tests](https://img.shields.io/github/actions/workflow/status/wodsonluiz/pqc-check/ci.yml?branch=main&event=push&label=tests)](https://github.com/wodsonluiz/pqc-check/actions/workflows/ci.yml)
[![Version](https://img.shields.io/github/v/release/wodsonluiz/pqc-check?label=version)](https://github.com/wodsonluiz/pqc-check/releases/latest)

A conexão que acabei de testar usou troca de chaves pós-quântica? Um app de terminal sem conta, IA, telemetria ou instalação de runtime.

## Baixar e executar

Baixe um ZIP e `SHA256SUMS` em [Releases](https://github.com/wodsonluiz/pqc-check/releases/latest). Extraia e abra um terminal nessa pasta:

| Sistema | Sufixo do ZIP | Executar |
|---|---|---|
| macOS Apple Silicon | `darwin_arm64` | `./pqc-check` |
| macOS Intel | `darwin_amd64` | `./pqc-check` |
| Windows x64 | `windows_amd64` | `.\pqc-check.exe` |
| Windows ARM64 | `windows_arm64` | `.\pqc-check.exe` |

Os binários não são assinados nem notarizados. O sistema pode alertar ou bloquear a execução; revise o código e os checksums e siga a política de segurança da sua organização. Checksums detectam alterações no download; não são uma assinatura do publicador.

Confira o ZIP **antes de extrair**: no macOS, coloque os quatro ZIPs junto de `SHA256SUMS` e rode `shasum -a 256 -c SHA256SUMS`. Para um ZIP, rode `shasum -a 256 arquivo.zip` e compare o hash completo com a linha correspondente. No Windows, use `Get-FileHash .\arquivo.zip -Algorithm SHA256` no PowerShell e compare o hash completo (maiúsculas não fazem diferença).

Digite domínio, `domínio:porta` ou URL HTTPS. A porta padrão é 443. Caminho e query são descartados localmente; HTTP e credenciais são rejeitados. Domínios internacionais devem usar punycode. Teste outro domínio na mesma sessão; o resultado permanece visível até `/exit`, inclusive no Windows. A interface permite edição e colagem. Use `--plain` para texto simples; entrada redirecionada e `TERM=dumb` ativam esse modo automaticamente. Nenhum histórico de entrada é salvo. Ctrl+C cancela um teste; `/exit` encerra.

Teste único: `./pqc-check example.com` (Windows: `.\pqc-check.exe example.com`). Códigos de saída: 0 concluído com grupos conhecidos, 1 inconclusivo/desconhecido, 2 entrada inválida. Um resultado clássico pode retornar 1 se o teste com híbrido exigido falhar.

```text
/lang pt
example.com:443
Usado nesta conexão: SIM — troca de chaves pós-quântica híbrida
Aceito quando exigido: SIM — troca de chaves pós-quântica híbrida
```

## Comandos

| Comando | Ação |
|---|---|
| `/help` | Comandos e exemplos |
| `/code` | Código real do teste TLS, embutido do arquivo usado na compilação |
| `/details` | Último alvo, porta, versão TLS, grupo e validação do certificado |
| `/lang en` | Inglês (padrão) |
| `/lang pt` | Português do Brasil |
| `/clear` | Limpa a tela e volta à entrada (em texto simples, imprime o cabeçalho) |
| `/version` | Versão da build |
| `/exit` | Encerra |

## O que comprova

Dois handshakes TLS sobre TCP novos e independentes: padrões do cliente e, depois, TLS 1.3 oferecendo somente os grupos híbridos suportados pelo Go (X25519MLKEM768, SecP256r1MLKEM768 e SecP384r1MLKEM1024). O resultado usa `crypto/tls.ConnectionState.CurveID`; o teste padrão também reconhece MLKEM1024 puro. Certificado e hostname são validados com as raízes confiáveis do sistema; SNI é preservado para nomes DNS. Sem chamadas HTTP, varredura de portas ou dados de aplicação. Cada conexão tem timeout de 8 segundos; sem retomada de sessão. DNS e backends distintos podem gerar resultados diferentes entre testes. Os padrões do cliente podem ser influenciados por configurações `GODEBUG` do Go.

Verificado: **deste computador até o endereço informado**. Não verificado: trechos atrás do gateway, outros clientes, assinaturas pós-quânticas ou a segurança geral do serviço. TLS 1.3 e AES, sozinhos, não comprovam troca de chaves pós-quântica. Troca clássica, falha de validação/conexão e grupo desconhecido são resultados separados. Falha ao exigir híbrido é inconclusiva; nunca comprova ausência de suporte PQ. Os detalhes TLS ficam indisponíveis quando o handshake falha.

## Build e release (somente mantenedores)

Go **1.27.5**, Git, Bash, ZIP e `shasum` são ferramentas de build, dispensadas pelo usuário final. MIT; consulte [LICENSE](LICENSE) e [avisos de terceiros](THIRD_PARTY_NOTICES.md), incluídos nos pacotes.

```sh
go test -race ./...
go vet ./...
bash scripts/build.sh v0.1.0
# Na main limpa e exatamente sincronizada com origin/main:
bash scripts/release.sh v0.1.0
```

Build valida SemVer estável, injeta a versão e cria quatro ZIPs sem CGO e `dist/SHA256SUMS`. Release verifica main, árvore limpa, sincronização e tag inédita, roda testes, cria tag anotada e envia **somente essa tag**. O CI testa PRs em macOS, Windows e Linux; uma tag de versão gera e publica uma nova GitHub Release com `GITHUB_TOKEN`. Tags e releases existentes nunca são substituídas. A tag é a fonte da versão publicada; não há servidor de deploy. Servidores TLS locais cobrem híbrido, clássico, fallback TLS 1.2, certificado inválido, timeout e cancelamento; testes de entradas e comandos não dependem de domínios públicos.
