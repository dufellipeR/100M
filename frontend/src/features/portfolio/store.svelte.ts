import { PortfolioService } from "$bindings/app/services";
import type { ChangeResult, Point, Summary, Transaction, TxInput } from "$bindings/modules/portfolio";

class PortfolioStore {
  summary = $state<Summary | null>(null);
  txs = $state<Transaction[]>([]);
  timeline = $state<Point[]>([]);

  async loadAll() {
    const [summary, txs, timeline] = await Promise.all([
      PortfolioService.Summary(),
      PortfolioService.List(),
      PortfolioService.Timeline(),
    ]);
    this.summary = summary;
    this.txs = txs ?? [];
    this.timeline = timeline ?? [];
  }

  async reloadSummary() {
    this.summary = await PortfolioService.Summary();
  }

  async add(input: TxInput): Promise<ChangeResult> {
    const res = await PortfolioService.Add(input);
    await this.loadAll();
    return res;
  }

  async update(id: string, input: TxInput): Promise<ChangeResult> {
    const res = await PortfolioService.Update(id, input);
    await this.loadAll();
    return res;
  }

  async remove(id: string) {
    await PortfolioService.Delete(id);
    await this.loadAll();
  }

  reset() {
    this.summary = null;
    this.txs = [];
    this.timeline = [];
  }
}

export const portfolio = new PortfolioStore();
