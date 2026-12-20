import L from 'leaflet';
import 'leaflet/dist/leaflet.css';

export const esc = (s: string) => s.replace(/[&<>"]/g, (ch) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' })[ch]!);

/** A Leaflet map on OpenStreetMap tiles. The wheel only zooms after a click so scrolling the page is never hijacked. */
export function createMap(el: HTMLElement): L.Map {
  const m = L.map(el, { minZoom: 1, maxZoom: 14, worldCopyJump: true, scrollWheelZoom: false, zoomSnap: 0.5 }).setView([25, 10], 2);
  L.tileLayer('https://tile.openstreetmap.org/{z}/{x}/{y}.png', {
    maxZoom: 19,
    attribution: '&copy; <a href="https://www.openstreetmap.org/copyright" target="_blank" rel="noopener">OpenStreetMap</a>',
    referrerPolicy: 'strict-origin-when-cross-origin',
  }).addTo(m);
  m.on('click', () => m.scrollWheelZoom.enable());
  m.getContainer().addEventListener('mouseleave', () => m.scrollWheelZoom.disable());
  return m;
}

export { L };
