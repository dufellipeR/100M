<script lang="ts">
  import { onMount } from "svelte";
  import type { ChangeResult, Transaction } from "$bindings/modules/portfolio";
  import AccumulationChart from "$features/chart/AccumulationChart.svelte";
  import StatsGrid from "$features/portfolio/StatsGrid.svelte";
  import TxForm from "$features/portfolio/TxForm.svelte";
  import TxList from "$features/portfolio/TxList.svelte";
  import { portfolio } from "$features/portfolio/store.svelte";
  import PriceStatus from "$features/pricing/PriceStatus.svelte";
  import { pricing } from "$features/pricing/store.svelte";
  import ProgressPanel from "$features/progress/ProgressPanel.svelte";
  import SettingsModal from "$features/settings/SettingsModal.svelte";
  import { settings } from "$features/settings/store.svelte";
  import BrandMark from "$features/vault/BrandMark.svelte";
  import ImportVault from "$features/vault/ImportVault.svelte";
  import VaultSettings from "$features/vault/VaultSettings.svelte";
  import { toAppError } from "$shared/api/errors";
  import { formatBTC, formatDate } from "$shared/format/format";
  import Button from "$shared/ui/Button.svelte";
  import Modal from "$shared/ui/Modal.svelte";
  import { toasts } from "$shared/ui/toast.svelte";

  let { onlock }: { onlock: () => void } = $props();

  let ready = $state(false);
  let txFormOpen = $state(false);
  let editing = $state<Transaction | null>(null);
  let deleting = $state<Transaction | null>(null);
  let settingsOpen = $state(false);
  let importOpen = $state(false);
  let progressPanel: ReturnType<typeof ProgressPanel> | undefined = $state();

  async function loadAll() {
    try {
      await Promise.all([settings.load(), pricing.load(), portfolio.loadAll()]);
      ready = true;
    } catch (err) {
      toasts.push(toAppError(err).message, "error");
    }
  }

  onMount(() => {
    loadAll();
    return () => {
      portfolio.reset();
      pricing.reset();
      settings.reset();
    };
  });

  function openNew() {
    editing = null;
    txFormOpen = true;
  }
  function openEdit(t: Transaction) {
    editing = t;
    txFormOpen = true;
  }

  function onsaved(res: ChangeResult) {
    const wasEditing = editing != null;
    txFormOpen = false;
    editing = null;
    toasts.push(wasEditing ? "Aporte atualizado." : `+${formatBTC(res.transaction.sats)} BTC registrados.`, "success");
    if (res.rateWarning) toasts.push(res.rateWarning, "info", 9000);
    const fresh = res.newMilestones ?? [];
    if (fresh.length) {
      const top = Math.max(...fresh);
      setTimeout(() => {
        progressPanel?.celebrate();
        toasts.push(
          top === 100 ? "🏆 Você atingiu a sua meta! Parabéns, hodler!" : `🎉 Marco atingido: ${top}% da meta!`,
          "celebrate",
          7000,
        );
      }, 500);
    }
  }

  async function confirmDelete() {
    if (!deleting) return;
    try {
      await portfolio.remove(deleting.id);
      toasts.push("Aporte excluído.", "info");
    } catch (err) {
      toasts.push(toAppError(err).message, "error");
    } finally {
      deleting = null;
    }
  }

  async function onrefreshed(gotNewPrice: boolean) {
    await portfolio.reloadSummary();
    const st = pricing.status;
    if (gotNewPrice) toasts.push("Cotação atualizada.", "success", 2500);
    else if (st?.errorKind && st.errorKind !== "cooldown") toasts.push(`Não foi possível atualizar: ${st.errorMessage}.`, "error", 6000);
  }

  async function setView(v: "liquid" | "mosaic") {
    try {
      await settings.setProgressView(v);
    } catch (err) {
      toasts.push(toAppError(err).message, "error");
    }
  }
</script>

<div class="flex min-h-screen flex-col">
  <header class="sticky top-0 z-20 flex items-center justify-between border-b border-border bg-bg/85 px-6 py-3 backdrop-blur">
    <div class="flex items-center gap-3">
      <BrandMark size={32} />
      <span class="text-lg font-bold tracking-tight">21M</span>
    </div>
    <div class="flex items-center gap-2">
      <PriceStatus {onrefreshed} />
      <div class="mx-1 h-6 w-px bg-border"></div>
      <Button variant="primary" onclick={openNew} disabled={!ready}>+ Aporte</Button>
      <button type="button" class="grid size-10 place-items-center rounded-lg text-muted hover:bg-surface-2 hover:text-text" onclick={() => (settingsOpen = true)} aria-label="Configurações" title="Configurações" disabled={!ready}>
        <svg class="size-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="3" /><path d="M19.4 15a1.7 1.7 0 0 0 .3 1.8l.1.1a2 2 0 1 1-2.8 2.8l-.1-.1a1.7 1.7 0 0 0-1.8-.3 1.7 1.7 0 0 0-1 1.5V21a2 2 0 1 1-4 0v-.1a1.7 1.7 0 0 0-1.1-1.5 1.7 1.7 0 0 0-1.8.3l-.1.1a2 2 0 1 1-2.8-2.8l.1-.1a1.7 1.7 0 0 0 .3-1.8 1.7 1.7 0 0 0-1.5-1H3a2 2 0 1 1 0-4h.1a1.7 1.7 0 0 0 1.5-1.1 1.7 1.7 0 0 0-.3-1.8l-.1-.1a2 2 0 1 1 2.8-2.8l.1.1a1.7 1.7 0 0 0 1.8.3H9a1.7 1.7 0 0 0 1-1.5V3a2 2 0 1 1 4 0v.1a1.7 1.7 0 0 0 1 1.5 1.7 1.7 0 0 0 1.8-.3l.1-.1a2 2 0 1 1 2.8 2.8l-.1.1a1.7 1.7 0 0 0-.3 1.8V9a1.7 1.7 0 0 0 1.5 1H21a2 2 0 1 1 0 4h-.1a1.7 1.7 0 0 0-1.5 1Z" /></svg>
      </button>
      <button type="button" class="grid size-10 place-items-center rounded-lg text-muted hover:bg-surface-2 hover:text-text" onclick={onlock} aria-label="Bloquear" title="Bloquear">
        <svg class="size-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><rect x="4" y="11" width="16" height="10" rx="2" /><path d="M8 11V7a4 4 0 0 1 8 0v4" /></svg>
      </button>
    </div>
  </header>

  {#if ready && portfolio.summary && settings.value}
    <main class="mx-auto grid w-full max-w-[1500px] grid-cols-[minmax(470px,520px)_1fr] gap-4 p-6">
      <div class="row-span-2">
        <ProgressPanel bind:this={progressPanel} summary={portfolio.summary} view={settings.value.progressView as "liquid" | "mosaic"} onviewchange={setView} />
      </div>
      <StatsGrid summary={portfolio.summary} />
      <AccumulationChart timeline={portfolio.timeline} goalSats={portfolio.summary.goalSats} milestones={(portfolio.summary.milestones ?? []).map((m) => m.percent)} />
      <div class="col-span-2">
        <TxList txs={portfolio.txs} onedit={openEdit} ondelete={(t) => (deleting = t)} />
      </div>
    </main>
  {:else}
    <div class="grid flex-1 place-items-center text-muted">
      <span class="size-8 animate-spin rounded-full border-2 border-btc border-t-transparent"></span>
    </div>
  {/if}
</div>

{#if txFormOpen && settings.value}
  <TxForm {editing} defaultUnit={settings.value.inputUnit as "btc" | "sats"} onclose={() => ((txFormOpen = false), (editing = null))} {onsaved} />
{/if}

{#if deleting}
  <Modal title="Excluir aporte?" onclose={() => (deleting = null)}>
    <p class="text-sm">
      O aporte de <strong class="text-btc">{formatBTC(deleting.sats)} BTC</strong> em {formatDate(deleting.date)} será removido. Essa ação não pode ser desfeita.
    </p>
    {#snippet footer()}
      <Button variant="ghost" onclick={() => (deleting = null)}>Cancelar</Button>
      <Button variant="danger" onclick={confirmDelete}>Excluir</Button>
    {/snippet}
  </Modal>
{/if}

{#if settingsOpen}
  <SettingsModal onclose={() => (settingsOpen = false)} ongoalchanged={() => portfolio.loadAll()}>
    {#snippet security()}
      <VaultSettings onimport={() => ((settingsOpen = false), (importOpen = true))} />
    {/snippet}
  </SettingsModal>
{/if}

{#if importOpen}
  <ImportVault
    replacing={true}
    onclose={() => (importOpen = false)}
    ondone={async () => {
      importOpen = false;
      ready = false;
      await loadAll();
      toasts.push("Backup importado com sucesso.", "success");
    }}
  />
{/if}
