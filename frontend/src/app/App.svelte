<script lang="ts">
  import { onMount } from "svelte";
  import { VaultService } from "$bindings/app/services";
  import CreateVault from "$features/vault/CreateVault.svelte";
  import ImportVault from "$features/vault/ImportVault.svelte";
  import Unlock from "$features/vault/Unlock.svelte";
  import Toasts from "$shared/ui/Toasts.svelte";
  import Dashboard from "./Dashboard.svelte";

  type Phase = "loading" | "create" | "unlock" | "dashboard";
  let phase = $state<Phase>("loading");
  let importing = $state(false);

  onMount(async () => {
    if (await VaultService.IsUnlocked()) phase = "dashboard";
    else phase = (await VaultService.Exists()) ? "unlock" : "create";
  });

  async function lock() {
    await VaultService.Lock();
    phase = "unlock";
  }
</script>

{#if phase === "create"}
  <CreateVault ondone={() => (phase = "dashboard")} onimport={() => (importing = true)} />
  {#if importing}
    <ImportVault replacing={false} onclose={() => (importing = false)} ondone={() => ((importing = false), (phase = "dashboard"))} />
  {/if}
{:else if phase === "unlock"}
  <Unlock ondone={() => (phase = "dashboard")} />
{:else if phase === "dashboard"}
  <Dashboard onlock={lock} />
{/if}

<Toasts />
