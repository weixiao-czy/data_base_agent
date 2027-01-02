import { $, esc, icon, decorate, themedMap } from './visual.js'
import { conversation, settings, exportContent } from './render.js'
import { initial, next, accept, Branches, requestTopic } from './turn.js'

import { mountLens } from './lens.js'
import { updater } from './update.js'
import { workspace } from './workspace.js'
import { reveal, transition, morph, setupAppearance, setRail } from './motion.js'

const api = window.go.main.App
const bridge = window.runtime
const branches = new Branches(api)
const dialog = document.querySelector('dialog')
const frame = document.querySelector('iframe')
const input = $('input')
let showUpdates,
  prefs,
  chats = [],
  current = initial(),
  active = '',
  timer

const desk = workspace({
  api,
  toast,
  panel,
  dialog,
  results: () => current.search_results || [],
  prefs: () => prefs,
  leaveMap,
  options,
})
function toast(message) {
  clearTimeout(timer)
  const el = $('toast')
  el.textContent = String(message)
  el.hidden = false
  timer = setTimeout(() => (el.hidden = true), 2900)
}
function panel(title, html) {
  dialog.querySelector('h2').textContent = title
  $('panel').innerHTML = html
  dialog.showModal()
}
function refreshList() {
  const q = $('historyQ').value.trim().toLowerCase()
  $('history').innerHTML =
    chats
      .filter((c) => c.title.toLowerCase().includes(q))
      .map(
        (c) =>
          `<div class="row ${current.id === c.id ? 'active' : ''}"><button data-chat="${esc(c.id)}">${icon('chat')}<span>${esc(c.title)}</span></button>
  <button data-delete="${esc(c.id)}" title="删除对话">${icon('trash')}</button></div>`,
      )
      .join('') || `<div class="empty">${q ? '没有匹配的对话' : '暂无对话记录'}</div>`
}
function draw(c = current, animate = false) {
  const welcome = c.messages.length === 0
  $('welcome').hidden = !welcome
  $(welcome ? 'start' : 'dock').append($('composer'))
  $('title').textContent = welcome ? '研究工作台' : c.title
  $('mode').textContent = prefs.has_key ? prefs.values.openai_model || '已配置模型' : '本地规则模式'
  $('thread').innerHTML = welcome ? '' : conversation(c, active)
  $('send').innerHTML = icon(active ? 'stop' : 'up')
  $('send').title = active ? '停止' : '发送'
  $('send').setAttribute('aria-label', $('send').title)
  $('send').classList.toggle('running', Boolean(active))
  input.disabled = !!active
  $('mode').classList.toggle('online', prefs.has_key)
  desk.sync()
  input.placeholder = welcome ? '描述你的研究兴趣，或输入一组关键词…' : '输入选项或补充说明…'
  $('status').textContent = active
    ? '处理中…'
    : c.stage === 'probe'
      ? `第 ${c.round} / ${prefs.values.max_rounds} 轮`
      : 'Enter 发送'
  refreshList()
  if (!active && $('workspace').hidden && $('viewer').hidden) input.focus({ preventScroll: true })
  const scroll = $('scroll')
  scroll.scrollTop = welcome ? 0 : scroll.scrollHeight
  const last = [...$('thread').querySelectorAll('.user')].at(-1)
  if (last && !active && (c.search_results?.length || c.plan_card))
    scroll.scrollTop = Math.min(scroll.scrollTop, last.offsetTop - scroll.offsetTop - 20)
  if (animate && c.question) reveal([...$('thread').querySelectorAll('.reply')].at(-1))
}
function leaveMap() {
  $('viewer').hidden = true
  frame.removeAttribute('srcdoc')
}
function select(c = initial()) {
  desk.close()
  if (active) api.Cancel()
  branches.take()
  active = ''
  current = c
  leaveMap()
  input.value = ''
  input.style.height = ''
  draw()
}
function showMap(m) {
  if (!m) return
  desk.close()
  $('mapTitle').textContent = m.topic
  $('viewer').hidden = false
  frame.srcdoc = themedMap(m.html, getComputedStyle(document.documentElement))
}
window.addEventListener('message', (e) => {
  if (
    e.source === frame.contentWindow &&
    e.data?.type === 'litmap-link' &&
    typeof e.data.url === 'string'
  )
    api.OpenLink(e.data.url).catch(toast)
})
async function submit(text, action = '') {
  if (active || !text.trim()) return
  if (current.stage === 'plan' && $('searchQuery')) current.query_draft = $('searchQuery').value
  const c = structuredClone(current)
  const step = next(c, text.trim(), action, prefs.values.max_rounds)
  const topic = requestTopic(c, step.action, $('searchQuery')?.value)
  if (!topic) return toast('请填写要发给论文库的检索词')
  const id = (active = crypto.randomUUID())
  input.value = ''
  input.style.height = ''
  try {
    await transition(!current.messages.length, () => {
      if (id === active) draw(c)
    })
    if (id !== active) return
    let reply = await branches.take(step.action === 'probe' ? step.key : undefined)
    if (id !== active) return
    if (!reply?.question || reply.question.warning) {
      reply =
        step.action === 'finish'
          ? {}
          : await api.Run({
              id,
              action: step.action,
              topic,
              focus: c.focus,
              history: c.history,
              round: c.round,
            })
    }
    if (id !== active) return
    if (step.action === 'search') reply.query_used = topic
    accept(c, step.action, reply)
    c.timestamp = new Date().toISOString()
    const warning = reply.warning || reply.question?.warning
    if (warning && (prefs.has_key || reply.map)) toast(warning)
    try {
      await api.SaveConversation(JSON.stringify(c))
    } catch {
      toast('未能写入对话目录，当前结果仅在本次运行中保留。')
    }
    chats = [c, ...chats.filter((x) => x.id !== c.id)]
    if (id !== active) {
      refreshList()
      return
    }
    current = c
    branches.start(c, prefs)
    if (reply.map) await morph(() => showMap(reply.map))
  } catch (e) {
    if (active === id) {
      toast(e)
      input.value = text
    }
  } finally {
    if (active === id) {
      active = ''
      draw(current, current === c)
    }
  }
}
function options() {
  if (active) return toast('请先停止当前检索')
  panel('设置', settings(prefs))
  showUpdates?.()
  const folder = $('folder')
  api
    .DataFolder()
    .then((path) => (folder.textContent = path))
    .catch(toast)
  $('openFolder').onclick = () =>
    api.OpenDataFolder().catch((e) => (folder.textContent = String(e)))
  $('panel').querySelector('form').onsubmit = async (e) => {
    e.preventDefault()
    const data = new FormData(e.target)
    const v = { ...prefs.values }
    for (const k in v)
      v[k] =
        typeof v[k] === 'boolean'
          ? data.has(k)
          : typeof v[k] === 'number'
            ? Number(data.get(k))
            : data.get(k)?.trim() || ''
    try {
      prefs = await api.SaveSettings(v, data.has('clearKey'), data.has('clearSci'))
      branches.take()
      dialog.close()
      draw()
      toast('设置已保存')
    } catch (error) {
      let err = $('setting-error')
      if (!err) {
        err = document.createElement('p')
        err.id = 'setting-error'
        e.target.append(err)
      }
      err.textContent = String(error)
    }
  }
}
async function maps() {
  const paths = await api.Recent()
  panel(
    '文献地图',
    `<button class="solid" data-path="">导入 HTML 或 JSON 地图</button>
 <p>最近地图</p>` +
      (paths
        .map(
          (p) =>
            `<button data-path="${esc(p)}">${icon('map')}<span class="clip">${esc(p.split(/[\\/]/).pop())}</span></button>`,
        )
        .join('') || '<p>先检索论文，再从结果页选择「生成文献地图」。</p>'),
  )
}

const examples = [
  ['brain', '人工智能', '检索增强生成如何减少大语言模型的幻觉？'],
  ['leaf', '环境科学', '城市绿地对缓解热岛效应有多大影响？'],
  ['graph', '社会科学', '远程办公如何影响团队协作与创新？'],
  ['graph', '计算机科学', '图神经网络在推荐系统中的冷启动问题'],
  ['brain', '认知科学', '睡眠如何影响长期记忆的巩固？'],
  ['leaf', '能源研究', '钠离子电池的低温性能可以如何改善？'],
]
let page = 0
function suggest() {
  $('examples').innerHTML = examples
    .slice(page, page + 3)
    .map(
      ([i, label, text]) =>
        `<button data-example="${text}">${icon(i)}<span class="prompt">${text}</span><span class="subject">${label}</span>${icon('insert')}</button>`,
    )
    .join('')
  page = 3 - page
}
async function copy(text) {
  if (await bridge.ClipboardSetText(text)) toast('已复制到剪贴板')
  else toast('复制失败')
}
async function act(b) {
  const d = b.dataset,
    a = d.action
  if (d.work) return active ? toast('请先停止当前检索') : desk.act(b)
  if (d.chat) {
    const target = chats.find((c) => c.id === d.chat)
    const same = target?.id === current.id && $('workspace').hidden && $('viewer').hidden
    return same ? select(target) : morph(() => select(target))
  }
  if (d.delete) {
    const c = chats.find((c) => c.id === d.delete)
    panel(
      '删除对话？',
      `<p>「${esc(c.title)}」将移到本机回收目录。</p><button class="solid" data-archive="${c.id}">确认删除</button>`,
    )
    return
  }
  if (d.archive) {
    dialog.close()
    await api.Archive(d.archive)
    chats = chats.filter((c) => c.id !== d.archive)
    if (current.id === d.archive) select()
    else refreshList()
    return
  }
  if (d.example) {
    input.value = d.example
    input.dispatchEvent(new Event('input'))
    input.focus()
    return
  }
  if ('path' in d) {
    dialog.close()
    const m = await api.OpenMap(d.path)
    return morph(() => showMap(m))
  }
  if (d.url) return api.OpenLink(d.url)
  if ('queryIndex' in d) {
    const field = $('searchQuery')
    if (field) {
      field.value = current.plan_card.search_plan.suggested_queries[Number(d.queryIndex)]
      field.focus()
    }
    return
  }
  if ('bib' in d) return copy(current.search_results[d.bib].bibtex)
  if (a === 'new' || a === 'refine') return morph(() => select())
  if (a === 'direct') {
    const snapshot = current
    const suggested = await api.DirectQuery(snapshot.topic, snapshot.focus)
    if (current !== snapshot || active || dialog.open) return
    panel(
      '直接检索',
      `<form id="directForm"><label for="directQuery">将以下检索词发送给论文库</label>
    <input id="directQuery" required maxlength="2000" value="${esc(input.value.trim() || suggested)}">
    <button class="solid">${icon('search')}开始检索</button></form>`,
    )
    $('directQuery').focus()
    $('directForm').onsubmit = (e) => {
      e.preventDefault()
      const query = $('directQuery').value.trim()
      if (!query) return toast('请填写检索词')
      dialog.close()
      submit(query, 'search').catch(toast)
    }
    return
  }
  if (a === 'other') {
    input.placeholder = '输入具体的调整或补充说明…'
    input.focus()
    return
  }
  if (a === 'option') return submit(b.querySelector('em').textContent)
  if (a?.startsWith('export-')) {
    const [ext, body] = exportContent(a, current)
    if (await api.Export(ext, body)) toast('导出成功')
    return
  }
  if (a) return submit(b.textContent, a)
}
async function start() {
  decorate()
  setupAppearance(bridge)
  mountLens()
  suggest()
  $('start').append($('composer'))
  prefs = await api.LoadSettings()
  chats = (await api.History())
    .filter((c) => typeof c.title === 'string' && Array.isArray(c.messages))
    .map((c) => ({ ...initial(), ...c }))
    .sort((a, b) => String(b.timestamp).localeCompare(String(a.timestamp)))
  $('new').onclick = () => morph(() => select())
  $('back').onclick = () => morph(leaveMap)
  $('close').onclick = () => dialog.close()
  dialog.onclose = () => {
    if (!dialog.open) $('panel').replaceChildren()
  }
  $('settings').onclick = $('mode').onclick = options
  $('maps').onclick = () => maps().catch(toast)
  $('filter').onclick = () => {
    const q = $('historyQ')
    q.hidden = !q.hidden
    q.value = ''
    refreshList()
    $('filter').setAttribute('aria-expanded', !q.hidden)
    if (!q.hidden) q.focus()
    else if ($('workspace').hidden) input.focus()
  }
  $('historyQ').oninput = refreshList
  $('mcp').onclick = () => {
    const config = JSON.stringify(
      { mcpServers: { literature: { command: prefs.mcp, args: ['--mcp'] } } },
      null,
      2,
    )
    panel(
      '连接外部 Agent',
      `<p>在支持 stdio 的客户端中合并以下配置。默认可用本地规则生成计划，联网查询公开文献。同一个 EXE 通过 --mcp 启动服务，无需打开桌面窗口。移动 EXE 后请重新复制配置。</p><pre>${esc(config)}</pre><p>可调用工具</p><pre>clarify_topic · 澄清研究方向\nplan_search · 生成检索计划\nsearch_papers · 查找论文\nbuild_literature_map · 构建文献地图\ncitation_network · 查询双向引文\ncompare_papers · 对比给定的论文摘要\ncheck_idea · 本地查重与证据匹配\nreview_idea · 经授权调用模型分析创新性\npreview_counter · 本地拟定反例检索词\ncounter_search · 用确认的词检索反例</pre><button class="solid" id="copy">${icon('copy')}复制配置</button>`,
    )
    $('copy').onclick = () => {
      dialog.close()
      copy(config).catch(toast)
    }
  }
  $('shuffle').onclick = suggest
  $('toggle').onclick = () => setRail(document.body.classList.contains('collapsed'))
  for (const id of ['idea', 'library', 'compare', 'pdf', 'network'])
    $(id).onclick = () => (active ? toast('请先停止当前检索') : morph(() => desk.open(id)))
  document.addEventListener('click', (e) => {
    const b = e.target.closest('button')
    if (b && Object.keys(b.dataset).length) act(b).catch(toast)
  })
  document.addEventListener('keydown', (e) => {
    if (dialog.open || e.isComposing) return
    if (e.key === 'Escape' && !$('historyQ').hidden) {
      $('filter').click()
      return
    }
    if (e.ctrlKey && e.key.toLowerCase() === 'k') {
      e.preventDefault()
      setRail(true)
      if ($('historyQ').hidden) $('filter').click()
      else $('historyQ').select()
      return
    }
    if (e.ctrlKey && e.key.toLowerCase() === 'n') {
      e.preventDefault()
      morph(() => select())
    }
  })
  input.oninput = () => {
    input.style.height = 'auto'
    input.style.height = input.scrollHeight + 'px'
  }
  input.onkeydown = (e) => {
    if (e.key === 'Enter' && !e.shiftKey && !e.isComposing) {
      e.preventDefault()
      $('composer').requestSubmit()
    }
  }
  $('composer').onsubmit = (e) => {
    e.preventDefault()
    if (active) {
      active = ''
      api.Cancel()
      draw()
      return
    }
    submit(input.value).catch(toast)
  }
  bridge.EventsOn('progress', (id, text) => {
    if (active === id) $('status').textContent = text
  })
  draw()
  showUpdates = updater(api, bridge, prefs.version, () => Boolean(active), toast)
  desk.load().catch(toast)
}
start().catch((err) => toast('启动失败 · ' + err))
