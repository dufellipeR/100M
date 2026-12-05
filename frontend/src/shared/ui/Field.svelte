<script lang="ts">
  import type { Snippet } from "svelte";

  interface Props {
    label: string;
    id: string;
    hint?: string;
    error?: string;
    children: Snippet;
  }
  let { label, id, hint, error, children }: Props = $props();
</script>

<div class="flex flex-col gap-1.5">
  <label for={id} class="text-sm font-medium text-text/90">{label}</label>
  {@render children()}
  {#if error}
    <p class="text-xs text-loss">{error}</p>
  {:else if hint}
    <p class="text-xs text-muted">{hint}</p>
  {/if}
</div>
