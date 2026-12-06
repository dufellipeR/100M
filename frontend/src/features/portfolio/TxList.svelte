<script lang="ts">
  import Pencil from "@lucide/svelte/icons/pencil";
  import Trash from "@lucide/svelte/icons/trash";
  import type { Transaction } from "$bindings/modules/portfolio";
  import IconButton from "$shared/ui/IconButton.svelte";
  import { formatBRL, formatBTC, formatDate, formatRate, formatSats, formatUSD } from "$shared/format/format";

  interface Props {
    txs: Transaction[];
    onedit: (t: Transaction) => void;
    ondelete: (t: Transaction) => void;
  }
  let { txs, onedit, ondelete }: Props = $props();

  // same rounding as the Go side (Transaction.Paid)
  function paid(t: Transaction) {
    return Math.round((t.sats * t.price_brl) / 100_000_000);
  }
  function usdPaid(t: Transaction) {
    return t.usd_brl_rate ? Math.round((paid(t) * 1_000_000) / t.usd_brl_rate) : null;
  }
</script>

<section class="rise overflow-hidden rounded-2xl border border-border bg-surface" style="--i:6" aria-labelledby="tx-title">
  <div class="flex items-center justify-between px-5 py-4">
    <h2 id="tx-title" class="text-base font-semibold">Transações</h2>
    <span class="text-xs text-muted">{txs.length} {txs.length === 1 ? "registro" : "registros"}</span>
  </div>
  {#if txs.length === 0}
    <p class="border-t border-border px-5 py-10 text-center text-sm text-muted">
      Nenhuma transação ainda. Clique em <span class="text-btc">+ Aporte</span> para registrar sua primeira compra de sats.
    </p>
  {:else}
    <div class="max-h-[420px] overflow-y-auto border-t border-border">
      <table class="w-full text-sm">
        <thead class="sticky top-0 z-10 bg-surface text-xs tracking-wide text-muted uppercase">
          <tr class="[&>th]:px-5 [&>th]:py-3 [&>th]:font-medium">
            <th class="text-left">Data</th>
            <th class="text-right">Quantidade</th>
            <th class="text-right">Preço do BTC</th>
            <th class="text-right">Total</th>
            <th class="text-right">Em dólar</th>
            <th class="text-left">Nota</th>
            <th class="w-24"><span class="sr-only">Ações</span></th>
          </tr>
        </thead>
        <tbody class="tabular">
          {#each txs as t (t.id)}
            {@const sell = t.kind === "sell"}
            {@const free = t.price_brl === 0 && !sell}
            {@const what = sell ? "venda" : "aporte"}
            {@const usd = usdPaid(t)}
            <tr class="group border-t border-border/70 transition-colors duration-150 hover:bg-surface-2/50 [&>td]:px-5 [&>td]:py-3">
              <td class="whitespace-nowrap">
                {formatDate(t.date)}
                {#if sell}<span class="ml-1.5 rounded-full bg-loss/15 px-2 py-0.5 text-xs text-loss">venda</span>{/if}
              </td>
              <td class="text-right whitespace-nowrap">
                <span class={sell ? "text-loss" : "text-btc"}>{sell ? "−" : ""}{formatBTC(t.sats)}</span>
                <span class="block text-xs text-muted">{formatSats(t.sats)} sats</span>
              </td>
              <td class="text-right whitespace-nowrap text-muted">{free ? "—" : formatBRL(t.price_brl)}</td>
              <td class="text-right whitespace-nowrap">
                {#if free}<span class="rounded-full bg-gain/15 px-2 py-0.5 text-xs text-gain">grátis</span>{:else}{formatBRL(paid(t))}<span class="block text-xs text-muted">{sell ? "recebido" : "pago"}</span>{/if}
              </td>
              <td class="text-right whitespace-nowrap">
                {#if free}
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
                <div class="flex justify-end gap-1 opacity-40 transition-opacity duration-150 group-focus-within:opacity-100 group-hover:opacity-100">
                  <IconButton label="Editar {what} de {formatDate(t.date)}" class="size-8" onclick={() => onedit(t)}><Pencil size={16} aria-hidden="true" /></IconButton>
                  <IconButton label="Excluir {what} de {formatDate(t.date)}" tone="danger" class="size-8" onclick={() => ondelete(t)}><Trash size={16} aria-hidden="true" /></IconButton>
                </div>
              </td>
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
  {/if}
</section>
