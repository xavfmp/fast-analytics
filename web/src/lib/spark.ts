const f = (n: number) => String(+n.toFixed(2));

/** SVG path of a sparkline (min-max scaled) and of its filled area; empty strings below two points. */
export function sparkPath(values: number[], w: number, h: number, pad = 2): { line: string; area: string } {
  if (values.length < 2) return { line: '', area: '' };
  const min = Math.min(...values);
  const span = Math.max(...values) - min;
  const x = (i: number) => pad + (i * (w - 2 * pad)) / (values.length - 1);
  const y = (v: number) => (span === 0 ? h / 2 : pad + (h - 2 * pad) * (1 - (v - min) / span));
  const line = values.map((v, i) => `${i ? 'L' : 'M'}${f(x(i))},${f(y(v))}`).join('');
  const area = `${line}L${f(x(values.length - 1))},${f(h - pad)}L${f(x(0))},${f(h - pad)}Z`;
  return { line, area };
}
