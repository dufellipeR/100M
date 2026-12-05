<script lang="ts">
  import { VaultService } from "$bindings/app/services";
  import { toAppError } from "$shared/api/errors";
  import Button from "$shared/ui/Button.svelte";
  import Field from "$shared/ui/Field.svelte";
  import { inputClass } from "$shared/ui/input";
  import BrandMark from "./BrandMark.svelte";

  let { ondone, onimport }: { ondone: () => void; onimport: () => void } = $props();

  let password = $state("");
  let confirm = $state("");
  let understood = $state(false);
  let busy = $state(false);
  let error = $state("");

  const tooShort = $derived(password.length > 0 && [...password].length < 8);
  const mismatch = $derived(confirm.length > 0 && confirm !== password);
  const canSubmit = $derived([...password].length >= 8 && confirm === password && understood && !busy);

  async function submit(e: SubmitEvent) {
    e.preventDefault();
    if (!canSubmit) return;
    busy = true;
    error = "";
    try {
      await VaultService.Create(password);
      password = confirm = "";
      ondone();
    } catch (err) {
      error = toAppError(err).message;
    } finally {
      busy = false;
    }
  }
</script>

<div class="grid min-h-screen place-items-center p-6">
  <form class="w-full max-w-md rounded-2xl border border-border bg-surface p-8 shadow-2xl shadow-black/50" onsubmit={submit}>
    <div class="mb-6 flex items-center gap-4">
      <BrandMark />
      <div>
        <h1 class="text-2xl font-bold">Bem-vindo ao <span class="text-btc">21M</span></h1>
        <p class="text-sm text-muted">Crie a senha que protege seus dados.</p>
      </div>
    </div>

    <div class="flex flex-col gap-4">
      <Field label="Senha" id="pw" error={tooShort ? "Use pelo menos 8 caracteres." : ""}>
        <!-- svelte-ignore a11y_autofocus -->
        <input id="pw" type="password" class={inputClass} bind:value={password} autocomplete="new-password" autofocus aria-invalid={tooShort} />
      </Field>
      <Field label="Confirme a senha" id="pw2" error={mismatch ? "As senhas não conferem." : ""}>
        <input id="pw2" type="password" class={inputClass} bind:value={confirm} autocomplete="new-password" aria-invalid={mismatch} />
      </Field>

      <div class="rounded-xl border border-loss/40 bg-loss/10 p-4 text-sm">
        <p class="font-semibold text-loss">Não existe recuperação de senha.</p>
        <p class="mt-1 text-text/80">
          Seus dados ficam criptografados neste computador. Se você esquecer a senha, ninguém, nem mesmo o 21M, consegue recuperá-los.
        </p>
        <label class="mt-3 flex cursor-pointer items-center gap-2 text-text">
          <input type="checkbox" class="size-4 accent-btc" bind:checked={understood} />
          Entendi e vou guardar minha senha.
        </label>
      </div>

      {#if error}<p class="text-sm text-loss">{error}</p>{/if}

      <Button type="submit" variant="primary" disabled={!canSubmit} loading={busy}>Criar cofre</Button>
      <button type="button" class="text-sm text-muted underline-offset-4 hover:text-text hover:underline" onclick={onimport}>
        Já tenho um backup: importar arquivo .21m
      </button>
    </div>
  </form>
</div>
