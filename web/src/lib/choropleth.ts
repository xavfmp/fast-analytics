/** Colour stops of the country map, from few visitors to many (the same ramp as the heat map). */
export const RAMP = ['#5e6ad2', '#a78bfa', '#e8a04a', '#fff1cf'] as const;

/** Position in [0, 1] of a country's visitors between the quietest and the busiest one, on a log scale so a single big country does not leave the others all alike. */
export function shade(visitors: number, max: number): number {
  if (visitors <= 0 || max <= 0) return 0;
  if (max === 1) return 1;
  return Math.min(1, Math.max(0, Math.log(visitors) / Math.log(max)));
}

const hex = (c: string): [number, number, number] => [1, 3, 5].map((i) => parseInt(c.slice(i, i + 2), 16)) as [number, number, number];

/** Colour at position `t` of the ramp, as `#rrggbb`. */
export function rampColor(t: number): string {
  const x = Math.min(1, Math.max(0, t)) * (RAMP.length - 1);
  const i = Math.min(RAMP.length - 2, Math.floor(x));
  const a = hex(RAMP[i]);
  const b = hex(RAMP[i + 1]);
  const f = x - i;
  return '#' + a.map((v, k) => Math.round(v + (b[k] - v) * f).toString(16).padStart(2, '0')).join('');
}

export interface CountryRow { value: string; visitors: number }

/** The countries that have visitors, by ISO code, with their position on the ramp; empty and unknown codes are left out. */
export function shades(rows: CountryRow[]): Map<string, { visitors: number; t: number }> {
  const known = rows.filter((r) => /^[A-Za-z]{2}$/.test(r.value) && r.visitors > 0);
  const max = Math.max(1, ...known.map((r) => r.visitors));
  return new Map(known.map((r) => [r.value.toUpperCase(), { visitors: r.visitors, t: shade(r.visitors, max) }]));
}
