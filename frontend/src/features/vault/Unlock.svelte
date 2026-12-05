<script lang="ts">
  import { VaultService } from "$bindings/app/services";
  import { toAppError } from "$shared/api/errors";
  import Button from "$shared/ui/Button.svelte";
  import { inputClass } from "$shared/ui/input";
  import BrandMark from "./BrandMark.svelte";

  let { ondone }: { ondone: () => void } = $props();

  let password = $state("");
  let busy = $state(false);
  let error = $state("");
  let shake = $state(false);

  async function submit(e: SubmitEvent) {
    e.preventDefault();
    if (!password || busy) return;
    busy = true;
    error = "";
    try {
      await VaultService.Unlock(password);
      password = "";
      ondone();
    } catch (err) {
      error = toAppError(err).message;
      shake = true;
      setTimeout(() => (shake = false), 400);
    } finally {
      busy = false;
    }
  }
</script>

<div class="grid min-h-screen place-items-center p-6">
  <form class="w-full max-w-sm rounded-2xl border border-border bg-surface p-8 text-center shadow-2xl shadow-black/50" class:shake onsubmit={submit}>
    <div class="mb-5 flex justify-center"><BrandMark size={72} /></div>
    <h1 class="text-2xl font-bold"><span class="text-btc">21M</span> está bloqueado</h1>
    <p class="mt-1 mb-6 text-sm text-muted">Digite sua senha para abrir o cofre.</p>
    <!-- svelte-ignore a11y_autofocus -->
    <input type="password" class={inputClass} placeholder="Senha" bind:value={password} autocomplete="current-password" autofocus aria-invalid={!!error} aria-label="Senha" />
    {#if error}<p class="mt-2 text-sm text-loss">{error}</p>{/if}
    <Button type="submit" variant="primary" class="mt-4 w-full" loading={busy} disabled={!password}>Desbloquear</Button>
  </form>
</div>

<style>
  .shake {
    animation: shake 0.35s;
  }
  @keyframes shake {
    25% { transform: translateX(-8px); }
    50% { transform: translateX(8px); }
    75% { transform: translateX(-4px); }
  }
</style>
