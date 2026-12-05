<script lang="ts">
  import type { Snippet } from "svelte";
  import X from "@lucide/svelte/icons/x";
  import IconButton from "./IconButton.svelte";

  // Native <dialog> + showModal(): focus moves inside, Tab is trapped,
  // Esc closes, and focus returns to the opener on close.
  interface Props {
    title: string;
    onclose: () => void;
    width?: string;
    children: Snippet;
    footer?: Snippet;
  }
  let { title, onclose, width = "max-w-lg", children, footer }: Props = $props();

  let dialog: HTMLDialogElement;
  const titleId = `dlg-${Math.random().toString(36).slice(2, 8)}`;

  $effect(() => {
    const opener = document.activeElement as HTMLElement | null;
    dialog.showModal();
    return () => {
      if (dialog.open) dialog.close();
      if (opener && document.contains(opener)) opener.focus();
    };
  });

  function oncancel(e: Event) {
    e.preventDefault(); // let the parent decide (it unmounts us)
    onclose();
  }

  function onclick(e: MouseEvent) {
    if (e.target === dialog) onclose(); // click on the backdrop
  }
</script>

<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_noninteractive_element_interactions -->
<dialog
  bind:this={dialog}
  aria-labelledby={titleId}
  class="m-auto w-full {width} max-h-[90vh] overflow-hidden rounded-2xl border border-border bg-surface p-0 text-text shadow-2xl shadow-black/60"
  {oncancel}
  {onclick}
>
  <div class="flex max-h-[90vh] flex-col">
    <header class="flex items-center justify-between border-b border-border px-6 py-4">
      <h2 id={titleId} class="text-base font-semibold">{title}</h2>
      <IconButton label="Fechar" onclick={onclose} class="-mr-2 size-9"><X size={18} aria-hidden="true" /></IconButton>
    </header>
    <div class="overflow-y-auto px-6 py-5">
      {@render children()}
    </div>
    {#if footer}
      <footer class="flex justify-end gap-2 border-t border-border bg-bg/40 px-6 py-4">
        {@render footer()}
      </footer>
    {/if}
  </div>
</dialog>

<style>
  dialog[open] {
    animation: dlg-in 180ms cubic-bezier(0.22, 1, 0.36, 1);
  }
  dialog::backdrop {
    background: rgb(5 8 14 / 0.72);
    backdrop-filter: blur(2px);
    animation: bd-in 180ms ease-out;
  }
  @keyframes dlg-in {
    from { opacity: 0; transform: translateY(8px) scale(0.98); }
  }
  @keyframes bd-in {
    from { opacity: 0; }
  }
</style>
