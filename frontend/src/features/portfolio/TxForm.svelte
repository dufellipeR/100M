<script lang="ts">
  import ChevronDown from "@lucide/svelte/icons/chevron-down";
  import type { ChangeResult, Transaction, TxInput } from "$bindings/modules/portfolio";
  import { toAppError } from "$shared/api/errors";
  import { centsToInput, formatBRL, formatBTC, parseAmountInput, parseBRLInput, rateToInput, satsToInput, todayISO } from "$shared/format/format";
  import Button from "$shared/ui/Button.svelte";
  import Field from "$shared/ui/Field.svelte";
  import Modal from "$shared/ui/Modal.svelte";
  import { inputClass } from "$shared/ui/input";
  import { portfolio } from "./store.svelte";

  interface Props {
    editing?: Transaction | null;
    defaultUnit: "btc" | "sats";
    onclose: () => void;
    onsaved: (res: ChangeResult) => void;
  }
  let { editing = null, defaultUnit, onclose, onsaved }: Props = $props();

  const today = todayISO();
  // Initial values are captured once when the form opens.
  const init = (() => {
    const t = editing;
    return {
      kind: (t?.kind === "sell" ? "sell" : "buy") as "buy" | "sell",
      date: t?.date ?? today,
      unit: (t ? "btc" : defaultUnit) as "btc" | "sats",
      amount: t ? satsToInput(t.sats) : "",
      priceBrl: t ? centsToInput(t.price_brl) : "",
      rate: t?.rate_source === "manual" && t.usd_brl_rate != null ? rateToInput(t.usd_brl_rate) : "",
      note: t?.note ?? "",
      pendingRate: t != null && t.usd_brl_rate == null && t.price_brl > 0,
    };
  })();
  let kind = $state(init.kind);
  let date = $state(init.date);
  let unit = $state(init.unit);
  let amount = $state(init.amount);
  let priceBrl = $state(init.priceBrl);
  let rate = $state(init.rate);
  let note = $state(init.note);
  let showAdvanced = $state(init.rate !== "" || init.pendingRate);

  let busy = $state(false);
  let errors = $state<Record<string, string>>({});
  let general = $state("");

  const sell = $derived(kind === "sell");
  const oldDay = $derived(Date.parse(today) - Date.parse(date) > 364 * 86_400_000);

  // live preview of what this contribution cost: amount × purchase price
  const preview = $derived.by(() => {
    const sats = parseAmountInput(amount, unit);
    const price = parseBRLInput(priceBrl || "0");
    if (sats == null || sats <= 0 || price == null) return null;
    return { sats, paid: Math.round((sats * price) / 100_000_000), free: price === 0 && !sell };
  });

  async function submit(e: SubmitEvent) {
    e.preventDefault();
    busy = true;
    errors = {};
    general = "";
    const input: TxInput = { kind, date, amount, unit, priceBrl: sell ? priceBrl : priceBrl || "0", totalBrl: "", rate, note, ref: "" };
    try {
      const res = editing ? await portfolio.update(editing.id, input) : await portfolio.add(input);
      onsaved(res);
    } catch (err) {
      const ae = toAppError(err);
      if (ae.field) errors = { [ae.field]: ae.message };
      else general = ae.message;
    } finally {
      busy = false;
    }
  }
</script>

<Modal title={editing ? (sell ? "Editar venda" : "Editar aporte") : sell ? "Nova venda" : "Novo aporte"} {onclose}>
  <form id="tx-form" class="flex flex-col gap-4" onsubmit={submit}>
    <div class="grid grid-cols-2 rounded-lg border border-border bg-bg p-0.5 text-sm" role="radiogroup" aria-label="Tipo de transação">
      {#each [["buy", "Compra"], ["sell", "Venda"]] as [val, lbl] (val)}
        <button
          type="button"
          role="radio"
          aria-checked={kind === val}
          class="h-9 rounded-md transition-colors duration-150 {kind === val ? (val === 'sell' ? 'bg-loss/20 font-semibold text-loss' : 'bg-btc font-semibold text-on-btc') : 'text-muted hover:text-text'}"
          onclick={() => ((kind = val as "buy" | "sell"), (errors = {}))}>{lbl}</button
        >
      {/each}
    </div>

    <div class="grid grid-cols-2 gap-4">
      <Field label={sell ? "Data da venda" : "Data da compra"} id="tx-date" error={errors.date}>
        <input id="tx-date" type="date" class={inputClass} bind:value={date} max={today} min="2009-01-03" required aria-invalid={!!errors.date} />
      </Field>
      <Field
        label={sell ? "Preço do BTC na venda (R$)" : "Preço do BTC na compra (R$)"}
        id="tx-price"
        error={errors.priceBrl}
        hint={sell ? "Cotação de 1 BTC quando você vendeu." : "Cotação de 1 BTC quando você comprou. Use 0 se recebeu de graça."}
      >
        <input id="tx-price" class="{inputClass} tabular" inputmode="decimal" placeholder="Ex.: 612.345,67" bind:value={priceBrl} aria-invalid={!!errors.priceBrl} autocomplete="off" />
      </Field>
    </div>

    <Field label="Quantidade" id="tx-amount" error={errors.amount ?? errors.unit}>
      <div class="flex gap-2">
        <!-- svelte-ignore a11y_autofocus -->
        <input
          id="tx-amount"
          class="{inputClass} tabular"
          inputmode="decimal"
          placeholder={unit === "btc" ? "0,00100000" : "100000"}
          bind:value={amount}
          required
          autofocus
          aria-invalid={!!errors.amount}
          autocomplete="off"
        />
        <div class="flex shrink-0 rounded-lg border border-border bg-bg p-0.5 text-sm" role="radiogroup" aria-label="Unidade">
          {#each [["btc", "BTC"], ["sats", "sats"]] as [val, lbl] (val)}
            <button
              type="button"
              role="radio"
              aria-checked={unit === val}
              class="rounded-md px-3 transition-colors duration-150 {unit === val ? 'bg-btc text-on-btc font-semibold' : 'text-muted hover:text-text'}"
              onclick={() => (unit = val as "btc" | "sats")}>{lbl}</button
            >
          {/each}
        </div>
      </div>
    </Field>

    {#if preview}
      <div class="tabular flex items-center justify-between rounded-xl border border-btc/25 bg-btc/5 px-4 py-3 text-sm">
        <span class="text-muted">{formatBTC(preview.sats)} BTC</span>
        {#if preview.free}
          <span class="font-medium text-gain">Recebido de graça</span>
        {:else if sell}
          <span>Você recebeu <strong class="text-text">≈ {formatBRL(preview.paid)}</strong></span>
        {:else}
          <span>Você pagou <strong class="text-btc">≈ {formatBRL(preview.paid)}</strong></span>
        {/if}
      </div>
    {/if}

    <Field label="Nota (opcional)" id="tx-note" error={errors.note}>
      <input id="tx-note" class={inputClass} maxlength="280" placeholder="Ex.: DCA mensal, cashback…" bind:value={note} autocomplete="off" />
    </Field>

    <div class="rounded-xl border border-border">
      <button type="button" class="flex w-full items-center justify-between rounded-xl px-4 py-2.5 text-sm text-muted transition-colors hover:text-text" aria-expanded={showAdvanced} onclick={() => (showAdvanced = !showAdvanced)}>
        <span>Cotação USD/BRL do dia</span>
        <ChevronDown size={16} class="transition-transform duration-200 {showAdvanced ? 'rotate-180' : ''}" aria-hidden="true" />
      </button>
      {#if showAdvanced}
        <div class="border-t border-border px-4 pt-3 pb-4">
          <Field
            label="R$ por US$ 1 (opcional)"
            id="tx-rate"
            error={errors.rate}
            hint={oldDay
              ? "Transações com mais de 1 ano não têm cotação automática no plano gratuito. Informe-a para ver valores em dólar."
              : "Deixe vazio para buscar automaticamente na CoinGecko."}
          >
            <input id="tx-rate" class={inputClass} inputmode="decimal" placeholder="5,4321" bind:value={rate} aria-invalid={!!errors.rate} autocomplete="off" />
          </Field>
        </div>
      {/if}
    </div>

    {#if general}<p class="text-sm text-loss">{general}</p>{/if}
  </form>

  {#snippet footer()}
    <Button variant="ghost" onclick={onclose}>Cancelar</Button>
    <Button variant="primary" type="submit" form="tx-form" loading={busy}>{editing ? "Salvar" : sell ? "Registrar venda" : "Adicionar aporte"}</Button>
  {/snippet}
</Modal>
