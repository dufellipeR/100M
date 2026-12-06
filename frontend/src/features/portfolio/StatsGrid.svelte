<script lang="ts">
  import Bitcoin from "@lucide/svelte/icons/bitcoin";
  import HandCoins from "@lucide/svelte/icons/hand-coins";
  import PiggyBank from "@lucide/svelte/icons/piggy-bank";
  import Tag from "@lucide/svelte/icons/tag";
  import TrendingDown from "@lucide/svelte/icons/trending-down";
  import TrendingUp from "@lucide/svelte/icons/trending-up";
  import Wallet from "@lucide/svelte/icons/wallet";
  import type { Summary } from "$bindings/modules/portfolio";
  import { formatBRL, formatBTC, formatPct, formatSats, formatSigned, formatUSD } from "$shared/format/format";
  import StatCard from "./StatCard.svelte";

  let { summary }: { summary: Summary } = $props();

  const s = $derived(summary);
  const pnlTone = $derived(s.pnlBrl == null || s.pnlBrl === 0 ? "default" : s.pnlBrl > 0 ? "gain" : "loss");
  const usdNote = $derived(
    s.pendingRateCount > 0
      ? `${s.pendingRateCount} ${s.pendingRateCount > 1 ? "transações" : "transação"} sem cotação USD: valores em dólar incompletos.`
      : undefined,
  );
  const sold = $derived(s.sellCount > 0);
  const realizedTone = $derived(s.realizedBrl === 0 ? "default" : s.realizedBrl > 0 ? "gain" : "loss");
  const noPrice = $derived(!s.hasPrice ? "Clique em Atualizar para buscar a cotação." : undefined);
  const withPct = (v: string, ppm: number | null) => (ppm != null ? `${v}  (${formatPct(ppm, 2, true)})` : v);
</script>

<!-- 3 cards on top, 2 wider below (3 + 3 once there are sales) -->
<div class="grid grid-cols-6 gap-4 {sold ? '[&>*]:col-span-2' : '[&>*:nth-child(-n+3)]:col-span-2 [&>*:nth-child(n+4)]:col-span-3'}">
  <StatCard index={0} icon={Bitcoin} label="Acumulado" value="{formatBTC(s.totalSats)} BTC" sub="{formatSats(s.totalSats)} sats" tone="btc" />

  <StatCard index={1} icon={Wallet} label="Valor atual" value={formatBRL(s.valueBrl)} sub={formatUSD(s.valueUsd)} note={noPrice} />

  <StatCard
    index={2}
    icon={pnlTone === "loss" ? TrendingDown : TrendingUp}
    label={sold ? (pnlTone === "loss" ? "Perda não realizada" : "Ganho não realizado") : pnlTone === "loss" ? "Perda" : "Ganho"}
    value={formatSigned(s.pnlBrl, "BRL")}
    pct={s.pnlBrlPpm != null ? formatPct(s.pnlBrlPpm, 2, true) : undefined}
    sub={withPct(formatSigned(s.pnlUsd, "USD"), s.pnlUsdPpm)}
    tone={pnlTone}
    note={noPrice ?? (s.pnlUsd == null && s.pendingRateCount > 0 ? usdNote : undefined)}
  />

  <StatCard index={3} icon={Tag} label="Preço médio" value={formatBRL(s.avgPriceBrl)} sub={formatUSD(s.avgPriceUsd)}>
    {#if s.priceBrl != null}
      <span class="tabular mt-2 text-xs text-muted">Cotação atual: <span class="text-text">{formatBRL(s.priceBrl)}</span></span>
    {/if}
  </StatCard>

  <StatCard index={4} icon={PiggyBank} label={sold ? "Custo do saldo" : "Total investido"} value={formatBRL(s.costBrl)} sub={formatUSD(s.costUsd)} note={usdNote} />

  {#if sold}
    <StatCard
      index={5}
      icon={HandCoins}
      label="Lucro realizado"
      value={formatSigned(s.realizedBrl, "BRL")}
      sub={formatSigned(s.realizedUsd, "USD")}
      tone={realizedTone}
      note={s.realizedUsd == null && s.pendingRateCount > 0 ? usdNote : `${s.sellCount} ${s.sellCount > 1 ? "vendas" : "venda"} · ${formatBTC(s.soldSats)} BTC vendidos`}
    />
  {/if}
</div>
