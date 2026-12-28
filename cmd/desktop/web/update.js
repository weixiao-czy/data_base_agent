import { $, esc } from './visual.js'

export function updateView(state, current) {
  const { info, phase, error, progress } = state
  const button = (id, label, style = 'choice') =>
    `<button type="button" id="${id}" class="${style}">${label}</button>`
  const message = {
    checking: '正在检查 GitHub 正式版…',
    current: '已是最新版本',
    available: '可在此下载，确认后再重启。',
    downloading: `正在下载 · ${progress}%`,
    ready: 'SHA-256 校验通过。重启前请保存工作，旧版将备份在原目录。',
    starting: '正在启动新版本…',
    failed: error,
  }[phase]
  const action =
    {
      current: button('retryUpdate', '检查更新'),
      available: button(
        'fetchUpdate',
        `下载更新 · ${(info?.size / 1048576).toFixed(1)} MB`,
        'solid',
      ),
      ready: button('runUpdate', '重启并更新', 'solid'),
      failed: button('retryUpdate', '重新检查'),
    }[phase] || ''
  return `<section class="update-box" aria-live="polite">
 <div><strong>文献检索 Agent · ${esc(current)}</strong>${info?.available ? `<b>新版 ${esc(info.latest)}</b>` : ''}
 <p>${esc(message)}</p></div>
 <div class="update-actions">${action}${phase === 'downloading' ? `<progress value="${progress}" max="100"></progress>` : ''}
 ${info?.available || error ? button('updateNotes', '查看发布页', '') : ''}</div></section>`
}

export function updater(api, bridge, current, busy, toast) {
  const state = { phase: 'checking', progress: 0 }
  const notice = $('updateNotice')
  let dismissed = false
  function render() {
    const container = $('updates')
    if (container) {
      container.innerHTML = updateView(state, current)
      if ($('retryUpdate')) $('retryUpdate').onclick = check
      if ($('updateNotes'))
        $('updateNotes').onclick = () =>
          api
            .OpenLink('https://github.com/weixiao-czy/LiteratureAgent/releases/latest')
            .catch(toast)
      if ($('fetchUpdate')) $('fetchUpdate').onclick = download
      if ($('runUpdate')) $('runUpdate').onclick = run
    }
    const available = state.info?.available
    $('updateBadge').textContent = available ? state.info.latest : ''
    notice.hidden = !available || dismissed
    if (available) $('updateTitle').textContent = '发现新版本 ' + state.info.latest
  }
  function fail(err) {
    state.error = String(err)
    state.phase = 'failed'
    render()
  }
  async function check() {
    Object.assign(state, { phase: 'checking', error: '', info: null })
    render()
    try {
      state.info = await api.CheckUpdate()
      state.phase = state.info.available ? 'available' : 'current'
      render()
    } catch (err) {
      fail(err)
    }
  }
  async function download() {
    state.phase = 'downloading'
    state.progress = 0
    render()
    try {
      await api.DownloadUpdate()
      state.phase = 'ready'
      render()
      if (!$('updates')?.closest('dialog[open]')) toast('下载完成，可在设置中重启并更新')
    } catch (err) {
      fail(err)
    }
  }
  async function run() {
    if (busy()) return toast('请先结束当前检索')
    if (!window.confirm('即将关闭当前窗口并运行新版。未保存的输入将丢失，确认继续吗？')) return
    state.phase = 'starting'
    render()
    try {
      await api.RunUpdate()
    } catch (err) {
      fail(err)
    }
  }
  bridge.EventsOn('update-progress', (value) => {
    if (state.phase !== 'downloading') return
    state.progress = value
    render()
  })
  function dismiss() {
    dismissed = true
    notice.hidden = true
  }
  $('laterUpdate').onclick = dismiss
  $('showUpdate').onclick = () => $('settings').click()
  check()
  return () => {
    dismiss()
    render()
  }
}
