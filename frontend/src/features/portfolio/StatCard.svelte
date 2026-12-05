<script lang="ts">
  import type { Snippet } from "svelte";

  interface Props {
    label: string;
    value: string;
    sub?: string;
    tone?: "default" | "gain" | "loss" | "btc";
    note?: string;
    children?: Snippet;
  }
  let { label, value, sub, tone = "default", note, children }: Props = $props();

  const tones = { default: "text-text", gain: "text-gain", loss: "text-loss", btc: "text-btc" };
</script>

<div class="flex min-w-0 flex-col rounded-2xl border border-border bg-surface p-4">
  <span class="text-xs font-medium tracking-wide text-muted uppercase">{label}</span>
  <span class="tabular mt-2 truncate text-xl font-semibold {tones[tone]}" title={value}>{value}</span>
  {#if sub}<span class="tabular mt-0.5 truncate text-sm text-muted" title={sub}>{sub}</span>{/if}
  {#if children}{@render children()}{/if}
  {#if note}<span class="mt-auto pt-2 text-[11px] text-warn/90">{note}</span>{/if}
</div>
