<script lang="ts">
  import type { Snippet } from "svelte";
  import type { HTMLButtonAttributes } from "svelte/elements";

  interface Props extends HTMLButtonAttributes {
    variant?: "primary" | "secondary" | "ghost" | "danger";
    size?: "sm" | "md";
    loading?: boolean;
    children: Snippet;
  }

  let { variant = "secondary", size = "md", loading = false, disabled, children, class: cls = "", ...rest }: Props = $props();

  const variants = {
    primary: "bg-btc text-black font-semibold hover:bg-[#ffa53a] active:bg-[#e0830f]",
    secondary: "bg-surface-2 text-text border border-border hover:border-[#3a3a48] hover:bg-[#23232e]",
    ghost: "text-muted hover:text-text hover:bg-surface-2",
    danger: "bg-loss/15 text-loss border border-loss/40 hover:bg-loss/25",
  };
  const sizes = { sm: "h-8 px-3 text-sm", md: "h-10 px-4 text-sm" };
</script>

<button
  class="inline-flex items-center justify-center gap-2 rounded-lg transition-colors disabled:cursor-not-allowed disabled:opacity-50 {variants[variant]} {sizes[size]} {cls}"
  disabled={disabled || loading}
  {...rest}
>
  {#if loading}
    <span class="size-4 animate-spin rounded-full border-2 border-current border-t-transparent"></span>
  {/if}
  {@render children()}
</button>
