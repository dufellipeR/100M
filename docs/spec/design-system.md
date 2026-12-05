# 21M — Design System

> Gerado com a skill **ui-ux-pro-max** (v2.15) em 2026-12-05 e revisado à mão.
> Os resultados da skill que não se encaixam num app desktop de Bitcoin foram descartados (ver §7).

## 1. Direção
- **Estilo:** Minimalism & Swiss, aplicado a dashboard. Grid claro, hierarquia por tamanho e peso, sem ornamento. A moeda é o único elemento "expressivo".
- **Tema:** só escuro. Superfícies slate em tons próximos, sem preto puro e sem branco puro.
- **Densidade:** média (6–7/10). Ritmo de espaçamento de 4/8 px: gaps de 16 px e padding de cards de 20 px.
- **Movimento:** padrão (5/10). Entrada escalonada dos cards (300–450 ms), transições de hover de 150–200 ms. Tudo desligado com `prefers-reduced-motion`.

## 2. Cores (tokens semânticos — `frontend/src/app.css`)
| Token | Valor | Uso |
|---|---|---|
| `bg` | `#0A0E17` | fundo da janela |
| `surface` | `#121826` | cards, modais |
| `surface-2` | `#1A2233` | hover, controles, inputs ativos |
| `border` | `#273246` | bordas e divisores |
| `text` | `#F1F5F9` | texto principal |
| `muted` | `#94A3B8` | texto secundário (≥ 4,5:1 sobre `surface`) |
| `btc` | `#F7931A` | marca, primário, progresso, foco |
| `on-btc` | `#0F172A` | texto sobre laranja |
| `gain` | `#22C55E` | ganho (sempre com sinal + ícone) |
| `loss` | `#F87171` | perda (mais claro que o `#EF4444` para dar contraste no escuro) |
| `warn` | `#FBBF24` | avisos, estado "desatualizado" |

Canvas, SVG e ECharts não leem classes Tailwind. Por isso usam `shared/ui/tokens.ts`, nunca hex soltos no componente.

## 3. Tipografia
- **Inter Variable** (empacotada localmente via `@fontsource-variable/inter`; o app funciona offline).
- Números sempre com `font-variant-numeric: tabular-nums` (regra `number-tabular`).
- Escala: 12 (rótulos, mínimo absoluto) · 14 (corpo) · 16 · 20 · 24 (valores dos cards) · 44 (percentual principal).
- Rótulos de card: 12 px, caixa alta, `tracking-wide`, `muted`.

## 4. Ícones
- **Lucide** (`@lucide/svelte`), stroke 2, tamanhos `16` (inline) e `20` (botões de ícone).
- Nada de emoji como ícone, nem em toasts.
- Ícones decorativos ao lado de texto ficam com `aria-hidden`. Botões só com ícone levam `aria-label`.

## 5. Interação e acessibilidade
- Foco visível em todo controle: `focus-visible:ring-2 ring-btc/60`.
- `cursor: pointer` em tudo que é clicável (o Tailwind v4 não aplica isso por padrão).
- Modais usam o `<dialog>` nativo com `showModal()`: o foco entra no modal, o Tab fica preso, o Esc fecha e o foco volta para quem abriu.
- Ganho/perda nunca se comunica só por cor: tem sinal (+/−) e ícone de tendência.
- Erros de formulário aparecem junto do campo. Rótulos sempre visíveis (placeholder não substitui rótulo).
- Texto truncado sempre tem o conteúdo completo no `title`.

## 6. Componentes-chave
- **Moeda (líquido):** o clip-path da onda usa só `<path>` (um `<g>` dentro de `clipPath` é inválido em SVG e o WebKit ignora). A posição vertical vai no próprio `d`.
- **Gráfico:** área em degraus começando em zero no dia anterior ao primeiro aporte, para que um único dia também apareça como degrau. Tem um resumo em texto para leitores de tela.
- **Cards:** ícone + rótulo, valor grande, linha secundária. O card de ganho/perda mostra o ícone de tendência.
- **Layout:** duas colunas a partir de 1200 px. Abaixo disso, uma coluna (progresso em cima).

## 7. Descartado da saída da skill (e por quê)
- *Padrão "Product Demo + Features"*: é de landing page, não se aplica a um app.
- *Glassmorphism*: o blur sobre fundo escuro piora o contraste e o desempenho no WebKitGTK.
- *Cores azul/roxo*: brigam com a identidade laranja do Bitcoin.
- *Caveat/Quicksand e Orbitron/JetBrains Mono*: são manuscritas e cyberpunk, e não combinam com dados financeiros.
- *Checklist "responsivo 375 px"*: a janela tem largura mínima de 1000 px.
