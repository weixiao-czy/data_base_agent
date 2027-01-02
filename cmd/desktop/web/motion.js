import { $, icon } from './visual.js'
const quiet = () => document.hidden || matchMedia('(prefers-reduced-motion: reduce)').matches

let currentView = null

async function runViewTransition(mode, update) {
  const root = document.documentElement
  const main = document.querySelector('main')
  if (quiet() || !document.startViewTransition) {
    await update()
    return
  }
  if (currentView) {
    try {
      currentView.skipTransition()
    } catch {}
  }
  root.dataset.transition = mode
  if (main && mode === 'stage') {
    main.classList.remove('switching')
    void main.offsetWidth
    main.classList.add('switching')
  }
  const view = (currentView = document.startViewTransition(async () => {
    await update()
  }))
  view.ready?.catch(() => {})
  view.finished?.catch(() => {})
  try {
    await view.updateCallbackDone
    await view.finished
  } catch {
    // Interrupted transitions still leave the updated DOM intact.
  } finally {
    if (currentView === view) {
      currentView = null
      delete root.dataset.transition
    }
  }
}

export async function transition(first, update) {
  if (!first) return update()
  return runViewTransition('compose', update)
}

export function morph(update) {
  return runViewTransition('stage', update)
}

export function reveal(el) {
  if (!el || quiet()) return
  const chars = Array.from(el.textContent)
  el.setAttribute('aria-label', el.textContent)
  el.classList.add('revealing')
  const start = performance.now()
  const duration = Math.min(chars.length * 14, 1100)
  function tick(now) {
    if (!el.isConnected) return
    const complete = quiet() || now - start >= duration
    el.textContent = complete
      ? chars.join('')
      : chars.slice(0, Math.max(1, Math.floor((chars.length * (now - start)) / duration))).join('')
    if (!complete) requestAnimationFrame(tick)
    else el.classList.remove('revealing')
  }
  tick(start)
}

export function setRail(visible) {
  document.body.classList.toggle('collapsed', !visible)
  document.querySelector('aside').inert = !visible
  $('toggle').setAttribute('aria-expanded', visible)
}

export function setupAppearance(bridge) {
  const button = $('theme')
  function apply(dark) {
    document.documentElement.classList.toggle('dark', dark)
    button.innerHTML = icon(dark ? 'sun' : 'moon')
    button.title = dark ? '切换浅色外观' : '切换深色外观'
    button.setAttribute('aria-label', button.title)
    if (dark) bridge.WindowSetDarkTheme?.()
    else bridge.WindowSetLightTheme?.()
  }
  let dark = false
  try {
    dark = localStorage.getItem('appearance') === 'dark'
  } catch {}
  apply(dark)
  button.onclick = () => {
    dark = !dark
    runViewTransition('theme', () => apply(dark))
    try {
      localStorage.setItem('appearance', dark ? 'dark' : 'light')
    } catch {}
  }
}
