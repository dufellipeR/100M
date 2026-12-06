<script lang="ts">
  import { onMount } from "svelte";
  import { Events } from "@wailsio/runtime";
  import { PortfolioChanged } from "../../bindings/events";
  import Lock from "@lucide/svelte/icons/lock";
  import Plus from "@lucide/svelte/icons/plus";
  import Settings from "@lucide/svelte/icons/settings";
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
  import { formatBTC, formatBTCShort, formatDate } from "$shared/format/format";
  import Button from "$shared/ui/Button.svelte";
  import IconButton from "$shared/ui/IconButton.svelte";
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
      return;
    }
    autoRefreshPrice(); // RF-06.1: fresh quote on open
  }

  /** Silent refresh (on open / after a new contribution): the status badge
   *  shows the outcome; toasts are reserved for the manual button. A refresh
   *  inside the cooldown is skipped by the backend. */
  async function autoRefreshPrice() {
    try {
      if (await pricing.refresh()) await portfolio.reloadSummary();
    } catch {
      /* storage errors surface on the next explicit action */
    }
  }

  onMount(() => {
    loadAll();
    // RF-08.6: a contribution registered by Claude (MCP) shows up right away
    const off = Events.On(PortfolioChanged, async (ev) => {
      if (!ready) return;
      try {
        await portfolio.loadAll();
      } catch {
        return;
      }
      const n = ev.data.count;
      afterAdd(ev.data.result, n > 1 ? `${n} transações importadas pelo Claude` : "Registrado pelo Claude", n > 1);
    });
    return () => {
      off();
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
    if (wasEditing) {
      toasts.push(res.transaction.kind === "sell" ? "Venda atualizada." : "Aporte atualizado.", "success");
      if (res.rateWarning) toasts.push(res.rateWarning, "info", 9000);
      celebrate(res);
    } else {
      afterAdd(res, "");
    }
  }

  /** Same follow-up for a new buy/sale, from the form or from Claude. */
  function afterAdd(res: ChangeResult, origin: string, batch = false) {
    const tx = res.transaction;
    const added = tx.kind === "sell" ? `−${formatBTC(tx.sats)} BTC vendidos.` : `+${formatBTC(tx.sats)} BTC registrados.`;
    toasts.push(batch ? `${origin}.` : origin ? `${origin}: ${added}` : added, "success", origin ? 6000 : 4500);
    if (res.rateWarning) toasts.push(res.rateWarning, "info", 9000);
    autoRefreshPrice(); // RF-06.1: fresh quote after a new contribution
    celebrate(res);
  }

  function celebrate(res: ChangeResult) {
    const fresh = res.newMilestones ?? [];
    if (fresh.length) {
      const top = Math.max(...fresh);
      setTimeout(() => {
        progressPanel?.celebrate();
        toasts.push(
          top === 100 ? "Você atingiu a sua meta! Parabéns, hodler!" : `Marco atingido: ${top}% da meta!`,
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
      toasts.push(deleting.kind === "sell" ? "Venda excluída." : "Aporte excluído.", "info");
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
  <header class="sticky top-0 z-20 flex items-center justify-between border-b border-border bg-bg/90 px-6 py-3 backdrop-blur">
    <div class="flex items-center gap-3">
      <BrandMark size={30} />
      <div class="leading-tight">
        <span class="block text-base font-bold tracking-tight">21M</span>
        <span class="block text-xs text-muted">Rumo a {settings.value ? formatBTCShort(settings.value.goalSats) : "1"} BTC</span>
      </div>
    </div>
    <div class="flex items-center gap-2">
      <PriceStatus {onrefreshed} />
      <div class="mx-1 h-6 w-px bg-border"></div>
      <Button variant="primary" onclick={openNew} disabled={!ready}><Plus size={16} strokeWidth={2.5} aria-hidden="true" />Aporte</Button>
      <IconButton label="Configurações" onclick={() => (settingsOpen = true)} disabled={!ready}><Settings size={20} aria-hidden="true" /></IconButton>
      <IconButton label="Bloquear" onclick={onlock}><Lock size={20} aria-hidden="true" /></IconButton>
    </div>
  </header>

  {#if ready && portfolio.summary && settings.value}
    <main class="mx-auto grid w-full max-w-[1520px] grid-cols-1 gap-4 p-6 xl:grid-cols-[minmax(440px,500px)_1fr]">
      <div class="xl:row-span-2">
        <ProgressPanel bind:this={progressPanel} summary={portfolio.summary} timeline={portfolio.timeline} view={settings.value.progressView as "liquid" | "mosaic"} onviewchange={setView} />
      </div>
      <StatsGrid summary={portfolio.summary} />
      <AccumulationChart timeline={portfolio.timeline} goalSats={portfolio.summary.goalSats} milestones={(portfolio.summary.milestones ?? []).map((m) => m.percent)} />
      <div class="xl:col-span-2">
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
  <Modal title={deleting.kind === "sell" ? "Excluir venda?" : "Excluir aporte?"} onclose={() => (deleting = null)}>
    <p class="text-sm">
      {deleting.kind === "sell" ? "A venda" : "O aporte"} de <strong class="text-btc">{formatBTC(deleting.sats)} BTC</strong> em {formatDate(deleting.date)} será removido. Essa ação não pode ser desfeita.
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
