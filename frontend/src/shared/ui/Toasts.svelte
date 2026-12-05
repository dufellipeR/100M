<script lang="ts">
  import { fly } from "svelte/transition";
  import { toasts } from "./toast.svelte";

  const styles = {
    info: "border-border bg-surface-2",
    success: "border-gain/40 bg-gain/10",
    error: "border-loss/50 bg-loss/10",
    celebrate: "border-btc/60 bg-btc/15",
  };
</script>

<div class="pointer-events-none fixed right-5 bottom-5 z-50 flex w-96 flex-col gap-2" aria-live="polite">
  {#each toasts.items as t (t.id)}
    <button
      type="button"
      class="pointer-events-auto rounded-xl border px-4 py-3 text-left text-sm shadow-xl shadow-black/40 backdrop-blur {styles[t.kind]}"
      transition:fly={{ x: 40, duration: 200 }}
      onclick={() => toasts.dismiss(t.id)}
    >
      {t.text}
    </button>
  {/each}
</div>
