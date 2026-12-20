import { writable } from 'svelte/store';

export interface Toast { id: number; message: string; kind: 'ok' | 'error' }

export const toasts = writable<Toast[]>([]);
let next = 1;

export function dismissToast(id: number): void {
  toasts.update((l) => l.filter((t) => t.id !== id));
}

/** Shows a toast; it disappears after `ms` milliseconds (0 keeps it until dismissed). Returns its id. */
export function pushToast(message: string, kind: Toast['kind'] = 'ok', ms = 4000): number {
  const id = next++;
  toasts.update((l) => [...l, { id, message, kind }]);
  if (ms > 0) setTimeout(() => dismissToast(id), ms);
  return id;
}
