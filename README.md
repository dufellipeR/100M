# 21M

Desktop app (Linux e Windows) para acompanhar sua jornada **rumo a 1 bitcoin**, ou à meta que você escolher.

- Progresso em uma moeda que enche como líquido (ou um mosaico de 10.000 células que "cunha" o ₿), com marcos de 1 %, 10 %, 25 %, 50 %, 75 % e 100 % e uma comemoração quando cada um é atingido.
- Aportes e **vendas** com data, quantidade (BTC ou sats), preço do BTC em R$ e nota. A cotação USD/BRL do dia é buscada automaticamente ou informada à mão.
- Vendas pelo **custo médio** (método da Receita Federal): lucro realizado separado do ganho não realizado. O saldo nunca fica negativo.
- Painel: acumulado, valor atual (R$ e US$), ganho/perda, preço médio, total investido e quanto falta.
- Gráfico da evolução do acumulado.
- Cotação da CoinGecko por botão **Atualizar** (sem atualização ao vivo). A saúde da fonte fica sempre visível (🟢 ok · 🟡 desatualizado · 🔴 indisponível).
- **Tudo criptografado em repouso** (Argon2id + XChaCha20-Poly1305). Sem a senha, nada abre.
- **Integração com o Claude Code (MCP, opcional):** o Claude consulta a carteira e registra aportes novos.

> ⚠️ **Não existe recuperação de senha.** Se esquecer a senha, os dados não podem ser recuperados. Faça backups em *Configurações → Exportar*: o backup continua criptografado.

## Onde ficam os dados

| Sistema | Arquivo |
|---|---|
| Linux | `~/.config/21M/vault.21m` (+ `vault.21m.bak`, a versão anterior) |
| Windows | `%AppData%\21M\vault.21m` |

Para testar sem tocar no cofre real: `TWENTYONEM_VAULT=/tmp/teste.21m ./bin/twentyonem`.

## Integração com o Claude Code (MCP)

Com o 21M **aberto e desbloqueado**, o Claude Code pode consultar o progresso e as transações, registrar compras e vendas e importar uma planilha ou extrato inteiro. Editar e excluir continuam só no app.

1. Ative em *Configurações → Integração com o Claude*.
2. Copie o comando exibido e rode uma vez no terminal. Ele tem este formato:
   ```bash
   claude mcp add --transport http --scope user 21m http://127.0.0.1:21210/mcp \
     --header "Authorization: Bearer <token>"
   ```
3. No Claude Code, peça por exemplo: *"registra um aporte de 50.000 sats hoje, a R$ 600.000 o BTC"*, *"vendi 0,01 BTC ontem por R$ 6.500"* ou *"importa as movimentações de ~/Downloads/extrato.xlsx"*.

| Ferramenta | O que faz |
|---|---|
| `get_summary` | Progresso, total, custo, preço médio, valor atual, P&L e status do preço |
| `list_contributions` | Compras e vendas, com filtro `kind`, `from`/`to` (YYYY-MM-DD) e `limit` |
| `add_transaction` | Registra uma compra ou venda (`kind`, `date`, `amount`, `unit`, `price_brl` obrigatório, `usd_brl_rate` e `note` opcionais) |
| `import_transactions` | Importa até 2.000 linhas de uma vez, tudo ou nada. Aceita `price_brl` ou `total_brl` e tem `dry_run` para pré-visualizar. Linhas com um `ref` já importado são puladas, então reimportar a mesma planilha não duplica nada |

Segurança: o servidor escuta só em `127.0.0.1:21210`, exige o token e recusa requisições de navegador (header `Origin`) ou com `Host` diferente. *Gerar novo token* invalida o anterior; depois disso, rode o comando de novo (`claude mcp remove 21m` antes). Ao ativar, os dados da carteira vão para o contexto do Claude quando ele usa as ferramentas.

## Desenvolvimento

Requisitos: Go 1.27+, Node 22+, CLI do Wails v3 (`go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0`).
No Linux: `sudo apt install libgtk-4-dev libwebkitgtk-6.0-dev libsoup-3.0-dev pkg-config build-essential`.

```bash
wails3 dev          # app com hot reload
wails3 task test    # testes Go + Vitest
wails3 build        # binário em bin/
wails3 package      # Linux: .deb, .rpm, .pkg.tar.zst, AppImage
wails3 package GOOS=windows   # Windows: instalador NSIS (requer makensis)
```

O build de Windows (`wails3 build GOOS=windows`) compila a partir do Linux sem CGO. O instalador precisa do `makensis` (`sudo apt install nsis`) ou do workflow de CI (`.github/workflows/ci.yml`), que empacota em um runner Windows.

### Ubuntu 24.04+: erro `bwrap: setting up uid map: Permission denied`

O Ubuntu 24.04 bloqueia *user namespaces* para programas sem perfil AppArmor, e o WebKitGTK precisa deles para isolar o conteúdo web. Os apps do próprio sistema (ex.: Epiphany) têm um perfil que libera isso, e o 21M também precisa de um:

- **Instalado pelo `.deb`:** o perfil `/etc/apparmor.d/twentyonem` vem no pacote e é carregado na instalação.
- **Binário de desenvolvimento (`bin/twentyonem`):** rode uma vez `sudo scripts/apparmor-dev.sh` (desfazer: `--remove`).
- **AppImage:** o caminho muda a cada execução, então não dá para criar um perfil fixo. No Ubuntu 24.04+, prefira o `.deb`.

O perfil não restringe nem libera mais nada: só dá nome ao app e permite `userns`, exatamente como o perfil do Epiphany.

## Arquitetura

Monolito modular: cada módulo em `internal/modules/` é um pacote com fronteira explícita. Eles se comunicam por interfaces (ports) ligadas em `internal/app`.

```
internal/
  app/                composição + serviços Wails (camada fina)
    mcpserver/        servidor MCP local (Streamable HTTP) para o Claude Code
  modules/
    vault/            arquivo cifrado, seções tipadas, export/import
    portfolio/        aportes, cálculos, marcos, timeline
    pricing/          status da fonte, snapshot, cooldown (+ coingecko/)
    settings/         meta, preferências, chave da API
  platform/           crypto, atomicfile, httpx
  shared/money/       Sats, Cents, Rate: aritmética exata, sem float
frontend/src/
  app/                fluxo (cofre ↔ dashboard) e composição
  features/           vault, portfolio, progress, chart, pricing, settings
  shared/             formatadores pt-BR, UI base, erros
```

Especificação completa em [`docs/spec/`](docs/spec/).
