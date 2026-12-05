<script lang="ts">
  import type { Transaction } from "$bindings/modules/portfolio";
  import { formatBRL, formatBTC, formatDate, formatRate, formatSats, formatUSD } from "$shared/format/format";

  interface Props {
    txs: Transaction[];
    onedit: (t: Transaction) => void;
    ondelete: (t: Transaction) => void;
  }
  let { txs, onedit, ondelete }: Props = $props();

  function pricePerBTC(t: Transaction) {
    return t.sats > 0 && t.paid_brl > 0 ? Math.round((t.paid_brl * 100_000_000) / t.sats) : null;
  }
  function usdPaid(t: Transaction) {
    return t.usd_brl_rate ? Math.round((t.paid_brl * 1_000_000) / t.usd_brl_rate) : null;
  }
</script>

<div class="overflow-hidden rounded-2xl border border-border bg-surface">
  <div class="flex items-center justify-between px-5 py-4">
    <h2 class="font-semibold">Aportes</h2>
    <span class="text-xs text-muted">{txs.length} {txs.length === 1 ? "registro" : "registros"}</span>
  </div>
  {#if txs.length === 0}
    <p class="border-t border-border px-5 py-10 text-center text-sm text-muted">
      Nenhum aporte ainda. Clique em <span class="text-btc">+ Aporte</span> para registrar sua primeira compra de sats.
    </p>
  {:else}
    <div class="max-h-[420px] overflow-y-auto border-t border-border">
      <table class="w-full text-sm">
        <thead class="sticky top-0 bg-surface text-xs text-muted uppercase">
          <tr class="[&>th]:px-4 [&>th]:py-2.5 [&>th]:font-medium">
            <th class="text-left">Data</th>
            <th class="text-right">Quantidade</th>
            <th class="text-right">Pago</th>
            <th class="text-right">Preço / BTC</th>
            <th class="text-right">Em dólar</th>
            <th class="text-left">Nota</th>
            <th class="w-20"></th>
          </tr>
        </thead>
        <tbody class="tabular">
          {#each txs as t (t.id)}
            {@const ppb = pricePerBTC(t)}
            {@const usd = usdPaid(t)}
            <tr class="group border-t border-border/60 hover:bg-surface-2/60 [&>td]:px-4 [&>td]:py-2.5">
              <td class="whitespace-nowrap">{formatDate(t.date)}</td>
              <td class="text-right whitespace-nowrap">
                <span class="text-btc">{formatBTC(t.sats)}</span>
                <span class="block text-xs text-muted">{formatSats(t.sats)} sats</span>
              </td>
              <td class="text-right whitespace-nowrap">
                {#if t.paid_brl === 0}<span class="rounded-full bg-gain/15 px-2 py-0.5 text-xs text-gain">grátis</span>{:else}{formatBRL(t.paid_brl)}{/if}
              </td>
              <td class="text-right whitespace-nowrap text-muted">{ppb != null ? formatBRL(ppb) : "—"}</td>
              <td class="text-right whitespace-nowrap">
                {#if t.paid_brl === 0}
                  <span class="text-muted">—</span>
                {:else if usd != null}
                  {formatUSD(usd)}
                  <span class="block text-xs text-muted" title="Cotação {t.rate_source === 'manual' ? 'informada manualmente' : 'CoinGecko'}">
                    R$ {formatRate(t.usd_brl_rate)}{t.rate_source === "manual" ? " · manual" : ""}
                  </span>
                {:else}
                  <button type="button" class="rounded-full bg-warn/15 px-2 py-0.5 text-xs text-warn hover:bg-warn/25" onclick={() => onedit(t)} title="Informe a cotação USD/BRL do dia">
                    pendente
                  </button>
                {/if}
              </td>
              <td class="max-w-48 truncate text-muted" title={t.note}>{t.note || ""}</td>
              <td class="text-right whitespace-nowrap">
                <div class="flex justify-end gap-1 opacity-0 transition-opacity group-focus-within:opacity-100 group-hover:opacity-100">
                  <button type="button" class="rounded-md p-1.5 text-muted hover:bg-surface-2 hover:text-text" onclick={() => onedit(t)} aria-label="Editar">
                    <svg class="size-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M12 20h9M16.5 3.5a2.1 2.1 0 1 1 3 3L7 19l-4 1 1-4Z" /></svg>
                  </button>
                  <button type="button" class="rounded-md p-1.5 text-muted hover:bg-loss/15 hover:text-loss" onclick={() => ondelete(t)} aria-label="Excluir">
                    <svg class="size-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M3 6h18M8 6V4h8v2M19 6l-1 14H6L5 6" /></svg>
                  </button>
                </div>
              </td>
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
  {/if}
</div>
