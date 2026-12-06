<script lang="ts">
  import { onMount } from "svelte";
  import { Clipboard } from "@wailsio/runtime";
  import Check from "@lucide/svelte/icons/check";
  import Copy from "@lucide/svelte/icons/copy";
  import RefreshCw from "@lucide/svelte/icons/refresh-cw";
  import { toAppError } from "$shared/api/errors";
  import Button from "$shared/ui/Button.svelte";
  import { toasts } from "$shared/ui/toast.svelte";
  import { settings } from "./store.svelte";

  let busy = $state(false);
  let copied = $state(false);
  let confirmRotate = $state(false);

  const mcp = $derived(settings.mcp);
  /** The command shown on screen hides the token; copying puts the real one. */
  const masked = $derived(mcp?.command.replace(/Bearer [\w-]+/, "Bearer ••••••••") ?? "");

  onMount(() => {
    settings.loadMCP().catch((err) => toasts.push(toAppError(err).message, "error"));
  });

  async function toggle() {
    if (!mcp || busy) return;
    busy = true;
    try {
      await settings.setMCPEnabled(!mcp.enabled);
      if (settings.mcp?.error) toasts.push(`Integração ligada, mas o servidor não iniciou: ${settings.mcp.error}.`, "error", 7000);
    } catch (err) {
      toasts.push(toAppError(err).message, "error");
    } finally {
      busy = false;
    }
  }

  async function copy() {
    if (!mcp?.command) return;
    try {
      await Clipboard.SetText(mcp.command);
      copied = true;
      setTimeout(() => (copied = false), 2000);
    } catch (err) {
      toasts.push(toAppError(err).message, "error");
    }
  }

  async function rotate() {
    busy = true;
    try {
      await settings.rotateMCPToken();
      confirmRotate = false;
      toasts.push("Novo token gerado. Rode o comando de novo no Claude Code.", "success", 6000);
    } catch (err) {
      toasts.push(toAppError(err).message, "error");
    } finally {
      busy = false;
    }
  }
</script>

<h3 class="mb-1 text-sm font-semibold tracking-wide text-btc uppercase">Integração com o Claude</h3>
<p class="mb-3 text-xs text-muted">
  Deixa o Claude Code consultar a carteira e registrar compras e vendas (uma a uma ou importando um extrato) via MCP. Funciona só com o 21M aberto e desbloqueado, e o acesso fica restrito a este computador. Ao ligar, os dados da carteira passam a ir para o Claude quando ele usa as ferramentas.
</p>

{#if mcp}
  <div class="flex items-center justify-between">
    <div class="flex items-center gap-2 text-sm">
      <span class="size-2 rounded-full {mcp.running ? 'bg-gain' : mcp.error ? 'bg-loss' : 'bg-muted/50'}" aria-hidden="true"></span>
      {#if mcp.running}
        Ativo em <span class="tabular text-muted">{mcp.url}</span>
      {:else if mcp.enabled && mcp.error}
        <span class="text-loss">Não iniciou: {mcp.error}</span>
      {:else}
        Desligado
      {/if}
    </div>
    <button
      type="button"
      role="switch"
      aria-checked={mcp.enabled}
      aria-label="Ativar integração com o Claude"
      disabled={busy}
      onclick={toggle}
      class="relative h-6 w-11 shrink-0 rounded-full border transition-colors disabled:opacity-50 {mcp.enabled ? 'border-btc bg-btc' : 'border-border bg-surface-2'}"
    >
      <span class="absolute top-0.5 left-0.5 size-[18px] rounded-full bg-text transition-transform {mcp.enabled ? 'translate-x-5' : ''}"></span>
    </button>
  </div>

  {#if mcp.enabled && mcp.command}
    <p class="mt-4 mb-1.5 text-xs text-muted">Rode uma vez no terminal para registrar o 21M no Claude Code:</p>
    <div class="flex items-stretch gap-2">
      <code class="tabular flex-1 overflow-x-auto rounded-lg border border-border bg-bg px-3 py-2 text-xs whitespace-nowrap">{masked}</code>
      <Button size="sm" class="h-auto" onclick={copy} aria-label="Copiar comando">
        {#if copied}<Check size={14} aria-hidden="true" />Copiado{:else}<Copy size={14} aria-hidden="true" />Copiar{/if}
      </Button>
    </div>
    <div class="mt-3 flex items-center gap-2">
      {#if confirmRotate}
        <span class="text-xs">O token atual para de funcionar. Continuar?</span>
        <Button size="sm" variant="danger" loading={busy} onclick={rotate}>Gerar novo</Button>
        <Button size="sm" variant="ghost" onclick={() => (confirmRotate = false)}>Cancelar</Button>
      {:else}
        <Button size="sm" variant="ghost" onclick={() => (confirmRotate = true)}><RefreshCw size={14} aria-hidden="true" />Gerar novo token</Button>
      {/if}
    </div>
  {/if}
{/if}
