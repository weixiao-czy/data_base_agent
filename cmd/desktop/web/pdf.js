import { attachReader, pageText } from './reader.js'
import { $, esc, icon } from './visual.js'
import { verdict } from './research.js'

export function pdfResults(r) {
  return `<p class="hint">模型阅读了第 ${esc(r.pages.join('、'))} 页 · ${esc(r.characters)} 字。点击页码核对原文。</p>
    ${r.warning ? '<p class="warning">' + esc(r.warning) + '</p>' : ''}
    ${r.findings
      .map(
        (
          f,
        ) => `<article class="entry idea-match"><button class="choice" data-page="${esc(f.page)}">第 ${esc(f.page)} 页</button>
    <p>${esc(f.answer)}</p>${verdict(f)}<blockquote>${esc(f.quote)}</blockquote></article>`,
      )
      .join('')}`
}

export function readingScope(pages, scope, n, selection) {
  if (scope === 'auto') return pages
  const chosen = scope === 'selection' ? selection : { page: n, text: pages[n - 1] }
  if (!chosen?.text) return []
  return Array.from({ length: chosen.page }, (_, i) => (i + 1 === chosen.page ? chosen.text : ''))
}

export function pdfPage({ api, view, run, panel, prefs, options, dialog, toast }) {
  const desk = $('pdfDesk')
  let reader,
    doc,
    selection,
    dirty = false,
    busy = false,
    saving = false,
    picking = false
  let page = 1,
    pages = []
  function setDirty(value) {
    if (dirty === value) return
    dirty = value
    $('pdfState').textContent = dirty ? '未保存' : ''
    api.SetPDFDirty(value).catch(toast)
  }
  async function pick() {
    if (busy || saving || picking) return
    picking = true
    try {
      const file = await api.OpenPDF()
      if (!file) return
      const bytes = Uint8Array.fromBase64
        ? Uint8Array.fromBase64(file.data)
        : Uint8Array.from(atob(file.data), (c) => c.charCodeAt(0))
      replace(new File([bytes], file.name, { type: 'application/pdf' }))
    } catch (e) {
      toast(e)
    } finally {
      picking = false
    }
  }
  async function save() {
    if (!doc || saving || desk.hidden) return
    saving = true
    $('savePDF').disabled = true
    $('pdfFrame').inert = true
    try {
      const data = await reader.exportData()
      if (await api.SavePDFCopy(data)) {
        setDirty(false)
        $('pdfState').textContent = '副本已保存'
        toast('批注已写入 PDF 副本，原文件未改动')
      }
    } catch (e) {
      toast(e)
    } finally {
      saving = false
      $('pdfFrame').inert = false
      $('savePDF').disabled = false
    }
  }
  function clear() {
    setDirty(false)
    doc = selection = reader = null
    pages = []
    page = 1
    desk.replaceChildren()
  }
  function replace(file) {
    if (busy || saving) return
    if (file && (!/\.pdf$/i.test(file.name) || file.size > 32 * 1024 ** 2 || !file.size))
      return toast('请选择 32 MiB 以内的 PDF')
    const proceed = () => {
      clear()
      mount()
      if (file) load(file)
    }
    if (!dirty) return proceed()
    panel(
      '仍有未保存的批注',
      `<p>放弃后将无法找回这些标记。可以先返回阅读器，另存带批注的 PDF 副本。</p>
    <div class="actions"><button class="solid" id="keepPDF">返回阅读器</button><button class="choice" id="dropPDF">放弃批注</button></div>`,
    )
    $('keepPDF').onclick = () => dialog.close()
    $('dropPDF').onclick = () => {
      dialog.close()
      proceed()
    }
  }
  function refreshScope() {
    $('pdfCurrent').textContent = '当前页 · ' + page
    $('pdfSelected').disabled = !selection
    $('pdfSelected').textContent = selection ? '选中文字 · ' + selection.page + ' 页' : '选中文字'
    const selected = $('pdfScope').value === 'selection' && selection
    $('pdfExcerpt').hidden = !selected
    $('pdfExcerpt').textContent = selected ? selection.text : ''
  }
  async function load(file) {
    busy = true
    $('pdfName').textContent = file.name
    $('pdfEmpty').hidden = true
    $('pdfArea').hidden = false
    $('pdfArea').classList.toggle('folded', desk.clientWidth < 776)
    $('savePDF').hidden = $('forgetPDF').hidden = false
    $('openPDF').disabled = $('savePDF').disabled = true
    $('pdfInfo').textContent = '正在本机打开…'
    try {
      const frame = $('pdfFrame')
      reader = await attachReader(frame, {
        save,
        pick,
        link: (url) => api.OpenLink(url).catch(toast),
        dirty: () => setDirty(true),
        page: (n) => {
          page = n
          refreshScope()
        },
        select: (n, text) => {
          if (!text || busy) return
          selection = { page: n, text }
          $('pdfScope').value = 'selection'
          refreshScope()
        },
      })
      const pdf = await reader.load(file)
      doc = pdf
      $('savePDF').disabled = false
      busy = false
      $('openPDF').disabled = false
      if (pdf.numPages > 500) {
        $('pdfInfo').textContent = '超过 500 页，仍可阅读与批注，暂不支持 AI 问答。'
        return
      }
      const permissions = await pdf.getPermissions()
      if (doc !== pdf) return
      if (permissions && !permissions.includes(frame.contentWindow.pdfjsLib.PermissionFlag.COPY)) {
        $('pdfInfo').textContent = '文档限制复制，已停用文字提取与 AI 问答。'
        return
      }
      let length = 0
      for (let i = 1; i <= pdf.numPages; i++) {
        if (doc !== pdf) return
        $('pdfInfo').textContent = `正在提取文字 · ${i} / ${pdf.numPages}`
        const text = await pageText(pdf, i).catch(() => '')
        if (doc !== pdf) return
        pages.push(text)
        length += Array.from(text).length
        if (length > 2000000) {
          $('pdfInfo').textContent = '超过 200 万字，请拆分文件后使用 AI。'
          return
        }
      }
      $('pdfInfo').textContent = length
        ? '选中文本即可针对那一段提问。仅在你确认后发送文字。'
        : '没有提取到文字。可直接看图和批注，AI 解读需要先做 OCR。'
      $('askPDF').inert = !length
      refreshScope()
    } catch (e) {
      if (doc) return toast(e)
      clear()
      mount()
      $('pdfError').textContent = '打开失败，请检查文件或更新 WebView2。' + String(e)
    } finally {
      if (!doc) busy = false
    }
  }
  async function ask(e) {
    e.preventDefault()
    const question = $('pdfQuestion').value.trim()
    if (!question || busy || !doc) return
    if (!prefs().has_key) return options()
    const snapshot = doc
    const mode = $('pdfScope').value
    const texts = readingScope(pages, mode, page, selection)
    if (!texts.length) return toast('本页没有可提取的文字，请换页或选择其他范围')
    try {
      const plan = await api.PreviewPDF(texts, question)
      if (snapshot !== doc || desk.hidden || dialog.open) return
      panel(
        '确认 AI 阅读范围',
        `<p>将向 ${esc(prefs().values.openai_model)} 发送下列问题和第 ${esc(plan.pages.join('、'))} 页的${mode === 'selection' ? '选中文字' : '文字'}（${plan.characters} 字）。生成后还会调用一次模型核查，可能产生费用。</p>
      <p>${esc(prefs().values.openai_base_url)}</p><p>${esc(question)}</p>
      <details><summary>查看发送的文字</summary><div class="pdf-disclosure">${plan.pages.map((n) => `<p>第 ${n} 页 · ${esc(texts[n - 1])}</p>`).join('')}</div></details>
      <button id="confirmPDF" class="solid">同意并开始阅读</button>`,
      )
      $('confirmPDF').onclick = async () => {
        dialog.close()
        if (doc !== snapshot) return
        busy = $('askPDF').inert = $('openPDF').disabled = $('forgetPDF').disabled = true
        try {
          await run(
            'pdf',
            () => api.AskPDF(texts, question, true),
            (r, el) => {
              el.innerHTML = `<h3>${esc(question)}</h3>` + pdfResults(r)
              el.parentElement.scrollTop = 0
            },
            'pdfAnswer',
          )
        } finally {
          busy = $('askPDF').inert = $('openPDF').disabled = $('forgetPDF').disabled = false
        }
      }
    } catch (err) {
      toast(err)
    }
  }
  function mount() {
    desk.innerHTML = `<div class="pdf-bar">
      <button class="quick" data-work="close" title="返回对话">${icon('back')}</button>
      <strong class="clip" id="pdfName">PDF 阅读</strong><small id="pdfState"></small>
      <button class="choice" id="openPDF">${icon('folder')}打开 PDF</button>
      <button hidden class="choice" id="savePDF">${icon('save')}另存副本</button>
      <button hidden class="quick" id="forgetPDF" title="关闭文件">${icon('x')}</button>
    </div>
    <div id="pdfEmpty">
      <div class="pdf-art">${icon('book')}</div>
      <h1>边读原文，边问 AI</h1>
      <p>在原页上高亮、写批注或手绘，再另存为 PDF 副本。</p>
      <button class="solid" id="pickPDF">${icon('folder')}选择本机 PDF</button>
      <p class="hint">32 MiB 以内 · 本地阅读与标注无需密钥</p>
      <p id="pdfError" class="warning" role="alert"></p>
    </div>
    <div id="pdfArea" hidden>
      <iframe id="pdfFrame" title="PDF 原文与批注" sandbox="allow-scripts allow-same-origin allow-modals"></iframe>
      <section id="pdfAI">
        <div class="pdf-caption">${icon('spark')}AI 解读<button class="quick" id="foldAI" title="收起解读">${icon('panel')}</button></div>
        <div class="pdf-stream">
          <div id="pdfAnswer" aria-live="polite">
            <h3>想先读懂哪一部分？</h3>
            ${['概括本文的核心贡献', '解释研究方法和实验设计', '有哪些局限或证据不足？'].map((q) => `<button class="pdf-example">${q}${icon('insert')}</button>`).join('')}
          </div>
        </div>
        <form id="askPDF" inert>
          <p id="pdfInfo" class="hint"></p>
          <select id="pdfScope" aria-label="解读范围"><option value="auto">全文智能选页</option><option id="pdfCurrent" value="page">当前页</option><option id="pdfSelected" disabled value="selection">选中文字</option></select>
          <blockquote hidden id="pdfExcerpt"></blockquote>
          <textarea rows="3" maxlength="1000" required id="pdfQuestion" placeholder="询问方法、数据或结论…"></textarea>
          <button class="solid">${icon('spark')}预览 AI 阅读范围</button>
        </form>
      </section>
      <button id="showAI" class="choice">${icon('spark')}AI 解读</button>
    </div>`
    $('pickPDF').onclick = $('openPDF').onclick = pick
    $('savePDF').onclick = save
    $('forgetPDF').onclick = () => replace(null)
    $('pdfScope').onchange = refreshScope
    $('askPDF').onsubmit = ask
    $('pdfAnswer').onclick = (e) => {
      const button = e.target.closest('button')
      if (button?.dataset.page)
        reader.jump(
          Number(button.dataset.page),
          button.closest('article').querySelector('blockquote').textContent,
        )
      if (button?.classList.contains('pdf-example')) {
        $('pdfQuestion').value = button.textContent.trim()
        $('pdfQuestion').focus()
      }
    }
    $('foldAI').onclick = () => $('pdfArea').classList.add('folded')
    $('showAI').onclick = () => $('pdfArea').classList.remove('folded')
  }
  function open() {
    if (!desk.hidden) return
    view('pdf', '')
    if (!desk.firstChild) mount()
    desk.hidden = false
    if (reader) requestAnimationFrame(() => reader?.resize())
  }
  function hide() {
    if (!desk.hidden && busy && doc) $('pdfAnswer').textContent = '本次解读已取消'
    desk.hidden = true
  }
  window.addEventListener('keydown', (e) => {
    if (!desk.hidden && !dialog.open && (e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 's') {
      e.preventDefault()
      save()
    }
  })
  return { open, hide }
}
