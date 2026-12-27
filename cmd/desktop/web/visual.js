export function decorate() {
  document.querySelectorAll('[data-i]').forEach((el) => (el.outerHTML = icon(el.dataset.i)))
  // The book mark is shared by the workspace, greeting and assistant.
  document.querySelectorAll('.folio').forEach((el) => (el.innerHTML = folio))
}
export const folio = `<svg viewBox="0 0 52 48" aria-hidden="true" fill="currentColor">
 <path d="M25 42C20 36 11 34 3 34V13Q7 13 10 15V30Q20 33 25 42ZM27 42C32 36 41 34 49 34V13Q45 13 42 15V30Q32 33 27 42Z"/>
 <path d="M24 38Q19 32 12 29V7Q16 9 18 12V26Q23 31 24 38ZM28 38Q33 32 40 29V7Q36 9 34 12V26Q29 31 28 38Z"/>
 <path d="M26 35Q25 29 20 25V3Q24 6 26 11Q28 6 32 3V25Q27 29 26 35Z"/>
 </svg>`
// Small line icons shared by navigation, the editor and result controls.
const paths = {
  moon: 'M20.6 14.1A9 9 0 0 1 9.9 3.4 9 9 0 1 0 20.6 14.1Z',
  sun: 'M16 12a4 4 0 1 1-8 0 4 4 0 1 1 8 0zM12 2v2m0 16v2M2 12h2m16 0h2M5 5l1.5 1.5m11 11L19 19M5 19l1.5-1.5m11-11L19 5',
  insert: 'M20 5v9H5m5-5-5 5 5 5',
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
  settings:
    'M2 7h4m5 0h11M2 17h11m5 0h4M11 7a2.5 2.5 0 1 1-5 0 2.5 2.5 0 1 1 5 0M18 17a2.5 2.5 0 1 1-5 0 2.5 2.5 0 1 1 5 0',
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
// Transfer only static color tokens to the sandboxed map, never document text.
export function themedMap(html, style) {
  const aliases = {
    bg: 'canvas',
    panel: 'surface',
    'ink-2': 'text',
    'ink-3': 'sub',
    line: 'stroke',
    'paper-ink': 'canvas',
  }
  const names = [
    ...Object.keys(aliases),
    'ink',
    'accent',
    'primary',
    'inverse',
    'hover',
    'tint',
    'stroke',
    'sub',
    'text',
    'deep',
  ]
  const colors = names
    .map((name) => {
      const value = style.getPropertyValue('--' + (aliases[name] || name)).trim()
      return /^#[a-f0-9]{6}$/i.test(value) ? `--${name}:${value}` : ''
    })
    .filter(Boolean)
    .join(';')
  return html.replace('<html ', () => `<html data-desktop style="${colors}" `)
}
