<script lang="ts">
  import { fly } from "svelte/transition";
  import CircleCheck from "@lucide/svelte/icons/circle-check";
  import CircleAlert from "@lucide/svelte/icons/circle-exclamation-point";
  import Info from "@lucide/svelte/icons/info";
  import PartyPopper from "@lucide/svelte/icons/party-popper";
  import { toasts } from "./toast.svelte";

  const styles = {
    info: { box: "border-border bg-surface-2", icon: Info, color: "text-muted" },
    success: { box: "border-gain/40 bg-[#0f2219]", icon: CircleCheck, color: "text-gain" },
    error: { box: "border-loss/50 bg-[#2a1517]", icon: CircleAlert, color: "text-loss" },
    celebrate: { box: "border-btc/60 bg-[#2a1c0b]", icon: PartyPopper, color: "text-btc" },
  };
</script>

<div class="pointer-events-none fixed right-5 bottom-5 z-50 flex w-96 flex-col gap-2" aria-live="polite" role="status">
  {#each toasts.items as t (t.id)}
    {@const s = styles[t.kind]}
    <button
      type="button"
      class="pointer-events-auto flex items-start gap-3 rounded-xl border px-4 py-3 text-left text-sm shadow-xl shadow-black/40 {s.box}"
      transition:fly={{ x: 40, duration: 220 }}
      onclick={() => toasts.dismiss(t.id)}
      title="Fechar"
    >
      <s.icon size={18} class="mt-px shrink-0 {s.color}" aria-hidden="true" />
      <span class="leading-snug">{t.text}</span>
    </button>
  {/each}
</div>
