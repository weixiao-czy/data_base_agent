import { $, esc, icon } from './visual.js'
import { verdict } from './research.js'

export function pageHits(pages, query) {
  const term = query.trim().toLowerCase()
  return pages.flatMap((text, i) => (!term || text.toLowerCase().includes(term) ? [i + 1] : []))
}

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

export function pdfPage({ api, view, run, panel, prefs, options, dialog, toast }) {
  let doc,
    number = 1,
    filter = '',
    question = '',
    result
  function reset(next) {
    doc = next
    number = 1
    filter = question = ''
    result = null
    open()
  }
  function open() {
    view(
      'pdf',
      `<div class="heading"><h1>PDF 阅读</h1>
    <button class="solid" id="openPDF">${icon('folder')}${doc ? '更换文件' : '打开 PDF'}</button></div>
    ${
      doc
        ? `<div class="heading"><strong>${esc(doc.name)}</strong><button class="quick" id="forgetPDF">关闭文件</button></div>
    ${doc.warning ? '<p class="warning">' + esc(doc.warning) + '</p>' : ''}
    <div class="filters"><input id="pdfFilter" type="search" aria-label="全文搜索" placeholder="搜索全文，筛选包含关键词的页" value="${esc(filter)}">
    <span id="pageCount"></span><button class="choice" id="prevPDF" aria-label="上一页">‹</button><select id="pageSelect" aria-label="页码"></select><button class="choice" id="nextPDF" aria-label="下一页">›</button></div>
    <article id="pdfText" tabindex="0"></article>
    <form id="askPDF" class="ask"><textarea rows="2" maxlength="1000" required id="pdfQuestion" placeholder="问论文中的实验、数据或结论。长文会根据问题选页，建议包含原文术语。">${esc(question)}</textarea>
    <div class="actions"><button class="solid">${icon('spark')}预览 AI 阅读范围</button></div></form>
    <div id="pdfAnswer" aria-live="polite"></div>`
        : `<div class="blank">${icon('book')}<h2>带着问题读原文</h2><p>打开文字型 PDF，逐页阅读或搜索全文。</p><p>文件在本机解析，确认后才向模型发送所选页的文字和问题。</p><p>暂不支持扫描件识别。文件上限 32 MiB，最多 500 页。</p></div>`
    }`,
    )
    const btn = $('openPDF')
    btn.onclick = async () => {
      btn.disabled = true
      try {
        const d = await api.OpenPDF()
        if (d && btn.isConnected) reset(d)
      } catch (e) {
        toast(e)
      } finally {
        btn.disabled = false
      }
    }
    if (!doc) return
    $('forgetPDF').onclick = () => reset(null)
    const select = $('pageSelect'),
      text = $('pdfText'),
      search = $('pdfFilter'),
      form = $('askPDF')
    function show(n, highlight) {
      number = n
      const content = doc.pages[n - 1] || ''
      select.value = String(n)
      $('prevPDF').disabled = select.selectedIndex <= 0
      $('nextPDF').disabled = select.selectedIndex < 0 || select.selectedIndex + 1 >= select.length
      text.textContent = n ? content || '本页没有可提取的文字。' : '未找到匹配页'
      text.scrollTop = 0
      if (highlight) {
        const start = content.toLowerCase().indexOf(highlight.toLowerCase())
        if (start < 0) return
        const mark = document.createElement('mark')
        mark.textContent = content.slice(start, start + highlight.length)
        text.replaceChildren(content.slice(0, start), mark, content.slice(start + highlight.length))
        text.scrollTop = mark.offsetTop - 35
      }
    }
    function update() {
      filter = search.value
      const hits = pageHits(doc.pages, filter)
      $('pageCount').textContent = hits.length + ' / ' + doc.pages.length + ' 页'
      select.replaceChildren(...hits.map((n) => new Option('第 ' + n + ' 页', n)))
      show(hits.includes(number) ? number : hits[0] || 0, filter.trim())
    }
    update()
    select.onchange = () => show(Number(select.value), filter.trim())
    $('prevPDF').onclick = () =>
      show(Number(select.options[select.selectedIndex - 1].value), filter.trim())
    $('nextPDF').onclick = () =>
      show(Number(select.options[select.selectedIndex + 1].value), filter.trim())
    search.oninput = update
    $('pdfQuestion').oninput = (e) => {
      question = e.target.value
      result = null
      $('pdfAnswer').replaceChildren()
    }
    const output = $('pdfAnswer')
    if (result) output.innerHTML = pdfResults(result)
    output.onclick = (e) => {
      const n = Number(e.target.dataset.page)
      if (n && doc.pages[n - 1]) {
        search.value = ''
        update()
        show(n, e.target.closest('article').querySelector('blockquote').textContent)
        text.scrollIntoView({ block: 'center' })
      }
    }
    form.onsubmit = async (e) => {
      e.preventDefault()
      if (!question.trim()) return toast('请先输入问题')
      if (!prefs().has_key) return options()
      const q = question,
        pages = doc.pages
      try {
        const plan = await api.PreviewPDF(pages, q)
        if (!form.isConnected || q !== question) return
        panel(
          '确认 AI 阅读范围',
          `<p>将向 ${esc(prefs().values.openai_model)} 发送问题和第 ${esc(plan.pages.join('、'))} 页的文字（共 ${esc(plan.characters)} 字）。生成后再调用一次模型核查，可能产生费用。</p><p>${esc(prefs().values.openai_base_url)}</p>
        <p>仅分析上述范围，长文可能省略部分内容。请确认材料可发送给该服务。</p><button id="confirmPDF" class="solid">同意并开始阅读</button>`,
        )
        $('confirmPDF').onclick = async () => {
          dialog.close()
          form.inert = btn.disabled = $('forgetPDF').disabled = true
          result = null
          try {
            await run(
              'pdf',
              () => api.AskPDF(pages, q, true),
              (r, el) => {
                result = r
                el.innerHTML = pdfResults(r)
                el.scrollIntoView({ block: 'start' })
              },
              'pdfAnswer',
            )
          } finally {
            form.inert = btn.disabled = false
            if (form.isConnected) $('forgetPDF').disabled = false
          }
        }
      } catch (err) {
        toast(err)
      }
    }
  }
  return { open }
}
