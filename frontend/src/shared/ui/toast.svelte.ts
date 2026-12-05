export type ToastKind = "info" | "success" | "error" | "celebrate";

export interface Toast {
  id: number;
  kind: ToastKind;
  text: string;
}

let next = 1;

class Toasts {
  items = $state<Toast[]>([]);

  push(text: string, kind: ToastKind = "info", ms = 4500) {
    const id = next++;
    this.items.push({ id, kind, text });
    setTimeout(() => this.dismiss(id), ms);
  }

  dismiss(id: number) {
    this.items = this.items.filter((t) => t.id !== id);
  }
}

export const toasts = new Toasts();
