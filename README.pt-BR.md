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
Usou troca de chaves pós-quântica nesta conexão?
SIM · PÓS-QUÂNTICA ATIVA NESTA CONEXÃO
Esta conexão usou troca de chaves pós-quântica.

Aceitou quando exigida? SIM

Testado: deste computador até o endereço informado.
```

A interface interativa tem cabeçalho compacto, resposta em destaque e campo de entrada separado, inspirados em terminais de programação. `NO_COLOR=1` mantém o layout sem cores; `--plain` remove a formatação de terminal. A resposta principal sempre descreve a **conexão padrão**: **SIM**, **NÃO (TLS clássico)** ou **NÃO FOI POSSÍVEL CONFIRMAR**. A aceitação de PQ quando exigida aparece separadamente e nunca substitui essa resposta.

![Teste TLS local](docs/demo.gif)

## JSON para CI

Execute `pqc-check --json example.com`. O stdout contém um único objeto sem cores. Valem os códigos de saída acima. Exemplo real com `localhost:8443` e certificado local confiável.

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

Se nenhum TCP conectar, `ip` será nulo e os dois resultados indicarão o impedimento comum. Em falhas, use `reason.code`. Certificado `unconfirmed` significa que a validação não foi confirmada. Entrada inválida retorna apenas a versão e `reason.code=invalid_input`. Os códigos incluem `dns`, `timeout`, `refused`, `certificate`, `negotiation`, `canceled`, `unknown`, `unknown_group`.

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

Dois handshakes TLS sobre TCP novos e independentes: padrões do cliente e, depois, TLS 1.3 oferecendo somente os grupos híbridos suportados pelo Go (X25519MLKEM768, SecP256r1MLKEM768 e SecP384r1MLKEM1024). O resultado usa `crypto/tls.ConnectionState.CurveID`; o teste padrão também reconhece MLKEM1024 puro. Certificado e hostname são validados com as raízes confiáveis do sistema; SNI é preservado para nomes DNS. Sem chamadas HTTP, varredura de portas ou dados de aplicação. Cada conexão tem timeout de 8 segundos; sem retomada de sessão. Uma resolução por execução. Só tentamos outro IP antes da primeira conexão TCP bem-sucedida. Ambas usam o mesmo IP e porta (veja `/details`). Balanceadores ou anycast ainda podem encaminhá-las a máquinas diferentes. Os padrões do cliente podem ser influenciados por configurações `GODEBUG` do Go.

Verificado: **deste computador até o endereço informado**. Não verificado: trechos atrás do gateway, outros clientes, assinaturas pós-quânticas ou a segurança geral do serviço. TLS 1.3 e AES, sozinhos, não comprovam troca de chaves pós-quântica. Troca clássica, falha de validação/conexão e grupo desconhecido são resultados separados. Falha ao exigir híbrido é inconclusiva; nunca comprova ausência de suporte PQ. Os detalhes TLS ficam indisponíveis quando o handshake falha.

## Build e release (somente mantenedores)

Go **1.27.5**, Git, Bash, ZIP e `shasum` (mais Python 3 para planejar/testar releases) são ferramentas de build, dispensadas pelo usuário final. MIT; consulte [LICENSE](LICENSE) e [avisos de terceiros](THIRD_PARTY_NOTICES.md), incluídos nos pacotes.

```sh
go test -race ./...
go vet ./...
python3 -m unittest discover -s scripts -p 'test_*.py'
bash scripts/build.sh v0.1.0
# Release manual opcional, na main limpa e sincronizada com origin/main:
bash scripts/release.sh v0.1.0
```

Build valida SemVer estável, injeta a versão e cria quatro ZIPs sem CGO e `dist/SHA256SUMS`. PRs rodam testes em macOS, Windows e Linux e geram ZIPs candidatos para download em **Actions → execução → Artifacts** (os artefatos de PR exigem login no GitHub).

**Cada PR mesclado na `main` publica automaticamente a próxima versão patch**, começando em `v0.1.1` após `v0.1.0`. Após os testes passarem, o workflow cria uma tag anotada no commit do merge, compila os quatro pacotes e publica uma release com descrição breve baseada no título do PR, número do PR e link das alterações. Merges simultâneos tentam o próximo número sem substituir tags; reexecuções reutilizam a tag do merge e preservam releases existentes. A tag é a única fonte da versão publicada. Somente o job de release recebe `contents: write`; usa `GITHUB_TOKEN`, sem segredo adicional ou servidor de deploy. Pushes diretos na main rodam CI, sem release automática.

O comando opcional `scripts/release.sh vX.Y.Z` verifica main, árvore limpa, sincronização e tag inédita, roda testes e envia **somente a tag anotada**. Tags manuais continuam publicando pelo CI. Para recuperar uma tag existente ainda não publicada, use **Actions → CI and release → Run workflow**, selecionando `main` e a tag existente. Releases nunca são sobrescritas.

Servidores TLS locais cobrem híbrido, clássico, fallback TLS 1.2, certificado inválido, timeout e cancelamento. Testes da resposta cobrem os dois idiomas e resultados desconhecidos ou sem validação. Repositórios Git locais testam numeração patch, tags anotadas, concorrência e reexecução. Nenhum teste exige domínio público.
