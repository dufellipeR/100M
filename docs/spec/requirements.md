# 21M — Requisitos

> Status: **rascunho para aprovação** · Data: 2026-12-05

## 1. Visão

App desktop pessoal (Linux + Windows) para **acompanhar e motivar a jornada até 1 BTC** (ou outra meta). O foco é controle pessoal e motivação: não é um app de trading, não mostra gráfico de preço do mercado e não atualiza ao vivo.

## 2. Glossário

| Termo | Definição |
|---|---|
| **sats** | 1 BTC = 100.000.000 sats. É a unidade interna de quantidade. |
| **Meta** | Quantidade alvo em sats. Padrão: 100.000.000 (1 BTC). |
| **Aporte** | Uma transação de entrada: compra ou recebimento a custo zero. |
| **Preço de compra** | Cotação de 1 BTC em BRL no momento do aporte, informada pelo usuário. |
| **Custo total** | Soma, em BRL, do custo de cada aporte (quantidade × preço de compra). |
| **Preço médio** | Custo total ÷ BTC acumulado. |
| **Vault** | Arquivo único, criptografado, com todos os dados do usuário. |
| **Snapshot de preço** | Último preço BTC/BRL e BTC/USD obtido no refresh, com data e hora. |

## 3. Requisitos funcionais

### RF-01 Vault (dados criptografados em repouso)
- **RF-01.1** Na primeira execução, o app pede a criação de uma senha (mínimo de 8 caracteres, digitada duas vezes) e mostra um aviso claro: *"Se esquecer a senha, os dados não podem ser recuperados."*
- **RF-01.2** Nas execuções seguintes, o app abre na tela de desbloqueio. Sem a senha correta, nenhum dado é exibido.
- **RF-01.3** Senha errada ou arquivo adulterado geram uma mensagem de erro, e os dados nunca são parcialmente carregados.
- **RF-01.4** O usuário pode **trocar a senha**. Isso exige a senha atual, e o vault é recifrado.
- **RF-01.5** Não há bloqueio automático. O vault fica aberto até o app ser fechado (ou até o botão "Bloquear", opcional).
- **RF-01.6** **Exportar:** salva uma cópia do próprio arquivo do vault (continua cifrado) em um local escolhido pelo usuário.
- **RF-01.7** **Importar:** o usuário escolhe um arquivo de vault e digita a senha dele. O arquivo só substitui o atual se abrir com sucesso, e o vault anterior é guardado como backup `.bak`.
- **RF-01.8** Nenhum dado do usuário é gravado em disco sem criptografia: nem logs, nem cache, nem config.

### RF-02 Transações (aportes)
- **RF-02.1** Criar um aporte com: **data da compra**, **quantidade** (em BTC ou sats, com alternância), **preço do BTC em BRL no momento da compra** (pode ser 0) e **nota** (opcional). O valor pago não é digitado: o app calcula quantidade × preço de compra.
- **RF-02.2** Aportes com preço de compra 0 são aceitos (sats recebidos de graça, trabalho, cashback…).
- **RF-02.3** A quantidade deve ser > 0 e ter no máximo 8 casas decimais em BTC. O valor em BRL deve ser ≥ 0, com 2 casas.
- **RF-02.4** O valor em USD do aporte usa a **cotação USD/BRL do dia da compra**. Ao salvar, o app tenta buscar essa cotação. Se a busca falhar, ou se a data estiver fora do alcance da API, o usuário pode digitar a cotação manualmente ou deixar pendente. O USD daquele aporte aparece como "—" e é sinalizado.
- **RF-02.5** Listar, editar e excluir aportes (excluir pede confirmação).
- **RF-02.6** Vendas: ver RF-09. Envios e transferências entre carteiras continuam fora (não mudam o saldo).

### RF-03 Meta e progresso
- **RF-03.1** A meta padrão é 1 BTC e pode ser configurada (ex.: 0,1 / 0,5 / 2 BTC).
- **RF-03.2** Progresso = sats acumulados ÷ meta, exibido com 2 a 4 casas (ex.: `12,3456 %`).
- **RF-03.3** **Visual híbrido (opção D):**
  - Uma moeda Bitcoin em SVG, cinza e dessaturada, enchida por um **"líquido" laranja com ondulação** na altura proporcional ao progresso.
  - **Marcos** na lateral, relativos à meta: 1 %, 10 %, 25 %, 50 %, 75 % e 100 %. Os marcos já atingidos ficam acesos.
  - **Celebração:** uma animação curta quando um aporte faz o progresso cruzar um marco. Cada marco celebra **uma única vez**.
  - **Alternância para o modo Mosaico:** a moeda vira uma grade de 100×100 células, e cada célula vale meta/10.000. As células acesas representam o acumulado.
- **RF-03.4** Quando o usuário pede movimento reduzido (`prefers-reduced-motion`), as animações são desativadas (inclusive o replay).
- **RF-03.5** Se o acumulado passar da meta, o visual fica cheio e mostra o excedente (ex.: `112 %`).
- **RF-03.6** **Replay da evolução:** ao alternar entre Líquido e Mosaico, a moeda volta a zero e refaz o preenchimento aporte por aporte, em ordem de data, mostrando a data e o valor de cada um. O replay é mais lento que o preenchimento inicial: cerca de 3 s no total, entre 0,35 s e 0,9 s por dia com aporte. Alternar de novo no meio reinicia o replay.

### RF-04 Painel de números
- **RF-04.1** **BTC acumulado** (BTC e sats).
- **RF-04.2** **Valor atual da carteira** em BRL e USD (acumulado × preço do último refresh).
- **RF-04.3** **Custo total** em BRL (e em USD, quando todas as cotações históricas existem).
- **RF-04.4** **Preço médio** em BRL (e USD).
- **RF-04.5** **Ganho/perda não realizado:** valor atual − custo total, em valor absoluto e em %, nas duas moedas. Verde para ganho, vermelho para perda.

### RF-05 Gráfico
- **RF-05.1** Gráfico de **evolução do BTC acumulado no tempo** (linha em degraus, data × BTC), feito com Apache ECharts.
- **RF-05.2** Linha horizontal marcando a meta, e os marcos como linhas tracejadas sutis.
- **RF-05.3** Tooltip com data, BTC acumulado e o aporte daquele dia.
- **RF-05.4** Sem gráfico de preço de mercado.

### RF-06 Preços (CoinGecko)
- **RF-06.1** A cotação (BTC em BRL e USD) é buscada **automaticamente ao abrir o app** (após o desbloqueio) e **após registrar um novo aporte**, além do botão **Atualizar**. As buscas automáticas são silenciosas (o resultado aparece só no selo de status) e respeitam o cooldown. Não há polling nem atualização ao vivo.
- **RF-06.2** O último snapshot válido é guardado no vault e usado ao abrir o app, com o indicativo "atualizado em dd/mm/aaaa hh:mm".
- **RF-06.3** **Status da fonte sempre visível**, com estes estados:
  - 🟢 **OK**: o último refresh funcionou.
  - 🟡 **Desatualizado**: usando o snapshot antigo, com mais de 24 h, ou o último refresh falhou mas existe cache.
  - 🔴 **Indisponível**: falhou e não há cache. Os valores em moeda aparecem como "—", mas o progresso em BTC continua funcionando.
- **RF-06.4** A falha mostra um motivo legível: sem internet, timeout, limite de requisições (429), erro do servidor (5xx), resposta inesperada (mudança de formato) ou chave inválida.
- **RF-06.5** Uma chave *Demo API* da CoinGecko opcional pode ser configurada (guardada dentro do vault).
- **RF-06.6** O app funciona 100 % offline para cadastro e progresso. Só os valores em moeda dependem da API.

### RF-07 Configurações
- Meta, chave da CoinGecko, unidade padrão de entrada (BTC ou sats), trocar senha, exportar e importar.

### RF-08 Integração com o Claude (MCP)
- **RF-08.1** O 21M expõe um servidor **MCP** local para o **Claude Code** consultar a carteira e **registrar compras e vendas novas** (uma a uma ou em lote, ver RF-08.7). Editar e excluir ficam fora: continuam só na UI.
- **RF-08.2** **Opt-in:** o servidor vem desligado. Um toggle em Configurações → "Integração com o Claude" o liga, e a escolha fica salva no vault.
- **RF-08.3** O MCP só responde com o **app aberto e o cofre desbloqueado**. Bloquear o cofre ou fechar o app derruba o servidor. A senha nunca sai do app.
- **RF-08.4** **Acesso protegido:** o servidor escuta só em `127.0.0.1` e exige um token secreto gerado pelo app. A tela de configurações mostra o comando `claude mcp add …` pronto para copiar e um botão para **gerar um novo token**, que invalida o anterior.
- **RF-08.5** **Ferramentas:**
  - `get_summary`: progresso rumo à meta, total em sats, custo, preço médio, valor atual, P&L e status do preço.
  - `list_contributions`: lista de aportes, com filtro opcional de período e limite.
  - `add_contribution`: registra um aporte com data, quantidade (BTC ou sats), preço do BTC em BRL, cotação USD opcional e nota. Usa as **mesmas validações** do formulário. O preço é **obrigatório**: aporte gratuito exige `"0"` explícito.
- **RF-08.6** Um aporte registrado pelo MCP **aparece na hora** no app, com toast ("Aporte registrado pelo Claude"), atualização de preço e celebração de marco iguais às de um aporte manual.
- **RF-08.7** **Importação em lote:** a ferramenta `import_transactions` recebe uma lista de compras e vendas (ex.: o Claude lendo uma planilha de movimentações). A importação é **tudo ou nada**: se uma linha for inválida, nada é gravado e a resposta aponta as linhas com erro. Ela grava o cofre uma vez, gera um único toast ("N movimentações importadas pelo Claude") e no máximo uma celebração.
- **RF-08.8** **Reimportar sem duplicar:** cada linha pode trazer um `ref`, um identificador estável da origem (ex.: `"binance:123"` ou `"planilha:linha-42"`). Linhas com `ref` já existente são **puladas** e contadas na resposta. Na importação, o preço pode vir como **preço por BTC** ou como **valor total em BRL**; neste caso o app calcula o preço.

### RF-09 Vendas
- **RF-09.1** Uma transação é **compra** ou **venda**. A venda tem data, quantidade, **preço do BTC em BRL na venda** (> 0), cotação USD opcional e nota. O valor recebido é derivado (quantidade × preço). O formulário e a lista ganham a alternância e o indicador Compra/Venda.
- **RF-09.2** **Saldo nunca negativo:** em qualquer data, o acumulado não pode ficar abaixo de zero. Uma venda maior que o saldo daquela data é recusada. Editar ou excluir uma compra que deixaria uma venda posterior sem saldo também é recusado, com uma mensagem que aponta a venda afetada.
- **RF-09.3** **Custo médio** (método da Receita Federal para cripto): a venda baixa o custo pelo preço médio do momento, e o preço médio do que sobra não muda. O cálculo segue a ordem cronológica: por data e, no mesmo dia, **compras antes de vendas** e depois a ordem de registro. Extratos de corretora costumam listar o dia do mais novo para o mais antigo, e essa regra evita recusar um day trade.
- **RF-09.4** **Lucro realizado** = Σ (valor recebido − custo baixado), em BRL e em USD. Em USD, só aparece quando todas as cotações existem. É exibido em um card próprio do painel.
- **RF-09.5** O "Total investido" passa a ser o **custo do saldo atual** (custo de aquisição do que você ainda tem). O ganho/perda não realizado continua sendo valor atual − esse custo.
- **RF-09.6** **Progresso e marcos:** a venda reduz o acumulado e o progresso. Cada marco é comemorado **uma única vez**: ao recuperar um marco perdido, a régua acende de novo, sem animação. O gráfico mostra a queda em degrau, e o replay da evolução também desce.
- **RF-09.7** **MCP:** `add_contribution` é substituída por uma única **`add_transaction`** com `kind` (`buy`/`sell`). `list_contributions` e `get_summary` passam a incluir o tipo e o lucro realizado.

## 4. Requisitos não funcionais

| ID | Requisito |
|---|---|
| RNF-01 | **Plataformas:** Linux x64 (AppImage + .deb) e Windows x64 (instalador NSIS). |
| RNF-02 | **Stack:** Go + Wails v3, frontend Svelte 5 + TypeScript + Tailwind, gráficos Apache ECharts. Só tema escuro. |
| RNF-03 | **Arquitetura:** monolito modular (ver `design.md`). Módulos isolados, com fronteiras explícitas. |
| RNF-04 | **Precisão:** quantidades em `int64` sats e dinheiro em `int64` centavos. Zero `float` em cálculo persistido. A conversão de float só acontece na exibição. |
| RNF-05 | **Criptografia:** Argon2id para derivar a chave e XChaCha20-Poly1305 (AEAD), em Go puro, sem CGO. |
| RNF-06 | **Integridade:** gravação atômica (tmp + fsync + rename) e backup da versão anterior. |
| RNF-07 | **Resiliência da API:** timeout de 10 s, até 2 retentativas com backoff (exceto em 4xx) e validação da resposta antes de aceitar. |
| RNF-08 | **Desempenho:** desbloqueio em ≤ 1,5 s em uma máquina comum. A UI responde com até 10.000 aportes. |
| RNF-09 | **Idioma:** interface em pt-BR, números no formato brasileiro (`1.234,56`). O código fica em inglês. |
| RNF-10 | **Testes:** cobertura dos módulos de domínio, crypto e adaptador da API com testes unitários Go. Formatadores do frontend testados com Vitest. |

## 5. Fora de escopo (v1)
- Envios/transferências e taxas (as vendas e o lucro realizado entraram no RF-09).
- Integração direta com APIs de corretoras: a importação é feita pelo Claude via MCP (RF-08.7).
- Leitura de carteiras ou xpub on-chain.
- Gráfico de preço de mercado.
- Recuperação de senha, bloqueio automático e modo privacidade.
- Sincronização em nuvem, mobile, tema claro.

## 6. Ideias futuras (backlog)
- Gráfico de barras de **aportes por mês** (em sats), útil para ver constância e DCA.
- Gráfico de **evolução do preço médio** ao longo do tempo.
- **Projeção:** "no ritmo atual, você chega à meta em ~X meses".
- Provedor de preço secundário (mempool.space / Binance) como fallback.
- Importar CSV de exchanges.
