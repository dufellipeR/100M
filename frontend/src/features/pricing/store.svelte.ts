import { PricingService } from "$bindings/app/services";
import type { Status } from "$bindings/modules/pricing";

class PricingStore {
  status = $state<Status | null>(null);
  refreshing = $state(false);

  async load() {
    this.status = await PricingService.Status();
  }

  /** Returns true when a new price was obtained. */
  async refresh(): Promise<boolean> {
    if (this.refreshing) return false;
    this.refreshing = true;
    try {
      const before = this.status?.snapshot?.fetched_at;
      this.status = await PricingService.Refresh();
      return !!this.status.snapshot && this.status.snapshot.fetched_at !== before;
    } finally {
      this.refreshing = false;
    }
  }

  reset() {
    this.status = null;
  }
}

export const pricing = new PricingStore();
