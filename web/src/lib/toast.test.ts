import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { get } from 'svelte/store';
import { dismissToast, pushToast, toasts } from './toast';

beforeEach(() => { vi.useFakeTimers(); toasts.set([]); });
afterEach(() => vi.useRealTimers());

describe('toasts', () => {
  it('gives each toast a unique, increasing id', () => {
    const a = pushToast('a');
    const b = pushToast('b', 'error');
    expect(b).toBeGreaterThan(a);
    expect(get(toasts).map((t) => [t.message, t.kind])).toEqual([['a', 'ok'], ['b', 'error']]);
  });
  it('removes a toast after its duration', () => {
    pushToast('bye', 'ok', 1000);
    vi.advanceTimersByTime(999);
    expect(get(toasts)).toHaveLength(1);
    vi.advanceTimersByTime(2);
    expect(get(toasts)).toHaveLength(0);
  });
  it('keeps a toast forever when ms is 0', () => {
    pushToast('stay', 'ok', 0);
    vi.advanceTimersByTime(60_000);
    expect(get(toasts)).toHaveLength(1);
  });
  it('dismisses by id and ignores unknown ids', () => {
    const id = pushToast('x', 'ok', 0);
    dismissToast(9999);
    expect(get(toasts)).toHaveLength(1);
    dismissToast(id);
    expect(get(toasts)).toHaveLength(0);
  });
});
