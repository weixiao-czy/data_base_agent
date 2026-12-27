import { $, esc, icon } from './visual.js'
import { paperTools, sourceList, urlButton, meta } from './research.js'

const example = {
  idea: '能否在检索增强生成（RAG）中加入引用核验，减少医学问答中的幻觉？',
  terms:
    'retrieval augmented generation medical question answering\ncitation verification hallucination',
}

export function ideaForm(draft) {
  return `<div class="heading"><h1>Idea 查重</h1>
    <button class="quick" id="ideaExample">${icon('insert')}试用示例</button></div>
    <form id="ideaForm" class="idea-form">
      <label for="ideaDraft">你的研究想法 <small>本地初筛</small></label>
      <textarea id="ideaDraft" required rows="3" maxlength="2000" placeholder="想解决什么问题？你打算用什么新方法，在哪个场景验证？">${esc(draft.idea)}</textarea>
      <label for="ideaTerms">公开检索词 <small>每行一组，最多 3 组</small></label>
      <textarea id="ideaTerms" required rows="2" maxlength="604" placeholder="例如 retrieval augmented generation&#10;建议用英文，分别检索方法与场景">${esc(draft.terms)}</textarea>
      <div class="idea-foot"><p>仅检索词会发给论文数据库。想法留在本机，AI 分析需另行确认。</p>
      <button class="solid" type="submit">${icon('search')}查找相似论文</button></div>
    </form>
    <div id="answer" aria-live="polite"></div>`
}

export function matchList(report) {
  const coverage = report.queries
    .map(
      (q) =>
        `<div><b>${esc(q.query)}</b> · ${esc(q.count)} 篇 ${esc(q.warning)}${sourceList(q.sources)}</div>`,
    )
    .join('')
  const matches = report.matches
    .map(
      (m, i) => `<article class="entry idea-match">
    <h3>${i + 1}. ${esc(m.paper.title)}</h3>
    <p>${meta(m.paper)}${m.paper.venue ? ' · ' + esc(m.paper.source) : ''}</p>
    <div class="tags">${m.overlap.map((term) => `<span>${esc(term)}</span>`).join('')}</div>
    <blockquote><b>${esc(m.field)}原文</b> ${esc(m.evidence)}</blockquote>
    ${m.unverified.length ? `<p>未匹配到的术语 · ${esc(m.unverified.join('、'))}</p>` : ''}
    <details><summary>核对检索词与摘要</summary><p>${esc(m.queries.join(' / '))}</p>
    <p>${esc(m.paper.abstract || '该来源未提供摘要，请核对全文。')}</p></details>
    <div class="actions">${paperTools(i, 'idea')}${urlButton(m.paper)}</div></article>`,
    )
    .join('')
  return `<div class="heading"><h2>创新性初筛</h2><button class="choice" id="exportIdea">${icon('save')}导出报告</button></div>
    <details class="coverage"><summary>去重后 ${report.total} 篇候选 · 展示 ${report.matches.length} 篇 · 检索范围${report.queries.some((q) => q.warning) ? '（部分检索未完成）' : ''}</summary>${coverage}</details>
    <p class="hint">${esc(report.warning)}</p>
    <section class="idea-next"><h3>下一步怎么验证</h3>
    ${report.suggestions.map((s) => '<p>' + esc(s) + '</p>').join('')}
    ${matches ? '<button class="choice" id="reviewIdea">' + icon('spark') + 'AI 创新性分析</button>' : ''}</section>
    <div id="reviewResult" aria-live="polite"></div>${matches}`
}

export function reviewView(review, papers) {
  return `<div class="idea-review"><h2>AI 创新性分析</h2>
    <p class="hint">以下是待验证的假设。引句已与对应摘要比对，推论请核对全文。</p>
    ${review.warning ? '<p class="warning">' + esc(review.warning) + '</p>' : ''}
    ${review.findings
      .map(
        (f) => `<article class="entry idea-match">
      <h3>${esc(papers[f.index - 1]?.title)}</h3>
      <p><b>已有工作</b>　${esc(f.overlap)}</p><p><b>可能差异</b>　${esc(f.difference)}</p>
      <blockquote>${esc(f.quote)}</blockquote>
      <p><b>创新假设</b>　${esc(f.hypothesis)}</p><p><b>验证方案</b>　${esc(f.test)}</p>
    </article>`,
      )
      .join('')}</div>`
}

// Keep drafts and results in memory when opening a paper or visiting another tool.
export function ideaPage({ api, view, sync, run, toast, panel, dialog, options, prefs }) {
  let draft = { idea: '', terms: '' },
    report,
    review,
    reviewed,
    snapshot
  const paper = (i) => report?.matches[i]?.paper
  function open() {
    view('idea', ideaForm(draft))
    const form = $('ideaForm')
    $('ideaExample').hidden = Boolean(draft.idea || draft.terms)
    form.oninput = () => {
      draft = { idea: $('ideaDraft').value, terms: $('ideaTerms').value }
      $('ideaExample').hidden = Boolean(draft.idea || draft.terms)
      report = review = reviewed = null
      $('answer').replaceChildren()
    }
    $('ideaExample').onclick = () => {
      draft = { ...example }
      open()
    }
    form.onsubmit = async (event) => {
      event.preventDefault()
      const queries = draft.terms
        .split(/\r?\n/)
        .map((s) => s.trim())
        .filter(Boolean)
      if (
        !draft.idea.trim() ||
        !queries.length ||
        queries.length > 3 ||
        queries.some((q) => [...q].length > 200)
      )
        return toast('请填写想法和 1–3 组检索词，每组最多 200 字')
      const request = { idea: draft.idea.trim(), queries }
      report = review = reviewed = null
      form.inert = true
      try {
        await run(
          'idea',
          () => api.CheckIdea(request),
          (result) => {
            snapshot = request
            report = result
            review = reviewed = null
            render()
            $('answer').scrollIntoView({ block: 'start' })
          },
        )
      } finally {
        form.inert = false
      }
    }
    if (report) render()
  }
  function render() {
    $('answer').innerHTML = matchList(report)
    sync()
    if (review) $('reviewResult').innerHTML = reviewView(review, reviewed)
    $('exportIdea').onclick = async () => {
      try {
        if (
          await api.Export(
            'json',
            JSON.stringify({ input: snapshot, report, review, reviewed }, null, 2),
          )
        )
          toast('已导出报告，含原始想法，请妥善保管')
      } catch (err) {
        toast(err)
      }
    }
    if ($('reviewIdea')) $('reviewIdea').onclick = confirmReview
  }
  function confirmReview() {
    const papers = report.matches
      .map((m) => m.paper)
      .filter((p) => {
        const n = [...(p.abstract || '').trim()].length
        return n >= 8 && n <= 12000 && [...p.title].length <= 1000
      })
    if (!papers.length) return toast('未取得可核对的摘要，请调整检索词')
    if (!prefs().has_key) return options()
    panel(
      '确认发送给模型',
      `<p>将把上方完整想法和勾选论文的标题、摘要发送给 ${esc(prefs().values.openai_model)}，可能产生费用。请选择 1–5 篇。</p>
      <p>${esc(prefs().values.openai_base_url)}</p>
      <form id="consent">${papers.map((p, i) => `<label class="check"><input type="checkbox" value="${i}" ${i < 3 ? 'checked' : ''}>${esc(p.title)}</label>`).join('')}
      <button class="solid">同意并开始分析</button></form>`,
    )
    $('consent').onsubmit = async (event) => {
      event.preventDefault()
      const chosen = [...event.target.querySelectorAll(':checked')].map((el) => papers[el.value])
      if (!chosen.length || chosen.length > 5) return toast('请选 1–5 篇有摘要的论文')
      dialog.close()
      const form = $('ideaForm')
      review = reviewed = null
      const button = $('reviewIdea')
      form.inert = button.disabled = true
      try {
        await run(
          'review',
          () => api.ReviewIdea({ idea: snapshot.idea, papers: chosen }),
          (result, el) => {
            review = result
            reviewed = chosen
            el.innerHTML = reviewView(review, chosen)
            el.scrollIntoView({ block: 'start' })
          },
          'reviewResult',
        )
      } finally {
        form.inert = button.disabled = false
      }
    }
  }
  return { open, paper }
}
