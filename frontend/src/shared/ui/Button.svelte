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
    primary: "bg-btc text-on-btc font-semibold hover:bg-btc-hover shadow-[0_0_0_1px_rgba(247,147,26,0.4),0_6px_20px_-6px_rgba(247,147,26,0.55)]",
    secondary: "bg-surface-2 text-text border border-border hover:border-[#33405a] hover:bg-[#202a3d]",
    ghost: "text-muted hover:text-text hover:bg-surface-2",
    danger: "bg-loss/10 text-loss border border-loss/40 hover:bg-loss/20",
  };
  const sizes = { sm: "h-8 px-3 text-xs", md: "h-10 px-4 text-sm" };
</script>

<button
  class="inline-flex items-center justify-center gap-2 rounded-lg font-medium transition-[background-color,border-color,color,box-shadow] duration-150 disabled:cursor-not-allowed disabled:opacity-50 {variants[variant]} {sizes[size]} {cls}"
  disabled={disabled || loading}
  aria-busy={loading}
  {...rest}
>
  {#if loading}
    <span class="size-4 animate-spin rounded-full border-2 border-current border-t-transparent" aria-hidden="true"></span>
  {/if}
  {@render children()}
</button>
