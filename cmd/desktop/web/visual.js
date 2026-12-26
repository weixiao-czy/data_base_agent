export function decorate() {
  document.querySelectorAll('[data-i]').forEach((el) => (el.outerHTML = icon(el.dataset.i)))
  // A folded research notebook with a plotted surface, drawn on a common grid.
  const project = (u, v) => [
    55 + 98 * u + 66 * v,
    81 +
      28 * u -
      47 * v -
      45 * Math.exp(-((u - 0.53) ** 2 * 10 + (v - 0.55) ** 2 * 12)) +
      7 * Math.sin(6 * u + 2 * v),
  ]
  let lines = ''
  for (let axis = 0; axis < 2; axis++) {
    for (let i = 0; i <= 18; i++) {
      const points = Array.from({ length: 39 }, (_, j) =>
        project(...(axis ? [i / 18, j / 38] : [j / 38, i / 18]))
          .map((x) => x.toFixed(2))
          .join(','),
      ).join(' ')
      lines += `<polyline points="${points}" stroke-opacity="${i % 3 ? '.4' : '.85'}"/>`
    }
  }
  $('drawing').innerHTML = `<g fill="#f4f7ff" stroke="#6c8ee5" stroke-linejoin="round">
  <path d="M33 90 106 36 224 71 149 125Z"/><path d="m33 86 73-54 118 35-75 54Z" fill="#d8e3ff"/>
  <path d="M33 81 106 27 224 62 149 54l-0 0 0 62Z" fill="white"/>
  <path d="M33 81 106 27 224 62 149 116Z" fill="#fff"/>
  <path d="M44 78 117 27 M49 80 122 28" stroke-opacity=".45"/>
  </g><g fill="none" stroke="#2454ca" stroke-width=".85">${lines}</g>
  <path d="M15 73h28m154-43h29m-9 63v21M110 9v19" stroke="#6991e7" stroke-dasharray="2 3"/>
  <g fill="#2855bc"><circle cx="17" cy="73" r="2.4"/><circle cx="110" cy="9" r="2"/><circle cx="226" cy="30" r="2.4"/><circle cx="217" cy="114" r="2"/></g>`
}
// Small line icons shared by navigation, the editor and result controls.
const paths = {
  panel: 'M3 4h18v16H3zM10 4v16',
  shelf: 'M4 4v16M8 4v16M12 6v14M15 4l5 16',
  matrix: 'M3 4h18v16H3zM3 10h18M3 15h18M10 4v16',
  compose: 'M18 12v6a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6m5-2 3 3-9 9-4 1 1-4z',
  network:
    'M12 7a3 3 0 1 0 0-6 3 3 0 0 0 0 6zm-7 14a3 3 0 1 0 0-6 3 3 0 0 0 0 6zm14 0a3 3 0 1 0 0-6 3 3 0 0 0 0 6zM12 7v4H5v4m7-4h7v4',
  mark: 'M6 4h12v17l-6-4-6 4z',
  folder: 'M3 6h6l3 3h9v10H3z',
  check: 'm4 12 5 5L20 6',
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
