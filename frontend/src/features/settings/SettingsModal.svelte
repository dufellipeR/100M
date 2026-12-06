<script lang="ts">
  import type { Snippet } from "svelte";
  import { toAppError } from "$shared/api/errors";
  import { formatBTCShort } from "$shared/format/format";
  import Button from "$shared/ui/Button.svelte";
  import Field from "$shared/ui/Field.svelte";
  import Modal from "$shared/ui/Modal.svelte";
  import { inputClass } from "$shared/ui/input";
  import { toasts } from "$shared/ui/toast.svelte";
  import McpSettings from "./McpSettings.svelte";
  import { settings } from "./store.svelte";

  interface Props {
    onclose: () => void;
    ongoalchanged: () => void;
    security: Snippet;
  }
  let { onclose, ongoalchanged, security }: Props = $props();

  const s = $derived(settings.value!);
  let goal = $state(formatBTCShort(settings.value!.goalSats));
  let apiKey = $state(settings.value!.coingeckoApiKey);
  let goalError = $state("");
  let keyError = $state("");
  let savingGoal = $state(false);
  let savingKey = $state(false);

  const presets = ["0,1", "0,5", "1", "2"];

  async function saveGoal(e?: SubmitEvent) {
    e?.preventDefault();
    savingGoal = true;
    goalError = "";
    try {
      await settings.setGoal(goal);
      goal = formatBTCShort(settings.value!.goalSats);
      toasts.push(`Meta atualizada para ${goal} BTC.`, "success");
      ongoalchanged();
    } catch (err) {
      goalError = toAppError(err).message;
    } finally {
      savingGoal = false;
    }
  }

  async function saveKey(e?: SubmitEvent) {
    e?.preventDefault();
    savingKey = true;
    keyError = "";
    try {
      await settings.setAPIKey(apiKey);
      toasts.push(apiKey ? "Chave da CoinGecko salva." : "Chave da CoinGecko removida.", "success");
    } catch (err) {
      keyError = toAppError(err).message;
    } finally {
      savingKey = false;
    }
  }

  async function setUnit(u: "btc" | "sats") {
    try {
      await settings.setInputUnit(u);
    } catch (err) {
      toasts.push(toAppError(err).message, "error");
    }
  }
</script>

<Modal title="Configurações" {onclose} width="max-w-2xl">
  <div class="flex flex-col divide-y divide-border">
    <section class="pb-6">
      <h3 class="mb-3 text-sm font-semibold tracking-wide text-btc uppercase">Meta</h3>
      <form class="flex items-end gap-2" onsubmit={saveGoal}>
        <div class="flex-1">
          <Field label="Quantidade alvo (BTC)" id="goal" error={goalError} hint="Os marcos já atingidos com a nova meta não são comemorados de novo.">
            <input id="goal" class="{inputClass} tabular" inputmode="decimal" bind:value={goal} aria-invalid={!!goalError} />
          </Field>
        </div>
        <Button type="submit" variant="primary" loading={savingGoal} class="mb-[22px]">Salvar</Button>
      </form>
      <div class="mt-2 flex gap-2">
        {#each presets as p (p)}
          <button type="button" class="rounded-full border border-border px-3 py-1 text-xs text-muted hover:border-btc/60 hover:text-btc" onclick={() => (goal = p)}>
            {p} BTC
          </button>
        {/each}
      </div>
    </section>

    <section class="py-6">
      <h3 class="mb-3 text-sm font-semibold tracking-wide text-btc uppercase">Preferências</h3>
      <div class="flex items-center justify-between">
        <span class="text-sm">Unidade padrão ao registrar aportes</span>
        <div class="flex rounded-lg border border-border bg-bg p-0.5 text-sm">
          {#each [["btc", "BTC"], ["sats", "sats"]] as [v, label] (v)}
            <button
              type="button"
              class="rounded-md px-3 py-1 transition-colors {s.inputUnit === v ? 'bg-btc font-semibold text-on-btc' : 'text-muted hover:text-text'}"
              onclick={() => setUnit(v as "btc" | "sats")}>{label}</button
            >
          {/each}
        </div>
      </div>
    </section>

    <section class="py-6">
      <h3 class="mb-1 text-sm font-semibold tracking-wide text-btc uppercase">CoinGecko</h3>
      <p class="mb-3 text-xs text-muted">
        Opcional. O app funciona com a API pública. Se ela começar a recusar requisições, crie uma chave <em>Demo</em> gratuita na CoinGecko e cole aqui. A chave fica guardada no cofre criptografado.
      </p>
      <form class="flex items-end gap-2" onsubmit={saveKey}>
        <div class="flex-1">
          <Field label="Chave Demo API" id="cg-key" error={keyError}>
            <input id="cg-key" type="password" class={inputClass} placeholder="CG-…" bind:value={apiKey} autocomplete="off" aria-invalid={!!keyError} />
          </Field>
        </div>
        <Button type="submit" loading={savingKey} class={keyError ? "mb-[22px]" : ""}>Salvar</Button>
      </form>
    </section>

    <section class="py-6">
      <McpSettings />
    </section>

    <section class="pt-6">
      {@render security()}
    </section>
  </div>
</Modal>
