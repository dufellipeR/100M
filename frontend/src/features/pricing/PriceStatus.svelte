<script lang="ts">
  import { formatDateTime } from "$shared/format/format";
  import { pricing } from "./store.svelte";

  let { onrefreshed }: { onrefreshed: (gotNewPrice: boolean) => void } = $props();

  let now = $state(Date.now());
  $effect(() => {
    const t = setInterval(() => (now = Date.now()), 1000);
    return () => clearInterval(t);
  });

  const st = $derived(pricing.status);
  const waitSecs = $derived.by(() => {
    const next = st?.nextRefreshAt ? Date.parse(st.nextRefreshAt) : 0;
    return Math.max(0, Math.ceil((next - now) / 1000));
  });

  const view = $derived.by(() => {
    switch (st?.state) {
      case "ok":
        return { dot: "bg-gain", label: "Preço atualizado", ring: "border-gain/30" };
      case "stale":
        return { dot: "bg-warn", label: "Preço desatualizado", ring: "border-warn/40" };
      default:
        return { dot: "bg-loss", label: "Preço indisponível", ring: "border-loss/40" };
    }
  });

  const detail = $derived.by(() => {
    if (!st) return "";
    const lines: string[] = [];
    if (st.snapshot) lines.push(`Última cotação: ${formatDateTime(st.snapshot.fetched_at)}`);
    else lines.push("Nenhuma cotação obtida ainda. Clique em Atualizar.");
    if (st.errorKind && st.errorKind !== "cooldown") lines.push(`Última tentativa falhou: ${st.errorMessage}`);
    if (st.state === "stale" && !st.errorKind) lines.push("A cotação tem mais de 24 horas.");
    lines.push("Fonte: CoinGecko");
    return lines.join("\n");
  });

  function fmtWait(s: number) {
    return s >= 60 ? `${Math.floor(s / 60)}min ${String(s % 60).padStart(2, "0")}s` : `${s}s`;
  }

  async function refresh() {
    const ok = await pricing.refresh();
    onrefreshed(ok);
  }
</script>

<div class="flex items-center gap-2">
  <div class="group relative">
    <div class="flex h-9 items-center gap-2 rounded-full border bg-surface px-3 text-xs {view.ring}" role="status">
      <span class="relative flex size-2.5">
        {#if st?.state !== "ok"}<span class="absolute inline-flex size-full animate-ping rounded-full opacity-60 {view.dot}"></span>{/if}
        <span class="relative inline-flex size-2.5 rounded-full {view.dot}"></span>
      </span>
      <span class="font-medium">{view.label}</span>
      {#if st?.snapshot}
        <span class="text-muted">· {formatDateTime(st.snapshot.fetched_at)}</span>
      {/if}
    </div>
    <div
      class="pointer-events-none absolute top-11 right-0 z-30 w-80 rounded-xl border border-border bg-surface-2 p-3 text-xs leading-relaxed whitespace-pre-line text-text/90 opacity-0 shadow-xl transition-opacity group-hover:opacity-100"
    >
      {detail}
    </div>
  </div>

  <button
    type="button"
    class="inline-flex h-9 items-center gap-2 rounded-full border border-border bg-surface px-3 text-xs font-medium transition-colors hover:border-btc/60 hover:text-btc disabled:cursor-not-allowed disabled:opacity-50 disabled:hover:border-border disabled:hover:text-text"
    disabled={pricing.refreshing || waitSecs > 0}
    onclick={refresh}
    title={waitSecs > 0 ? "Aguarde para atualizar novamente" : "Buscar cotação na CoinGecko"}
  >
    <svg class="size-3.5" class:animate-spin={pricing.refreshing} viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round">
      <path d="M21 12a9 9 0 1 1-2.64-6.36M21 4v5h-5" />
    </svg>
    {#if pricing.refreshing}Atualizando…{:else if waitSecs > 0}Aguarde {fmtWait(waitSecs)}{:else}Atualizar{/if}
  </button>
</div>
