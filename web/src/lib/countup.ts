import { easeOutCubic, interpolate, prefersReducedMotion } from './motion';

export interface CountUpOpts {
  value: number;
  format: (n: number) => string;
  duration?: number;
}

/** Svelte action: shows `value`, animating from the number currently displayed whenever it changes. */
export function countUp(node: HTMLElement, opts: CountUpOpts) {
  let shown = 0;
  let raf = 0;
  let cur = opts;

  function paint(n: number) {
    shown = n;
    node.textContent = cur.format(n);
  }
  function run(from: number) {
    cancelAnimationFrame(raf);
    const to = cur.value;
    if (prefersReducedMotion() || from === to) return paint(to);
    const dur = cur.duration ?? 600;
    const start = performance.now();
    const step = (now: number) => {
      const t = Math.min(1, (now - start) / dur);
      paint(t >= 1 ? to : interpolate(from, to, easeOutCubic(t)));
      if (t < 1) raf = requestAnimationFrame(step);
    };
    raf = requestAnimationFrame(step);
  }

  node.textContent = opts.format(0);
  run(0);
  return {
    update(next: CountUpOpts) {
      cur = next;
      run(shown);
    },
    destroy() {
      cancelAnimationFrame(raf);
    },
  };
}
