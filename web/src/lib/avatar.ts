/** Letter and stable hue (0-359) used to draw a local placeholder avatar for a name. */
export function monogram(name: string): { letter: string; hue: number } {
  const key = name.trim().toLowerCase();
  const m = key.match(/[a-z0-9]/i);
  let h = 0;
  for (const c of key) h = (h * 31 + c.charCodeAt(0)) % 360;
  return { letter: m ? m[0].toUpperCase() : '?', hue: h };
}
