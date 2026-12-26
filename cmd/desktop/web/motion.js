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
