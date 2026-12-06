import { SettingsService, type MCPStatus } from "$bindings/app/services";
import type { Settings } from "$bindings/modules/settings";

class SettingsStore {
  value = $state<Settings | null>(null);
  mcp = $state<MCPStatus | null>(null);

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
  async loadMCP() {
    this.mcp = await SettingsService.MCPStatus();
  }
  async setMCPEnabled(on: boolean) {
    this.mcp = await SettingsService.SetMCPEnabled(on);
  }
  async rotateMCPToken() {
    this.mcp = await SettingsService.RotateMCPToken();
  }
  reset() {
    this.value = null;
    this.mcp = null;
  }
}

export const settings = new SettingsStore();
