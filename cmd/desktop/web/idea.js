import { $, esc, icon } from './visual.js'
import { morph } from './motion.js'
import { paperTools, sourceList, urlButton, meta, verdict } from './research.js'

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

export function matchList(report, second = false) {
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
  return `<div class="heading"><h2>${second ? '反驳检索 · 新候选' : '创新性初筛'}</h2><button class="choice" id="exportIdea">${icon('save')}导出报告</button></div>
    <details class="coverage"><summary>去重后 ${report.total} 篇候选 · 展示 ${report.matches.length} 篇 · 检索范围${report.queries.some((q) => q.warning) ? '（部分检索未完成）' : ''}</summary>${coverage}</details>
    <p class="hint">${esc(report.warning)}</p>
    <section class="idea-next"><h3>下一步怎么验证</h3>
    ${report.suggestions.map((s) => '<p>' + esc(s) + '</p>').join('')}
    <div class="actions"><button class="solid" id="counter">${icon('search')}${second ? '调整反驳检索' : '寻找反例'}</button>
    ${second ? '<button class="choice" id="original">返回首轮</button>' : ''}
    ${matches ? '<button class="choice" id="reviewIdea">' + icon('spark') + 'AI 创新性分析</button>' : ''}</div></section>
    <div id="counterProgress" aria-live="polite"></div>
    <div id="reviewResult" aria-live="polite"></div>${matches}`
}

const panelLabels = {
  contribution: '最小贡献',
  gap: '研究空白',
  objection: '审稿人质疑',
  feasibility: '预实验与可行性',
  experiment: '对照与消融',
  search: '寻找反例的检索词',
}

function peerReview(review) {
  if (!review.panel?.length) return ''
  const items = Object.entries(panelLabels)
    .map(([kind, label]) => {
      const item = review.panel.find((x) => x.kind === kind)
      if (!item) return ''
      const anchors = item.indices
        .map((n) => review.findings.find((f) => f.index === n))
        .filter(Boolean)
      if (!anchors.length) return ''
      return `<article class="guide"><h4>${label}</h4><p>${esc(item.text)}</p>
 <details><summary>核对依据 ${anchors.map((f) => '[' + esc(f.index) + ']').join(' ')}</summary><p>${esc(item.reason)}</p>
 ${anchors.map((f) => `<blockquote>[${esc(f.index)}] ${esc(f.quote)}</blockquote>`).join('')}</details></article>`
    })
    .join('')
  return `<h3 class="guide-title">模拟同行评审</h3><div class="guides">${items}</div><h3 class="guide-title">逐篇核对</h3>`
}

export function reviewView(review, papers) {
  return `<div class="idea-review"><h2>AI 创新性分析</h2>
    <p class="hint">以下是待验证的假设。引句已与对应摘要比对，推论请核对全文。</p>
    ${review.warning ? '<p class="warning">' + esc(review.warning) + '</p>' : ''}
    ${peerReview(review)}
    ${review.findings
      .map(
        (f) => `<article class="entry idea-match">
      <h3>[${esc(f.index)}] ${esc(papers[f.index - 1]?.title)}</h3>
      <p><b>已有工作</b>　${esc(f.overlap)}</p>${f.difference ? '<p><b>可能差异</b>　' + esc(f.difference) + '</p>' : ''}
      ${verdict(f)}
      <blockquote>${esc(f.quote)}</blockquote>
      ${!f.hypothesis && f.proposal?.status === 'insufficient' ? `<p class="hint">实验提案未通过复核 · ${esc(f.proposal.reason)}</p>` : ''}
      ${f.hypothesis ? '<p><b>创新假设</b>　' + esc(f.hypothesis) + '</p><p><b>验证方案</b>　' + esc(f.test) + '</p>' + verdict(f.proposal || {}) : ''}
    </article>`,
      )
      .join('')}</div>`
}

// Keep drafts and results in memory when opening a paper or visiting another tool.
export function ideaPage({ api, view, sync, run, toast, panel, dialog, options, prefs }) {
  let draft = { idea: '', terms: '' },
    report,
    original,
    second,
    reviews = new Map(),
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
      report = original = second = review = reviewed = null
      reviews.clear()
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
      report = original = second = review = reviewed = null
      reviews.clear()
      form.inert = true
      try {
        await run(
          'idea',
          () => api.CheckIdea(request),
          (result) => {
            snapshot = request
            original = report = result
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
  function switchReport(next) {
    morph(() => {
      report = next
      ;({ review, reviewed } = reviews.get(next) || {})
      render()
      $('answer').scrollIntoView({ block: 'start' })
    })
  }
  async function counter() {
    const seed = { queries: snapshot.queries, papers: original.matches.map((m) => m.paper) }
    const anchor = $('counter')
    const terms = second ? second.queries.map((q) => q.query) : await api.PreviewCounter(seed)
    if (!anchor.isConnected) return
    panel(
      '寻找能推翻创新主张的工作',
      `<p>换一组词查找可能已实现相同思路的研究。只向数据库发送下列 1–3 组词，每行一组。首轮已展示的论文会被排除。</p>
    <form id="counterForm"><textarea rows="5" required maxlength="604">${esc(terms.join('\n'))}</textarea><button class="solid">确认并检索</button></form>`,
    )
    $('counterForm').onsubmit = async (e) => {
      e.preventDefault()
      const queries = e.target
        .querySelector('textarea')
        .value.split(/\r?\n/)
        .map((s) => s.trim())
        .filter(Boolean)
      dialog.close()
      const form = $('ideaForm'),
        buttons = anchor.parentElement
      form.inert = buttons.inert = true
      try {
        await run(
          'counter',
          () => api.CounterSearch({ seed, idea: snapshot.idea, queries }),
          (r) => {
            reviews.delete(second)
            second = r
            switchReport(r)
          },
          'counterProgress',
        )
      } finally {
        form.inert = buttons.inert = false
      }
    }
  }
  function render() {
    $('answer').innerHTML = matchList(report, report === second)
    $('counter').onclick = () => counter().catch(toast)
    if ($('original')) $('original').onclick = () => switchReport(original)
    else if (second) {
      $('counter').textContent = '查看反驳检索'
      $('counter').onclick = () => switchReport(second)
    }
    sync()
    if (review) $('reviewResult').innerHTML = reviewView(review, reviewed)
    $('exportIdea').onclick = async () => {
      try {
        if (
          await api.Export(
            'json',
            JSON.stringify(
              {
                input: snapshot,
                report: original,
                ...reviews.get(original),
                counter: second,
                counterReview: reviews.get(second),
              },
              null,
              2,
            ),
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
      `<p>将把完整想法和勾选论文的标题、摘要发送给 ${esc(prefs().values.openai_model)}，生成与复核通常调用两次，可能产生费用。请选择 1–5 篇。</p>
      <p>${esc(prefs().values.openai_base_url)}</p>
      <form id="consent">
      <label class="check depth"><input id="deepReview" type="checkbox">深度评审 · 额外调用一次模型</label>
      <p class="hint">把想法和匹配的引句再发给同一模型，模拟审稿质疑，设计对照实验和反例检索。检索词不会自动发送。</p>
      ${papers.map((p, i) => `<label class="check"><input type="checkbox" value="${i}" ${i < 3 ? 'checked' : ''}>${esc(p.title)}</label>`).join('')}
      <button class="solid">同意并开始分析</button></form>`,
    )
    $('consent').onsubmit = async (event) => {
      event.preventDefault()
      const depth = $('deepReview').checked ? 'deep' : 'quick'
      const chosen = [
        ...event.target.querySelectorAll('input[type=checkbox]:checked:not(#deepReview)'),
      ].map((el) => papers[el.value])
      if (!chosen.length || chosen.length > 5) return toast('请选 1–5 篇有摘要的论文')
      dialog.close()
      const form = $('ideaForm')
      review = reviewed = null
      const button = $('reviewIdea')
      const controls = button.parentElement
      form.inert = controls.inert = true
      try {
        await run(
          'review',
          () => api.ReviewWithDepth({ idea: snapshot.idea, papers: chosen }, depth),
          (result, el) => {
            review = result
            reviewed = chosen
            reviews.set(report, { review, reviewed })
            el.innerHTML = reviewView(review, chosen)
            el.scrollIntoView({ block: 'start' })
          },
          'reviewResult',
        )
      } finally {
        form.inert = controls.inert = false
      }
    }
  }
  return { open, paper }
}
