<script lang="ts">
  import { VaultService } from "$bindings/app/services";
  import { toAppError } from "$shared/api/errors";
  import Button from "$shared/ui/Button.svelte";
  import Field from "$shared/ui/Field.svelte";
  import Modal from "$shared/ui/Modal.svelte";
  import { inputClass } from "$shared/ui/input";

  // Asks for the backup file, then for its password, then imports.
  let { onclose, ondone, replacing }: { onclose: () => void; ondone: () => void; replacing: boolean } = $props();

  let path = $state("");
  let password = $state("");
  let busy = $state(false);
  let error = $state("");

  async function choose() {
    error = "";
    try {
      path = (await VaultService.ChooseImportFile()) ?? "";
    } catch (err) {
      error = toAppError(err).message;
    }
  }

  async function submit(e: SubmitEvent) {
    e.preventDefault();
    if (!path || !password) return;
    busy = true;
    error = "";
    try {
      await VaultService.Import(path, password);
      ondone();
    } catch (err) {
      error = toAppError(err).message;
    } finally {
      busy = false;
    }
  }

  const fileName = $derived(path.split(/[\\/]/).pop());
</script>

<Modal title="Importar backup" {onclose}>
  <form id="import-form" class="flex flex-col gap-4" onsubmit={submit}>
    {#if replacing}
      <p class="rounded-lg border border-warn/40 bg-warn/10 p-3 text-sm">
        O backup vai <strong>substituir</strong> os dados atuais. O cofre atual fica salvo como <code>vault.21m.bak</code>.
      </p>
    {/if}
    <div class="flex items-center gap-3">
      <Button type="button" onclick={choose}>Escolher arquivo…</Button>
      <span class="truncate text-sm text-muted" title={path}>{fileName || "Nenhum arquivo selecionado"}</span>
    </div>
    {#if path}
      <Field label="Senha deste backup" id="imp-pw" hint="A senha que protegia o cofre quando ele foi exportado.">
        <input id="imp-pw" type="password" class={inputClass} bind:value={password} autocomplete="off" />
      </Field>
    {/if}
    {#if error}<p class="text-sm text-loss">{error}</p>{/if}
  </form>
  {#snippet footer()}
    <Button variant="ghost" onclick={onclose}>Cancelar</Button>
    <Button variant="primary" type="submit" form="import-form" loading={busy} disabled={!path || !password}>Importar</Button>
  {/snippet}
</Modal>
