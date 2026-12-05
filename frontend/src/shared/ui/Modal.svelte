<script lang="ts">
  import type { Snippet } from "svelte";
  import { fade, scale } from "svelte/transition";

  interface Props {
    title: string;
    onclose: () => void;
    width?: string;
    children: Snippet;
    footer?: Snippet;
  }
  let { title, onclose, width = "max-w-lg", children, footer }: Props = $props();

  function onkeydown(e: KeyboardEvent) {
    if (e.key === "Escape") onclose();
  }
</script>

<svelte:window {onkeydown} />

<div class="fixed inset-0 z-40 grid place-items-center bg-black/70 p-6 backdrop-blur-sm" transition:fade={{ duration: 120 }}>
  <button type="button" class="absolute inset-0 cursor-default" aria-label="Fechar" onclick={onclose}></button>
  <div
    role="dialog"
    aria-modal="true"
    aria-label={title}
    class="relative flex max-h-[90vh] w-full {width} flex-col rounded-2xl border border-border bg-surface shadow-2xl shadow-black/60"
    transition:scale={{ start: 0.96, duration: 150 }}
  >
    <header class="flex items-center justify-between border-b border-border px-6 py-4">
      <h2 class="text-lg font-semibold">{title}</h2>
      <button type="button" class="rounded-md p-1 text-muted hover:bg-surface-2 hover:text-text" onclick={onclose} aria-label="Fechar">
        <svg class="size-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M6 6l12 12M18 6L6 18" /></svg>
      </button>
    </header>
    <div class="overflow-y-auto px-6 py-5">
      {@render children()}
    </div>
    {#if footer}
      <footer class="flex justify-end gap-2 border-t border-border px-6 py-4">
        {@render footer()}
      </footer>
    {/if}
  </div>
</div>
