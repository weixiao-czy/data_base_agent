// Small line icons shared by navigation, the editor and result controls.
const paths = {
  plus: 'M5 12h14M12 5v14',
  x: 'm6 6 12 12M6 18 18 6',
  back: 'M20 12H4l7-7m-7 7 7 7',
  map: 'M3 5l6-2 6 3 6-2v15l-6 2-6-3-6 2zm6-2v15m6-12v15',
  search: 'M17 10a7 7 0 1 1-14 0 7 7 0 0 1 14 0zm-2 5 6 6',
  plug: 'M8 8h10v4a5 5 0 0 1-10 0zM10 8V3m6 5V3M13 17v1q0 3-3 3H6',
  settings: 'M5 8h14M5 16h14M9 5v6m6 2v6',
  book: 'M3 5q5-2 9 1 4-3 9-1v14q-5-2-9 1-4-3-9-1zM12 6v14',
  up: 'M12 20V4m-7 7 7-7 7 7',
  down: 'm6 9 6 6 6-6',
  rotate: 'M3 4v6h6m12 10v-6h-6M3 10a9 9 0 0 1 16-4M21 14A9 9 0 0 1 5 18',
  spark: 'M10 4q0 8 8 9-8 1-8 9-1-8-8-9 8-1 8-9zM19 2v6m-3-3h6',
  link: 'M6 18 18 6M7 6h11v11',
  chat: 'M5 4h14q2 0 2 2v10q0 2-2 2H9l-5 3V6q0-2 1-2z',
  trash: 'M4 6h16M9 6V3h6v3M6 6l1 15h10l1-15m-8 4v7m4-7v7',
  brain:
    'M12 6c0-5-7-4-7 1-4 2-3 7 0 8-1 6 7 8 7 3zm0 0c0-5 7-4 7 1 4 2 3 7 0 8 1 6-7 8-7 3M5 7q0 3 3 3m11-3q0 3-3 3m-4 4q4 0 4 3',
  leaf: 'M5 17C1 7 10 7 20 3c1 13-6 20-15 14zm-2 4 12-11',
  graph: 'M4 4v16h17M8 14l4-4 4 2 5-7',
  stop: 'M6 6h12v12H6z',
  copy: 'M8 8h12v13H8zM4 16V4h12',
  save: 'M12 3v12m-5-5 5 5 5-5M4 16v5h16v-5',
}
export function icon(name) {
  return `<svg viewBox="0 0 24 24" class="icon" aria-hidden="true"><path d="${paths[name]}"/></svg>`
}
export const $ = (id) => document.getElementById(id)
export const esc = (s) =>
  String(s ?? '').replace(
    /[&<>"']/g,
    (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' })[c],
  )
export function decorate() {
  document.querySelectorAll('[data-i]').forEach((el) => (el.outerHTML = icon(el.dataset.i)))
  // Draw the field as sampled curves. Nodes mark intersections along the wave.
  let svg = ''
  for (let j = 0; j < 26; j++) {
    let path = ''
    for (let i = 0; i <= 94; i++) {
      const x = i * 5,
        t = i / 94
      const y = 138 + Math.sin(6 * t + 0.094 * j) * (0.25 + t) * 62 + (j - 13) * (1.7 + t * 0.9)
      path += (i ? 'L' : 'M') + x + ' ' + y.toFixed(1)
      if ((i * 43 + j * 71) % 157 === 1 && x > 112)
        svg += `<circle cx="${x}" cy="${y}" r="${2 + (j % 3)}" fill="${j % 2 ? '#298d76' : '#afa647'}"/>`
    }
    svg += `<path d="${path}" fill="none" stroke="#28876e" opacity=".31" stroke-width=".9"/>`
  }
  $('field').innerHTML = svg
}
