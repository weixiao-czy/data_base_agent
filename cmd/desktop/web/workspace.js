import { $, esc, icon } from './visual.js'
import { morph } from './motion.js'
import { ideaPage } from './idea.js'
import { pdfPage } from './pdf.js'
import {
  statuses,
  libraryRow,
  editor,
  reportView,
  readingOptions,
  graphView,
  paperTools,
  meta,
  urlButton,
} from './research.js'

const key = (p) => p.title.toLowerCase().replace(/[^\p{L}\p{N}]/gu, '') || p.doi || p.url || p.title
const pageNames = {
  idea: 'Idea 查重',
  pdf: 'PDF 阅读',
  library: '个人文献库',
  compare: '论文解读',
  network: '引文网络',
}
const launch = (label, action, svg) =>
  `<button class="solid" data-work="${action}">${icon(svg)}${label}</button>`

export function workspace({ api, toast, panel, dialog, results, prefs, leaveMap, options }) {
  const host = $('workspace')
  const content = $('workspaceContent')
  const selected = new Map()
  let books = [],
    nodes = [],
    reading = [],
    editing,
    job,
    page = '',
    answer,
    position = 0
  let saved = new Map()
  const ideas = ideaPage({ api, view, sync, run, toast, panel, dialog, options, prefs })
  const pdf = pdfPage({ api, view, run, toast, panel, dialog, options, prefs })
  function target(d) {
    if (d.group === 'idea') return ideas.paper(d.index)
    const item = { node: nodes, book: books, result: results() }[d.group]?.[d.index]
    return d.group === 'book' ? item?.paper : item
  }
  function sync() {
    $('count').textContent = books.length || ''
    $('compare').innerHTML =
      icon('matrix') + '论文解读' + (selected.size ? `<small>${selected.size} / 6</small>` : '')
    if (page) $('title').textContent = pageNames[page]
    for (const el of document.querySelectorAll('[data-work="pick"],[data-work="save"]')) {
      const p = target(el.dataset)
      if (!p) continue
      const pick = el.dataset.work === 'pick'
      const on = (pick ? selected : saved).has(key(p))
      el.setAttribute('aria-pressed', on)
      el.innerHTML =
        icon(on ? 'check' : pick ? 'plus' : 'mark') +
        (on ? (pick ? '已选对比' : '已收藏') : pick ? '加入对比' : '收藏')
    }
    if ($('tray')) {
      $('tray').disabled = !selected.size
      $('tray').textContent = selected.size ? '解读所选 · ' + selected.size : '解读所选'
    }
  }
  async function load() {
    books = await api.Library()
    saved = new Map(books.map((b) => [key(b.paper), b]))
    for (const [k, b] of saved) if (selected.has(k)) selected.set(k, b.paper)
    if (page === 'library') list()
    sync()
  }
  function cancel() {
    if (job) api.CancelJob(job.id).catch(toast)
    job = null
  }
  function close() {
    cancel()
    if (!page) return
    $(page).classList.remove('selected')
    page = ''
    host.hidden = true
    content.replaceChildren()
    pdf.hide()
    $('scroll').inert = $('dock').inert = false
    $('title').textContent = host.dataset.title
  }
  function view(id, html) {
    cancel()
    leaveMap()
    if (!page) host.dataset.title = $('title').textContent
    if (page) $(page).classList.remove('selected')
    if (page === 'library' && page !== id) position = host.scrollTop
    page = id
    $(id).classList.add('selected')
    $('scroll').inert = $('dock').inert = true
    host.hidden = false
    if (id !== 'pdf') pdf.hide()
    content.hidden = id === 'pdf'
    content.innerHTML =
      id === 'pdf'
        ? ''
        : `<div class="desk"><div class="bar"><button class="quick" data-work="close">${icon('back')}返回对话</button></div>${html}</div>`
    host.scrollTop = 0
    sync()
  }
  let query = '',
    filter = ''
  function list() {
    $('entries').innerHTML =
      books
        .map((b, i) => {
          if (filter && filter !== b.status) return ''
          const p = b.paper
          return [p.title, ...p.authors, p.doi, b.note, ...b.tags]
            .join(' ')
            .toLowerCase()
            .includes(query.trim().toLowerCase())
            ? libraryRow(b, i)
            : ''
        })
        .join('') ||
      `<div class="blank">${icon('shelf')}<h2>${books.length ? '没有匹配的论文' : '收藏第一篇论文'}</h2><p>${books.length ? '换个关键词或阅读状态试试。' : '在检索结果中点击「收藏」，或在这里手动添加论文和摘要。'}</p></div>`
    sync()
  }
  function library() {
    view(
      'library',
      `<div class="heading"><h1>个人文献库</h1>${launch('添加论文', 'add', 'plus')}</div>
  <div class="filters"><input id="query" value="${esc(query)}" type="search" placeholder="搜索标题、作者、DOI、标签或笔记"><select id="filterBooks"><option value="">全部状态</option>${Object.entries(
    statuses,
  )
    .map(([k, v]) => `<option value="${k}">${v}</option>`)
    .join(
      '',
    )}</select><button class="choice" id="tray" data-work="compare"></button></div><div id="entries"></div>`,
    )
    $('query').oninput = (e) => {
      query = e.target.value
      list()
    }
    $('filterBooks').value = filter
    $('filterBooks').onchange = (e) => {
      filter = e.target.value
      list()
    }
    list()
    host.scrollTop = position
  }
  function edit(b) {
    editing = b
    panel(b ? '阅读笔记' : '添加论文', editor(b))
    $('editBook').onsubmit = async (e) => {
      e.preventDefault()
      const form = e.currentTarget
      const { title, abstract, doi, status, note, tags } = Object.fromEntries(new FormData(form))
      const record = b ? { ...b, note, status, tags: tags.split(/[,，]/) } : {}
      record.paper = {
        ...b?.paper,
        title: b?.paper.title || title,
        abstract: b?.paper.abstract || abstract,
        doi: b?.paper.doi || doi,
      }
      try {
        const book = await api.SaveBook(record)
        dialog.close()
        if (!b) {
          query = filter = ''
          if (page === 'library') library()
        }
        await load()
        toast(!b && book.paper.title !== title ? '已匹配库中论文并保留原有笔记' : '已保存到本机')
      } catch (err) {
        form.querySelector('.error').textContent = String(err)
      }
    }
  }
  let perspective = 'researcher'
  function compare(papers, question = '') {
    reading = papers.map((p) => ({
      ...p,
      abstract: p.abstract || saved.get(key(p))?.paper.abstract || '',
    }))
    const items = reading
      .map(
        (
          p,
          i,
        ) => `<div class="reading"><strong>[${i + 1}]</strong><div><h3>${esc(p.title)}</h3><p>${meta(p)}</p>
  ${!p.abstract ? `<textarea data-abstract="${i}" maxlength="12000" placeholder="缺少摘要，可粘贴原文供本次解读使用"></textarea>` : ''}</div>
  <button data-work="drop" data-index="${i}" title="移出本次解读">${icon('x')}</button></div>`,
      )
      .join('')
    view(
      'compare',
      `<div class="heading"><h1>${reading.length === 1 ? '单篇解读' : '论文对读'}</h1><button class="choice" data-work="library">${icon('shelf')}从文献库选择</button></div>
   ${
     items
       ? items +
         `${readingOptions(perspective)}<div class="ask"><textarea id="question" maxlength="1000" rows="2" placeholder="想核对什么？例如，研究方法和样本差异会怎样影响结论？"></textarea>
   <div class="actions"><button class="choice" data-work="local">本地查看摘要</button>${launch('AI 解读', 'ai', 'spark')}</div></div>
   <p class="hint">点击 AI 解读会将有摘要的论文标题、摘要与问题发给设置中的模型，生成后再调用一次模型核查，可能消耗额度。本地查看无需密钥。</p>
   <div id="answer"></div>`
       : `<div class="blank">${icon('matrix')}<h2>选一篇精读，或选多篇对比</h2><p>在文献库或检索结果中点击「加入对比」，最多选 6 篇。</p><p>AI 可从目的、方法、样本、发现和局限五个维度整理摘要证据。</p></div>`
   }`,
    )
    if ($('question')) {
      $('question').value = question
      host.querySelector('.lens').onchange = (e) => {
        perspective = e.target.value
        host
          .querySelectorAll('[data-lens]')
          .forEach((el) => (el.hidden = el.dataset.lens !== perspective))
      }
    }
    host
      .querySelectorAll('[data-abstract]')
      .forEach((el) => (el.oninput = () => (reading[el.dataset.abstract].abstract = el.value)))
  }
  window.runtime.EventsOn('research-progress', (id, text) => {
    if (job?.id === id) job.label.textContent = text
  })
  async function run(id, fn, render, output = 'answer') {
    if (job) return toast('已有任务进行中，请等待或先取消')
    const request = (job = { id, output })
    const el = $(output)
    const label = {
      pdf: '阅读选中页并核对原文',
      counter: '检索可能推翻创新主张的工作',
      reading: '整理摘要证据',
      citations: '查询引文关系',
      idea: '检索相似论文并核对术语',
      review: '分析差异并核对引句',
    }
    el.innerHTML = `<div class="actions"><div class="waiting"><span>正在${label[id]}</span><time>0 秒</time> <i></i><i></i><i></i></div><button class="choice" data-work="cancel">取消</button></div>`
    request.label = el.querySelector('span')
    const clock = el.querySelector('time'),
      start = Date.now()
    const timer = setInterval(
      () => (clock.textContent = Math.round((Date.now() - start) / 1000) + ' 秒'),
      1000,
    )
    el.scrollIntoView({ block: 'nearest' })
    try {
      const result = await fn()
      if (request === job) render(result, el)
    } catch (err) {
      if (request === job) el.innerHTML = `<p class="warning">${esc(err)}</p>`
    } finally {
      clearInterval(timer)
      if (request === job) job = null
    }
  }
  function analyze(ai) {
    if (ai && !prefs().has_key) {
      options()
      return
    }
    const question = ai ? $('question').value.trim() : ''
    const snapshot = structuredClone(reading)
    return run(
      'reading',
      () => api.AnalyzeAs(snapshot, question, ai, perspective),
      (report, el) => {
        answer = { question, report }
        el.innerHTML = reportView(report, question)
        el.scrollIntoView({ block: 'start' })
      },
    )
  }
  function node(index) {
    const p = nodes[index]
    for (const b of host.querySelectorAll('.node'))
      b.setAttribute('aria-pressed', Number(b.dataset.index) === index)
    for (const path of host.querySelectorAll('[data-edge]'))
      path.classList.toggle('lit', Number(path.dataset.edge) === index)
    $('detail').innerHTML = `<h3>${esc(p.title)}</h3><p>${meta(p)}</p><div class="actions">
   ${index ? launch('以此为中心', 'center', 'network') : ''}${paperTools(index, 'node')}${urlButton(p)}</div>`
    $('detail').dataset.index = index
    sync()
  }
  function network(p) {
    view(
      'network',
      `<div class="heading"><h1>引文网络</h1><button class="choice" data-work="library">从文献库选择</button></div>
  <form class="filters" id="lookup"><input required maxlength="512" id="identifier" placeholder="输入 DOI、arXiv 编号或论文链接" value="${esc(p?.doi || p?.url)}"><button class="solid">${icon('search')}查询引文</button></form>
  <p class="hint">箭头从引用方指向被引用方。通过 OpenAlex 与 Semantic Scholar 查询，每侧最多展示 10 篇。</p>
  <div id="answer"><div class="blank">${icon('network')}<h2>从一篇论文出发</h2><p>查看它引用了谁，又有哪些后续工作引用了它。</p></div></div>`,
    )
    $('lookup').onsubmit = (e) => {
      e.preventDefault()
      const id = $('identifier').value.trim()
      lookup({ title: id, doi: /^https?:/i.test(id) ? '' : id, url: id })
    }
    if (p) lookup(p)
  }
  function lookup(p) {
    run(
      'citations',
      () => api.Citations(p),
      (g, el) => {
        nodes = [g.center, ...g.citations, ...g.references]
        el.innerHTML = `${g.warnings?.length ? `<p class="warning">${esc(g.warnings.join('。'))}</p>` : ''}
    <div id="detail"></div>${nodes.length === 1 ? '<p>数据源尚未返回相关论文。</p>' : graphView(g)}`
        node(0)
        if (nodes.length > 1) el.scrollIntoView({ block: 'start' })
      },
    )
  }
  function open(id) {
    if (id === 'pdf') pdf.open()
    if (id === 'idea') ideas.open()
    if (id === 'library') library()
    if (id === 'compare') compare([...selected.values()])
    if (id === 'network') network()
  }
  async function act(b) {
    const d = b.dataset,
      p = target(d)
    switch (d.work) {
      case 'close':
        return morph(close)
      case 'cancel':
        if (!job) return
        $(job.output).textContent = '已取消'
        cancel()
        return
      case 'library':
        return morph(library)
      case 'add':
        return edit()
      case 'edit':
        return edit(books[d.index])
      case 'remove':
        return panel(
          '移除这篇文献？',
          `<p>论文及笔记将移到本机回收目录。</p>${launch('确认移除', 'archive', 'trash')}`,
        )
      case 'archive':
        dialog.close()
        await api.RemoveBook(editing.id)
        selected.delete(key(editing.paper))
        return load()
      case 'save':
        if (saved.has(key(p)) && !p.abstract) return edit(saved.get(key(p)))
        await api.SaveBook({ paper: p })
        await load()
        toast('已收藏到个人文献库')
        return
      case 'pick':
        if (selected.has(key(p))) selected.delete(key(p))
        else if (selected.size >= 6) return toast('一次最多对比 6 篇论文')
        else selected.set(key(p), p)
        sync()
        return
      case 'read':
        return morph(() => compare([p]))
      case 'compare':
        return morph(() => open('compare'))
      case 'drop':
        selected.delete(key(reading[d.index]))
        reading.splice(d.index, 1)
        return compare(reading, $('question').value)
      case 'local':
        return analyze(false)
      case 'ai':
        return analyze(true)
      case 'export':
        if (await api.Export('json', JSON.stringify(answer, null, 2))) toast('已导出解读结果')
        return
      case 'graph':
        return morph(() => network(p))
      case 'node':
        return node(Number(d.index))
      case 'center':
        return morph(() => network(nodes[$('detail').dataset.index]))
    }
  }
  return { open, act, load, sync, close }
}
