<script lang="ts">
  import type { Component, Snippet } from "svelte";

  interface Props {
    label: string;
    value: string;
    /** shown beside the value in a smaller size; wraps below when it does not fit */
    pct?: string;
    sub?: string;
    icon: Component<{ size?: number; class?: string; "aria-hidden"?: boolean | "true" }>;
    tone?: "default" | "gain" | "loss" | "btc";
    note?: string;
    index?: number;
    children?: Snippet;
  }
  let { label, value, pct, sub, icon: Icon, tone = "default", note, index = 0, children }: Props = $props();

  const tones = { default: "text-text", gain: "text-gain", loss: "text-loss", btc: "text-btc" };
  const iconTones = {
    default: "bg-surface-2 text-muted",
    gain: "bg-gain/10 text-gain",
    loss: "bg-loss/10 text-loss",
    btc: "bg-btc/10 text-btc",
  };
</script>

<div class="rise flex min-w-0 flex-col rounded-2xl border border-border bg-surface p-5" style="--i:{index}">
  <div class="flex items-center gap-2.5">
    <span class="grid size-8 shrink-0 place-items-center rounded-lg {iconTones[tone]}">
      <Icon size={16} aria-hidden="true" />
    </span>
    <span class="text-xs font-medium tracking-wide text-muted uppercase">{label}</span>
  </div>
  <div class="mt-3 flex min-w-0 flex-wrap items-baseline gap-x-2">
    <span class="tabular min-w-0 truncate text-2xl font-semibold tracking-tight {tones[tone]}" title={value}>{value}</span>
    {#if pct}<span class="tabular text-sm font-medium {tones[tone]}">{pct}</span>{/if}
  </div>
  {#if sub}<span class="tabular mt-1 truncate text-sm text-muted" title={sub}>{sub}</span>{/if}
  {#if children}{@render children()}{/if}
  {#if note}<span class="mt-auto pt-3 text-xs leading-snug text-warn">{note}</span>{/if}
</div>
