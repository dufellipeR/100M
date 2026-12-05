# 21M — Plano de implementação

> Cada tarefa referencia os requisitos (RF/RNF) e tem um critério de pronto (✅).
> Ordem pensada para ter algo rodando cedo e ir empilhando valor.

## Fase 0: Ambiente e scaffold
- [ ] **T0.1** Instalar Go (última estável) e as deps do Linux (`libgtk-3-dev`, `libwebkit2gtk-4.1-dev`). Instalar a CLI `wails3` e rodar `wails3 doctor`. Verificar qual é a versão atual do Wails v3 e fixá-la.
  ✅ `wails3 doctor` sem erros.
- [ ] **T0.2** `git init`, criar o projeto a partir do template Svelte+TS do Wails v3 e configurar Tailwind v4 + tema escuro base.
  ✅ `wails3 dev` abre a janela com a tela escura.
- [ ] **T0.3** Criar a estrutura de pastas do monolito modular (design §3), com `golangci-lint`, `gofmt`, `vitest` e `.gitignore`.
  ✅ `go test ./...` e `npm test` rodam (vazios).

## Fase 1: Núcleo compartilhado
- [ ] **T1.1** `shared/money`: tipos `Sats`, `Cents`, `Rate` e parsers exatos (`ParseBTC`, `ParseSats`, `ParseBRL`, `ParseRate`), mais os formatadores para DTO. *(RNF-04, RF-02.3)*
  ✅ Testes de tabela: casos de borda (8 casas, vírgula/ponto, negativos, overflow).
- [ ] **T1.2** `platform/crypto`: KDF Argon2id + seal/open XChaCha20-Poly1305 com header como AAD. *(RNF-05)*
  ✅ Testes: roundtrip; senha errada falha; adulterar 1 byte (header ou corpo) falha.
- [ ] **T1.3** `platform/atomicfile`: write tmp + fsync + rename + `.bak`, com permissões 0600/0700. *(RNF-06)*
  ✅ Testes: gravação, backup e permissões.

## Fase 2: Módulo vault
- [ ] **T2.1** Formato `vault.21m` (encode/decode do header) + `Create`, `Unlock`, `Lock`, `Save`, com mutex. *(RF-01.1–01.3, 01.8)*
- [ ] **T2.2** Payload com seções (`RawMessage`) e o port `Store` por módulo, com `schema_version` e um esqueleto de migrações.
- [ ] **T2.3** `ChangePassword`, `Export` e `Import` (validar antes de substituir). *(RF-01.4, 01.6, 01.7)*
  ✅ Testes de integração em diretório temporário cobrindo o ciclo completo.

## Fase 3: Módulo portfolio
- [ ] **T3.1** Entidade `Transaction` + validações + CRUD sobre o `Store`. *(RF-02.1–02.3, 02.5)*
- [ ] **T3.2** `Summary`: total, custo, preço médio, valor, P&L, restante. Recebe o snapshot de preço como parâmetro. *(RF-04)*
  ✅ Testes com cenários conhecidos (incluindo custo zero, sem snapshot e USD parcial).
- [ ] **T3.3** `Timeline` acumulada + `Milestones` (alcançados e recém-cruzados) + `celebrated_milestones`, com recálculo ao mudar a meta. *(RF-03, RF-05.1)*

## Fase 4: Módulo pricing
- [ ] **T4.1** Revisar a documentação atual da CoinGecko (endpoints, limites, chave demo) e atualizar o design §7.2 se necessário.
- [ ] **T4.2** `platform/httpx`: client com timeout, retry/backoff, limite de body e User-Agent genérico. *(RNF-07)*
- [ ] **T4.3** Adaptador `coingecko`: `Spot` e `HistoricalUSDBRL`, com erros tipados. *(RF-06.4)*
  ✅ Testes com `httptest`: 200 ok, 429 com `Retry-After`, 500, timeout, JSON malformado, preço 0 e 401.
- [ ] **T4.4** `PricingService`: Refresh, persistência do snapshot e `Status` (ok, stale, unavailable), mais o cooldown. *(RF-06.1–06.3)*
- [ ] **T4.5** Integrar `ResolveRate` ao `Add`/`Update` do portfolio, via port, com o fallback "pendente/manual". *(RF-02.4)*

## Fase 5: Módulo settings + app/bindings
- [ ] **T5.1** `settings`: meta, chave da API e unidade de entrada. *(RF-03.1, RF-07)*
- [ ] **T5.2** `internal/app`: DI, registro dos 4 services Wails, mapeamento de erros (`code` + `message`) e geração dos bindings TS. *(design §8)*
  ✅ O frontend chama `VaultService.Exists()` e recebe a resposta.

## Fase 6: Frontend, fluxo de acesso
- [ ] **T6.1** `shared/`: formatadores pt-BR (BRL, USD, BTC, sats, %) com Vitest + componentes base (Button, Input, Modal, Card, Toast).
- [ ] **T6.2** Telas `CreateVault` (com aviso de senha irrecuperável) e `Unlock`. *(RF-01.1–01.3)*
  ✅ Criar o vault, fechar, reabrir e desbloquear funciona. Senha errada mostra erro.

## Fase 7: Frontend, dashboard
- [ ] **T7.1** Header com o badge de status de preço + botão Atualizar (cooldown e retry-after). *(RF-06)*
- [ ] **T7.2** Cards de números: acumulado, valor atual BRL/USD, custo, preço médio, P&L e restante. *(RF-04)*
- [ ] **T7.3** Modal de aporte (alternância BTC/sats, BRL, data, nota, cotação manual) + lista com editar e excluir. *(RF-02)*

## Fase 8: Visual de progresso (opção D)
- [ ] **T8.1** `ProgressCoin` em SVG: moeda dessaturada + líquido com onda + % central. *(RF-03.3)*
- [ ] **T8.2** Régua de marcos + animação de celebração (uma vez por marco) + `prefers-reduced-motion`. *(RF-03.3, 03.4)*
- [ ] **T8.3** Modo Mosaico em canvas 100×100 (espiral) + alternância lembrada nas settings. Estado acima de 100 %. *(RF-03.3, 03.5)*
  ✅ Revisão visual com você antes de seguir. Ponto de ajuste estético.

## Fase 9: Gráfico
- [ ] **T9.1** `AccumulationChart` com ECharts modular: linha em degraus, linha da meta, marcos tracejados, tooltip e tema escuro. *(RF-05)*

## Fase 10: Configurações
- [ ] **T10.1** Tela de configurações: meta, chave CoinGecko, unidade, trocar senha, exportar e importar (dialogs nativos). *(RF-07, RF-01.4–01.7)*

## Fase 11: Empacotamento e qualidade
- [ ] **T11.1** Ícone do app, metadados, `wails3 package` Linux (AppImage + .deb).
- [ ] **T11.2** Build do Windows (NSIS + WebView2) e teste manual em uma máquina ou VM Windows.
- [ ] **T11.3** (Opcional) GitHub Actions com matriz ubuntu/windows: testes + artefatos.
- [ ] **T11.4** README: como rodar, compilar, onde fica o vault e o aviso sobre a senha.

---

### Decisões confirmadas
- Sem campo de taxa: o valor pago já inclui taxas.
- Aporte com mais de ~365 dias: a cotação USD fica pendente até ser digitada manualmente.
- Repositório git com commits incrementais por fase.
