<script lang="ts">
  import { VaultService } from "$bindings/app/services";
  import { toAppError } from "$shared/api/errors";
  import Button from "$shared/ui/Button.svelte";
  import Field from "$shared/ui/Field.svelte";
  import { inputClass } from "$shared/ui/input";
  import { toasts } from "$shared/ui/toast.svelte";

  let { onimport }: { onimport: () => void } = $props();

  let current = $state("");
  let next = $state("");
  let confirm = $state("");
  let busy = $state(false);
  let error = $state("");
  let exporting = $state(false);

  const mismatch = $derived(confirm.length > 0 && confirm !== next);
  const canSubmit = $derived(current.length > 0 && [...next].length >= 8 && next === confirm && !busy);

  async function change(e: SubmitEvent) {
    e.preventDefault();
    if (!canSubmit) return;
    busy = true;
    error = "";
    try {
      await VaultService.ChangePassword(current, next);
      current = next = confirm = "";
      toasts.push("Senha alterada. Use a nova senha da próxima vez.", "success");
    } catch (err) {
      error = toAppError(err).message;
    } finally {
      busy = false;
    }
  }

  async function exportVault() {
    exporting = true;
    try {
      const path = await VaultService.Export();
      if (path) toasts.push(`Backup salvo em ${path}`, "success", 7000);
    } catch (err) {
      toasts.push(toAppError(err).message, "error");
    } finally {
      exporting = false;
    }
  }
</script>

<h3 class="mb-3 text-sm font-semibold tracking-wide text-btc uppercase">Segurança e backup</h3>

<form class="grid grid-cols-3 items-start gap-3" onsubmit={change}>
  <Field label="Senha atual" id="pw-cur">
    <input id="pw-cur" type="password" class={inputClass} bind:value={current} autocomplete="current-password" />
  </Field>
  <Field label="Nova senha" id="pw-new" error={next.length > 0 && [...next].length < 8 ? "Mínimo 8 caracteres." : ""}>
    <input id="pw-new" type="password" class={inputClass} bind:value={next} autocomplete="new-password" />
  </Field>
  <Field label="Confirmar" id="pw-conf" error={mismatch ? "Não confere." : ""}>
    <input id="pw-conf" type="password" class={inputClass} bind:value={confirm} autocomplete="new-password" />
  </Field>
  <div class="col-span-3 flex items-center justify-between">
    <span class="text-sm text-loss">{error}</span>
    <Button type="submit" disabled={!canSubmit} loading={busy}>Trocar senha</Button>
  </div>
</form>

<div class="mt-5 flex items-center justify-between gap-4 rounded-xl border border-border bg-bg/50 p-4">
  <p class="text-xs text-muted">
    O backup é o próprio arquivo do cofre, <strong>continua criptografado</strong> e só abre com a senha atual. Guarde-o em um pendrive ou na nuvem.
  </p>
  <div class="flex shrink-0 gap-2">
    <Button onclick={exportVault} loading={exporting}>Exportar</Button>
    <Button variant="ghost" onclick={onimport}>Importar…</Button>
  </div>
</div>
