import { SettingsService } from "$bindings/app/services";
import type { Settings } from "$bindings/modules/settings";

class SettingsStore {
  value = $state<Settings | null>(null);

  async load() {
    this.value = await SettingsService.Get();
  }
  async setGoal(btc: string) {
    this.value = await SettingsService.SetGoal(btc);
  }
  async setInputUnit(u: "btc" | "sats") {
    this.value = await SettingsService.SetInputUnit(u);
  }
  async setProgressView(v: "liquid" | "mosaic") {
    this.value = await SettingsService.SetProgressView(v);
  }
  async setAPIKey(k: string) {
    this.value = await SettingsService.SetAPIKey(k);
  }
  reset() {
    this.value = null;
  }
}

export const settings = new SettingsStore();
