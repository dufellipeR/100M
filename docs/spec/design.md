# 21M — Design / Arquitetura

> Status: **rascunho para aprovação** · Referência: `requirements.md`

## 1. Visão geral

```
┌──────────────────────── Frontend (Svelte 5 + TS) ─────────────────────────┐
│  features/vault   features/portfolio   features/progress   features/chart │
│  features/pricing features/settings     shared/ (ui, format, bindings)    │
└───────────────────────────────▲───────────────────────────────────────────┘
                                │ Wails v3 bindings (TS gerado) + events
┌───────────────────────────────┴──── Backend (Go) ─────────────────────────┐
│  internal/app        → composição (DI) + registro dos services Wails       │
│                                                                            │
│  internal/modules/                                                         │
│    vault/     ── Unlock, Create, ChangePassword, Export, Import, Save      │
│    portfolio/ ── Transactions CRUD, Goal, Summary, Timeline, Milestones    │
│    pricing/   ── Refresh, Status, HistoricalFX (Provider interface)        │
│    settings/  ── Goal, API key, preferências                               │
│                                                                            │
│  internal/platform/  (infra compartilhada, sem regra de negócio)           │
│    crypto/  atomicfile/  httpx/  clock/                                    │
│  internal/shared/money  (Sats, Cents, parse/format, Rate)                  │
└────────────────────────────────────────────────────────────────────────────┘
                     │                                   │
          vault.21m (arquivo cifrado)            api.coingecko.com
```

## 2. Monolito modular: regras

1. Cada módulo é **um pacote Go** em `internal/modules/<nome>/`. A API pública são os identificadores exportados (serviço, DTOs, erros), e o resto fica não exportado. Subpacotes `internal/` próprios do módulo só entram quando há algo a isolar; adaptadores (ex.: `pricing/coingecko`) ficam em subpacotes comuns, porque o `internal/app` precisa importá-los.
2. **Módulos não importam a implementação uns dos outros.** Dependências entre módulos passam por interfaces declaradas **no módulo consumidor** (ports), e o `internal/app` liga tudo.
3. **Persistência:** só o módulo `vault` lê e grava em disco. Os outros módulos são donos de uma **seção** do payload e a recebem e devolvem pelo port `Store`:
   ```go
   // declarado em portfolio, implementado via vault
   type Store interface {
       Load(ctx) (portfolio.State, error)
       Save(ctx, portfolio.State) error
   }
   ```
   Na prática, o vault oferece `vault.NewSection[T](v, "portfolio")`, um handle tipado com `Load() (T, error)` / `Save(T) error` que satisfaz o port de cada módulo. Cada seção é guardada como JSON `RawMessage` independente. Assim, trocar o formato de uma seção não mexe nas outras.
4. **Camada Wails fina:** os services expostos ao frontend ficam em `internal/app/bindings/`. Eles só traduzem DTO ↔ módulo e não têm regra de negócio.
5. **Frontend espelha os módulos:** `src/features/<modulo>/` (componentes, store e api). Uma feature não importa outra feature, só `shared/`.

### Dependências entre módulos

| Consumidor | Depende de (via port) |
|---|---|
| portfolio | Store (vault), FXProvider (pricing): busca a cotação USD/BRL histórica ao criar um aporte |
| pricing | Store (vault) para o cache/snapshot, Clock |
| settings | Store (vault) |
| vault | platform/crypto, platform/atomicfile |

## 3. Estrutura de pastas

```
21M/
├── main.go
├── internal/
│   ├── app/                 # bootstrap, DI, bindings Wails, eventos
│   ├── modules/
│   │   ├── vault/
│   │   ├── portfolio/
│   │   ├── pricing/
│   │   │   └── coingecko/
│   │   └── settings/
│   ├── platform/{crypto,atomicfile,httpx,clock}/
│   └── shared/money/
├── frontend/
│   └── src/
│       ├── app/             # App.svelte, roteamento (Unlock ↔ Dashboard)
│       ├── features/{vault,portfolio,progress,chart,pricing,settings}/
│       └── shared/{ui,format,bindings}/
├── build/                   # configs Wails (linux/windows, ícones, NSIS)
├── docs/spec/
└── Taskfile.yml
```

## 4. Modelo de dados

### 4.1 Tipos base (`shared/money`)
```go
type Sats  int64   // 1 BTC = 100_000_000
type Cents int64   // centavos de BRL ou USD
type Rate  int64   // cotação USD/BRL × 1_000_000 (6 casas)
```
- `ParseBTC("0.00123456") → Sats`: parse decimal exato em string, sem float. Rejeita mais de 8 casas.
- `ParseBRL("1.234,56")` / `ParseBRL("1234.56") → Cents`.
- Divisões (preço médio, %) são feitas com `math/big.Rat` e arredondadas só na saída.

### 4.2 Payload do vault (JSON, antes de cifrar)
```jsonc
{
  "schema_version": 1,
  "sections": {
  "portfolio": {
    "transactions": [{
      "id": "uuidv7",
      "date": "2025-03-14",          // data da compra (local, sem hora)
      "sats": 123456,
      "price_brl": 61234500,         // centavos por 1 BTC no momento da compra (0 = grátis)
      "usd_brl_rate": 5712345,       // Rate (pode ser null → USD pendente)
      "rate_source": "coingecko|manual|null",
      "note": "",
      "created_at": "RFC3339", "updated_at": "RFC3339"
    }],
    "celebrated_milestones": [1, 10]  // % já celebrados (relativos à meta atual)
  },
  "settings": {
    "goal_sats": 100000000,
    "input_unit": "btc",
    "coingecko_api_key": ""
  },
  "pricing": {
    "last_snapshot": {
      "btc_brl": 61234500, "btc_usd": 10712300,   // centavos
      "fetched_at": "RFC3339"
    },
    "last_attempt": { "at": "RFC3339", "ok": false, "error_kind": "rate_limited" }
  }
  }
}
```
- O `schema_version` permite migrações futuras (`vault/migrations`).
- Quando a meta muda, `celebrated_milestones` é recalculado: os marcos abaixo do progresso atual são marcados como celebrados, para não disparar a animação em massa.

## 5. Vault: criptografia e arquivo

### 5.1 Formato `vault.21m`
```
offset  tamanho  campo
0       4        magic "21MV"
4       1        format_version = 1
5       1        kdf_id = 1 (argon2id)
6       4        argon2 memory KiB (uint32 LE)  → 65536 (64 MiB)
10      4        argon2 iterations              → 3
14      1        argon2 parallelism             → 4
15      16       salt (random)
31      24       nonce (random, XChaCha20)
55      ...      ciphertext + tag(16)  ← AEAD com AAD = bytes[0:55]
```
- O header inteiro entra como **AAD**: alterar qualquer parâmetro invalida o tag.
- Cada gravação gera um **novo nonce**. Trocar a senha gera um **novo salt** e uma nova chave.
- Os parâmetros do KDF ficam no header, então dá para ficar mais forte no futuro sem quebrar arquivos antigos.
- Bibliotecas: `golang.org/x/crypto/argon2` e `golang.org/x/crypto/chacha20poly1305` (Go puro).

### 5.2 Ciclo de vida
- **Local:** `os.UserConfigDir()/21M/vault.21m`. No Linux fica em `~/.config/21M/`, no Windows em `%AppData%\21M\`. O diretório é criado com `0700` e o arquivo com `0600`.
- **Unlock:** lê o header, deriva a chave, abre o AEAD e desserializa. Qualquer falha devolve `ErrInvalidPasswordOrCorrupted` (uma mensagem só, para não vazar o motivo).
- **Save:** serializa, cifra, grava em `vault.21m.tmp`, faz `fsync`, copia o atual para `vault.21m.bak` e faz `rename` do tmp para `vault.21m`.
- **Em memória:** guarda a chave derivada (32 B) enquanto o vault está aberto. No "Bloquear" ou no shutdown, zera o buffer (best effort, já que Go não garante isso).
- **Import:** valida o arquivo escolhido com a senha informada **antes** de substituir.
- **Export:** copia os bytes do arquivo (já cifrado). Não decifra.
- **Concorrência:** um `sync.Mutex` no vault. Todas as escritas são serializadas.

## 6. Portfolio: cálculos

```
total_sats      = Σ sats
paid_brl(tx)    = sats × price_brl / 1e8           (derivado, não armazenado)
cost_brl        = Σ paid_brl
cost_usd        = Σ paid_brl / usd_brl_rate             (só se todas as rates existem; senão "parcial")
avg_price_brl   = cost_brl / (total_sats / 1e8)
value_brl       = total_sats × snapshot.btc_brl / 1e8
pnl_brl         = value_brl − cost_brl ;  pnl_pct = pnl_brl / cost_brl  (cost=0 → "∞/—")
progress        = total_sats / goal_sats
timeline        = aportes ordenados por data → série acumulada [(date, cum_sats)]
milestones      = [1,10,25,50,75,100] → reached? newlyCrossed?
```
- `AddTransaction` devolve o `Summary` novo **e** a lista de marcos recém-cruzados. O frontend dispara a celebração e o backend persiste em `celebrated_milestones`.
- Toda a matemática fica no Go, que é a fonte da verdade. O frontend só formata.

## 7. Pricing: integração resiliente com a CoinGecko

### 7.1 Interface
```go
type Provider interface {
    Spot(ctx) (Quote{BTCBRL, BTCUSD Cents}, error)
    HistoricalUSDBRL(ctx, date) (Rate, error)
}
```
O adaptador CoinGecko fica em `pricing/coingecko` (importado só pelo `internal/app`, que faz a composição). Um segundo provider pode entrar depois sem mudar o resto.

### 7.2 Endpoints
- **Spot:** `GET /api/v3/simple/price?ids=bitcoin&vs_currencies=brl,usd`
- **Histórico:** `GET /api/v3/coins/bitcoin/history?date=dd-mm-yyyy&localization=false`. A rate USD/BRL sai de `market_data.current_price.brl / .usd`.
  - No plano free/demo, o histórico costuma ser limitado aos últimos ~365 dias. Fora disso, o erro vira `ErrOutOfRange` e a UI oferece a entrada manual.
- **Base URL:** `https://api.coingecko.com`. Com chave demo, envia o header `x-cg-demo-api-key`.
- ⚠️ Antes de implementar, conferir na documentação atual os endpoints, os limites e a exigência de chave (tarefa T4.1).

### 7.3 Proteções
| Proteção | Detalhe |
|---|---|
| Timeout | 10 s por requisição (`context`). |
| Retry | Até 2 retentativas com backoff de 0,5 s e 1,5 s, com jitter. Só em erro de rede, timeout e 5xx. **Nunca** em 4xx. |
| 429 | Não faz retry. Lê o `Retry-After` e o botão Atualizar fica bloqueado até esse momento. |
| Cooldown | Mínimo de 30 s entre consultas (manuais ou automáticas). Uma busca automática dentro do cooldown é ignorada em silêncio. |
| Validação | Decodificação estrita. Campos ausentes, preço ≤ 0 ou absurdo (desvio > 90 % do último snapshot) viram `ErrBadResponse`. |
| Tamanho | Body limitado a 1 MiB (`io.LimitReader`). |
| User-Agent | Genérico: `21M-desktop/<versão>`. |
| Erros tipados | `network`, `timeout`, `rate_limited`, `server`, `bad_response`, `unauthorized`, `out_of_range`, cada um com mensagem pt-BR. |

### 7.4 Status (exposto à UI)
```go
type Status struct {
    State      "ok" | "stale" | "unavailable"
    Snapshot   *Snapshot     // último válido
    LastError  *ErrorKind
    RetryAfter *time.Time
}
```
- `stale` quando o último refresh falhou mas existe snapshot, **ou** quando o snapshot tem mais de 24 h.
- Na UI, o badge fica no header com tooltip ("Última atualização: … · Erro: limite de requisições, tente após 14:32").

## 8. Contrato Wails (bindings)

| Service | Métodos |
|---|---|
| `VaultService` | `Exists() bool`, `Create(pw)`, `Unlock(pw)`, `Lock()`, `ChangePassword(old,new)`, `Export() (path)`, `Import(pw) (path)` |
| `PortfolioService` | `List()`, `Add(input) (Summary, []Milestone)`, `Update(id,input)`, `Delete(id)`, `Summary()`, `Timeline()` |
| `PricingService` | `Refresh() Status`, `Status() Status`, `ResolveRate(date) (Rate, error)` |
| `SettingsService` | `Get()`, `SetGoal(sats)`, `SetAPIKey(k)`, `SetInputUnit(u)` |

- Os diálogos de arquivo (export/import) usam a API de dialogs do Wails v3.
- Os DTOs de saída usam **números inteiros** (sats, centavos, ppm). O máximo de sats (2,1×10¹⁵) fica abaixo de 2^53, então o `number` do JS é exato. Os DTOs de **entrada** (formulário) usam strings, e o parse exato e pt-BR é feito no Go.
- Erros chegam ao frontend com `code` + `message` (pt-BR).

## 9. Frontend

- **Svelte 5 (runes)**, TypeScript estrito, Tailwind v4, Vite.
- **Fluxo:** `App` começa em `Unlock`/`CreateVault` e vai para o `Dashboard`.
- **Dashboard:** header (status de preço + botão Atualizar + config), `ProgressCoin` (D: líquido + marcos, com alternância para o Mosaico), cards de números, `AccumulationChart` e lista de aportes com o botão "+ Aporte" (modal).
- **ProgressCoin:**
  - SVG: moeda ₿ cinza por baixo; por cima, um `clipPath` circular contendo um `path` de onda laranja `#F7931A`, animado por translateX e com altura = progresso.
  - Marcos: régua vertical ao lado da moeda.
  - Celebração: pulso e brilho na moeda + partículas em canvas leve (~1,5 s).
  - Mosaico: canvas 100×100, com as células acesas em ordem espiral do centro para fora (mais bonito que linha por linha).
- **ECharts:** importação modular (`echarts/core` + LineChart + componentes usados), tema escuro customizado.
- **Formatação:** `Intl.NumberFormat('pt-BR')` para BRL e USD. BTC com 8 casas, com separação visual `0,00 123 456`.
- **Paleta:** fundo `#0B0B0F`, superfícies `#15151C`, laranja `#F7931A`, verde `#22C55E`, vermelho `#EF4444`, texto `#E5E7EB`.

## 10. Build e distribuição
- Wails v3 CLI (`wails3`) + `Taskfile.yml` gerado pelo template.
- **Linux:** precisa de `libgtk-3-dev` e `libwebkit2gtk-4.1-dev`. Gera AppImage e .deb.
- **Windows:** WebView2 (bootstrapper no instalador NSIS). O build do Windows em CI usa um runner `windows-latest`, porque o cross-compile a partir do Linux funciona, mas o NSIS e a assinatura ficam mais simples no runner nativo.
- CI no GitHub Actions (opcional nesta fase), com matriz ubuntu/windows: `go test ./...`, `vitest` e `wails3 package`.

## 11. Riscos e decisões em aberto
| Risco / ponto | Mitigação |
|---|---|
| A versão do Wails v3 pode mudar de API | Fixar a versão no `go.mod`. A camada de bindings é fina e isola o impacto. |
| Histórico da CoinGecko limitado a ~365 dias | Entrada manual da cotação. Aporte com USD "pendente" é sinalizado. |
| CoinGecko muda o formato ou passa a exigir chave | Validação estrita + estado `unavailable` visível + interface `Provider` para trocar de fonte. |
| Esquecer a senha | Aviso explícito na criação. Decisão consciente: sem recuperação. |
| Arquivo corrompido em queda de energia | Gravação atômica + `.bak`. |
| MCP exposto a outro processo local ou site | Loopback + token bearer + bloqueio de `Origin`/`Host` + opt-in. Só registra transações novas (sem editar ou excluir). |
| Dados financeiros vão para o contexto do Claude | Opt-in explícito, com o aviso exibido no toggle. |

## 12. Servidor MCP (integração com o Claude Code)

### 12.1 Topologia
```
Claude Code ──HTTP (Streamable HTTP, MCP)──▶ 127.0.0.1:21210/mcp
                Authorization: Bearer <token>        │
                                                     ▼
                              App 21M (processo Wails, cofre desbloqueado)
                              internal/app/mcpserver ──▶ portfolio.Service / pricing.Service
                                                     └─▶ evento Wails "portfolio:changed" ─▶ frontend
```
- O servidor roda **dentro do processo do app**, porque é ele quem tem a chave e o payload decifrado em memória. Um processo separado gravando no `vault.21m` seria sobrescrito no próximo save do app.
- Transporte **Streamable HTTP**, que o Claude Code suporta nativamente (`claude mcp add --transport http`). Isso dispensa um binário-ponte stdio: é um processo e um ponto de falha a menos.
- SDK: `github.com/modelcontextprotocol/go-sdk` v1.9.0 (oficial), em modo **stateless** (sem sessão: cada requisição é independente, o que basta para ferramentas sem notificações).

### 12.2 Onde fica o código
- `internal/app/mcpserver/` é uma camada **fina**, no mesmo papel de `internal/app/services`: define as ferramentas, traduz os argumentos para `portfolio.TxInput` e chama os serviços. Não tem regra de negócio.
- `settings` ganha `MCPEnabled bool` e `MCPToken string` (persistidos na seção `settings` do vault), além de `SetMCPEnabled` e `RotateMCPToken`. Desligar mantém o token, então religar não exige reconfigurar o Claude Code.
- `internal/app/mcp.go` (`mcpControl.Sync`) liga ou desliga o servidor conforme cofre + settings. O `VaultService` chama `Sync` depois de criar, desbloquear, importar, bloquear e no shutdown.
- `SettingsService` (Wails) ganha `MCPStatus()` (ligado, porta, escutando ou erro, comando de instalação), `SetMCPEnabled(bool)` e `RotateMCPToken()`.

### 12.3 Ciclo de vida
| Evento | Ação |
|---|---|
| Cofre desbloqueado e `MCPEnabled` | `Start()`: abre o listener em `127.0.0.1:21210` |
| Toggle ligado/desligado | `Start()` / `Stop()` |
| Token rotacionado | Troca o token em memória. As requisições com o token antigo passam a receber 401 |
| Cofre bloqueado / app fechado | `Stop()` (shutdown gracioso, 2 s) |
| Porta ocupada | O status mostra "porta 21210 em uso" na tela de configurações. O app segue normalmente |

Porta fixa `21210` na v1, para o comando `claude mcp add` não mudar a cada execução.

### 12.4 Segurança
- Bind **só em loopback** (`127.0.0.1`), nunca em `0.0.0.0`.
- Token de 32 bytes aleatórios (`crypto/rand`, base64url) com comparação em tempo constante. Sem token ou com token errado, a resposta é 401.
- **Proteção contra DNS rebinding:** a requisição é rejeitada se o `Host` não for `127.0.0.1:21210`/`localhost:21210` ou se vier um header `Origin`. O Claude Code não envia `Origin`; navegadores enviam.
- Limite de corpo (64 KiB) e timeouts de leitura e escrita.
- Na tela, o comando aparece com o token mascarado; o botão Copiar leva o comando completo.
- Ferramentas anotadas: `get_summary` e `list_contributions` com `readOnlyHint`, `add_contribution` com `destructiveHint=false`. O Claude Code pede permissão ao usuário antes de cada chamada, a menos que ele libere.
- Nada do vault é logado.

### 12.5 Ferramentas (contrato)
| Ferramenta | Entrada | Saída |
|---|---|---|
| `get_summary` | — | Resumo + status do preço (`ok` / `stale` / `unavailable`). Sats como inteiro; BTC e moedas como string decimal exata (`"0.10000000"`, `"60000.00"`); percentuais com 4 casas |
| `list_contributions` | `from?`, `to?` (YYYY-MM-DD), `limit?` (padrão 50, máximo 500) | Aportes do mais recente para o mais antigo: `id`, `date`, `sats`, `priceBrl`, `paidBrl`, `usdBrlRate`, `note` |
| `add_contribution` | `date` (YYYY-MM-DD), `amount` (string), `unit` (`btc`/`sats`), `price_brl` (string, **obrigatório**), `usd_brl_rate?`, `note?` | `ChangeResult`: o aporte criado, o resumo novo, `newMilestones` e `rateWarning` |

- Números entram como **string**, para manter a precisão (RNF-04), e passam pelo mesmo `parse` do formulário: aceita `0,001` ou `0.001`. Um `FieldError` volta como erro de ferramenta legível (`isError: true`, mensagem em pt-BR com o campo).
- O MCP **não** usa o padrão "preço vazio = gratuito" do formulário. `price_brl` é obrigatório no schema, para o Claude não registrar um aporte gratuito por engano.

### 12.6 Atualização da UI
Depois de um `add_contribution` bem-sucedido, o mcpserver emite o evento Wails `portfolio:changed` com `{source: "mcp", result: ChangeResult}`. O store de portfolio do frontend escuta esse evento e segue o mesmo caminho pós-aporte da UI: recarrega a lista e o resumo, faz o refresh de preço, celebra os `newMilestones` e mostra o toast "Aporte registrado pelo Claude".

## 13. Vendas e importação em lote

### 13.1 Modelo
`Transaction` ganha dois campos. Não há migração de schema: um `kind` vazio é lido como compra.
```go
Kind string `json:"kind"` // "buy" | "sell" ("" = buy, dados antigos)
Ref  string `json:"ref"`  // id estável da origem (importação); único quando preenchido
```
- `Sats` continua **positivo**, e o sinal vem de `Kind`. `PriceBRL` é o preço de compra ou de venda por BTC. `Paid()` é o valor pago na compra e o valor recebido na venda.
- Venda: `PriceBRL > 0` (venda a preço zero seria um envio, fora de escopo). A cotação USD do dia é resolvida igual à da compra.
- `TxInput` ganha `Kind` e `Ref`, e a importação ganha `TotalBRL` (alternativa a `PriceBRL`: `price = PricePerBTC(total, sats)`, com erro de arredondamento menor que 1 centavo no valor derivado).

### 13.2 Cálculo (`compute` vira uma simulação cronológica)
```
ordenar por (date, compras antes de vendas, created_at)
para cada tx:
  compra: held += sats; cost_brl += paid; cost_usd += paid/rate
  venda:  se sats > held → ErrInsufficient{txID, date}
          out_brl  = MulDiv(cost_brl, sats, held)      // custo médio baixado
          realized_brl += paid − out_brl ; cost_brl −= out_brl ; held −= sats
          (idem USD quando todas as cotações até aqui existem)
```
- `Summary` ganha `RealizedPnLBRL`, `RealizedPnLUSD *Cents` (nil se houver USD pendente), `BoughtSats`, `SoldSats` e `SellCount`. `CostBRL`/`CostUSD` passam a ser o custo do saldo e `AvgPrice = cost / held`.
- Implementação: `replay` (ledger) em `portfolio/summary.go`. Um saldo negativo vira `*BalanceError{SaleID, Date, Missing}`, que a camada Wails mapeia para o código `insufficient_balance`.
- **Validação global:** `Add`, `Update`, `Delete` e `Import` simulam o estado novo **antes** de gravar. Se algum ponto ficar negativo, o resultado é um `FieldError{"amount", "saldo insuficiente em dd/mm/aaaa: …"}` (venda nova) ou `ErrWouldGoNegative` com a venda afetada (editar/excluir compra).
- `timeline`: `DaySats` é o líquido do dia (pode ser negativo) e `CumSats` é sempre ≥ 0.
- **Marcos:** `commit` continua celebrando só o que não está em `celebrated_milestones`, e essa lista nunca encolhe por causa de venda. Ao recuperar um marco, ele já está na lista e não anima de novo.

### 13.3 Importação (`portfolio.Import`)
```go
type ImportResult struct {
    Created, Skipped int
    Errors      []RowError // {Row, Field, Msg}; não vazio → nada gravado
    RateWarnings int       // linhas com USD pendente
    Change      ChangeResult
}
func (s *Service) Import(ctx, rows []TxInput) (ImportResult, error)
```
1. Faz o parse de todas as linhas e junta os erros por linha (sem parar na primeira). Máximo de 2.000 linhas por chamada.
2. Pula as linhas cujo `Ref` já existe no cofre ou se repete no próprio lote.
3. Ordena as novas por data (estável na ordem recebida), simula junto com as existentes e valida o saldo.
4. **Cotação USD:** usa `usd_brl_rate` da linha quando vier. Senão busca no provider, com **orçamento de 25 dias distintos** por importação e parada no primeiro erro de limite (429). O resto fica pendente e é contado em `RateWarnings`. Mais de 365 dias já fica pendente sem nenhuma requisição (comportamento atual).
5. Grava uma vez (`commit`) e emite um único `portfolio:changed` com `{source:"mcp", count}`.

### 13.4 MCP
| Ferramenta | Mudança |
|---|---|
| `add_transaction` | Substitui `add_contribution`: `kind` (`buy`/`sell`), `date`, `amount`, `unit`, `price_brl` (venda: > 0), `usd_brl_rate?`, `note?`. Recusa venda acima do saldo da data. `destructiveHint=false` |
| `import_transactions` | `items[]`: `kind` (`buy`/`sell`), `date`, `amount`, `unit`, `price_brl` **ou** `total_brl`, `usd_brl_rate?`, `note?`, `ref?`; `dry_run?`. Retorna `created`, `skipped`, `errors[]` (linha/campo/mensagem), `rate_warnings` e o resumo |
| `list_contributions` | Cada item ganha `kind` e `ref`; novo filtro `kind?` |
| `get_summary` | Ganha `realized_pnl_brl/usd`, `bought_btc`, `sold_btc` e `sell_count` |

- `dry_run: true` valida tudo e devolve o que seria criado ou pulado, sem gravar. As instruções do servidor orientam o Claude a rodar um dry run, mostrar o resultado ao usuário e só então importar.
- As instruções também orientam a usar um `ref` estável por linha da planilha, para que uma reimportação não duplique nada.

### 13.5 UI
- **TxForm:** alternância Compra/Venda no topo. Na venda, o rótulo vira "Preço de venda (BRL por BTC)", e um erro de saldo aparece no campo quantidade.
- **TxList:** badge "Venda" e quantidade com "−" em vermelho suave. A coluna de valor mostra "recebido" na venda.
- **StatsGrid:** novo card **"Lucro realizado"** (BRL, com USD abaixo), que só aparece quando há venda. "Total investido" passa a se chamar **"Custo do saldo"**.
- **Gráfico e replay:** a série aceita degraus para baixo.
- **Evento:** com `count > 1`, o toast diz "N movimentações importadas pelo Claude".
