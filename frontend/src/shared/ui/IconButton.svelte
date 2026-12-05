<script lang="ts">
  import type { Snippet } from "svelte";
  import type { HTMLButtonAttributes } from "svelte/elements";

  // Icon-only button: `label` is required (accessible name + tooltip).
  interface Props extends HTMLButtonAttributes {
    label: string;
    tone?: "default" | "danger";
    children: Snippet;
  }
  let { label, tone = "default", children, class: cls = "", ...rest }: Props = $props();
</script>

<button
  type="button"
  aria-label={label}
  title={label}
  class="grid size-10 place-items-center rounded-lg text-muted transition-colors duration-150 disabled:cursor-not-allowed disabled:opacity-40 {tone === 'danger'
    ? 'hover:bg-loss/15 hover:text-loss'
    : 'hover:bg-surface-2 hover:text-text'} {cls}"
  {...rest}
>
  {@render children()}
</button>
