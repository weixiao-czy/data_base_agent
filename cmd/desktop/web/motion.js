import { $, icon } from './visual.js'
const quiet = () => document.hidden || matchMedia('(prefers-reduced-motion: reduce)').matches

export async function transition(first, update) {
  if (!first || quiet() || !document.startViewTransition) return update()
  const view = document.startViewTransition(update)
  await view.updateCallbackDone
  await view.finished
}

export function reveal(el) {
  if (!el || quiet()) return
  const chars = Array.from(el.textContent)
  el.setAttribute('aria-label', el.textContent)
  el.classList.add('revealing')
  const start = performance.now()
  const duration = Math.min(chars.length * 16, 1450)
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
export function markMethod(value) {
  const choices = [...document.querySelectorAll('[data-method]')]
  for (const choice of choices) choice.setAttribute('aria-pressed', choice.dataset.method === value)
  $('methods').style.setProperty(
    '--index',
    choices.findIndex((b) => b.dataset.method === value),
  )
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
    apply(dark)
    try {
      localStorage.setItem('appearance', dark ? 'dark' : 'light')
    } catch {}
  }
  // Animate the scale independently of transforms used for graph placement.
  document.addEventListener('click', (e) => {
    const target = e.target.closest('button')
    if (!target || target.disabled || quiet()) return
    target.animate([{ scale: '0.96' }, { scale: '1.013', offset: 0.6 }, { scale: '1' }], {
      duration: 270,
      easing: 'cubic-bezier(.22,.92,.35,1.06)',
    })
  })
}
