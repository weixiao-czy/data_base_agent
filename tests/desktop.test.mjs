import test from 'node:test'
import { themedMap } from '../cmd/desktop/web/visual.js'
import assert from 'node:assert/strict'
import { initial, next, accept, Branches, requestTopic } from '../cmd/desktop/web/turn.js'
import { conversation, settings, exportContent } from '../cmd/desktop/web/render.js'

import { graphView, reportView, editor, libraryRow } from '../cmd/desktop/web/research.js'
import { ideaForm, matchList, reviewView } from '../cmd/desktop/web/idea.js'

test('idea drafts, retrieved papers, source failures and model responses are escaped', () => {
  const bad = '</textarea><img onerror=alert(1)>'
  const paper = { title: bad, authors: [], source: bad, abstract: bad }
  const report = {
    total: 1,
    warning: bad,
    suggestions: [bad],
    queries: [{ query: bad, sources: [{ name: bad, warning: bad, count: 1 }], warning: bad }],
    matches: [{ paper, overlap: [bad], unverified: [bad], evidence: bad, queries: [bad] }],
  }
  const markup = matchList(report)
  assert.match(markup, /部分检索未完成/)
  assert.match(markup, /data-group="idea"/)
  assert.match(markup, /AI 创新性分析/)
  assert.doesNotMatch(matchList({ ...report, matches: [] }), /id="reviewIdea"/)
  const review = reviewView({ findings: [{ index: 1, quote: bad, test: bad }] }, [paper])
  for (const content of [markup, review, ideaForm({ idea: bad, terms: bad })]) {
    assert.doesNotMatch(content, /<img/)
    assert.match(content, /&lt;img/)
  }
})

test('settings distinguish local rules from saved credentials for each provider', () => {
  const local = settings({ values: {} })
  assert.match(local, /当前使用本地规则/)
  assert.match(local, /未配置 SciMaster 密钥/)
  assert.doesNotMatch(local, /已从本机配置读取/)
  const saved = settings({ values: {}, has_key: true, has_sci: true })
  assert.match(saved, /已从本机配置读取模型密钥/)
  assert.match(saved, /已从本机配置读取 SciMaster 密钥/)
  assert.match(saved, /明文保存在本机/)
  assert.doesNotMatch(saved, /当前使用本地规则/)
})

function question(key = '1') {
  return {
    question: {
      body: '选择方向',
      options: [
        { key, label: '方法' },
        { key: 'B', label: '评估' },
      ],
    },
  }
}
test('skip, clarify, adjust and retain the plan after map generation', () => {
  const c = initial()
  assert.equal(next(c, 'retrieval', '', 2).action, 'restate')
  accept(c, 'restate', question())
  assert.equal(next(c, '1', '', 2).action, 'probe')
  accept(c, 'probe', question('A'))
  assert.equal(next(c, 'a', '', 2).key, 'A')
  accept(c, 'probe', question('A'))
  assert.equal(next(c, 'B', '', 2).action, 'plan')
  accept(c, 'plan', { card: {} })
  assert.equal(next(c, '改用开放数据', '', 2).action, 'plan')
  assert.match(c.history.at(-1).content, /开放数据/)
  accept(c, 'map', { map: { stats: { total_papers: 3, total_topics: 2 }, path: 'D:/maps/x.html' } })
  assert.equal(c.stage, 'plan')
  assert.equal(next(c, '确认', '', 2).action, 'search')
  const d = initial()
  next(d, 'topic', '', 2)
  accept(d, 'restate', question())
  assert.equal(next(d, '跳过', '', 2).action, 'plan')
  assert.equal(d.focus, 'topic')
})
test('a stored question shows the actual responder even after changing settings', () => {
  const c = initial()
  accept(c, 'restate', { question: { ...question().question, warning: 'fallback' } })
  assert.match(conversation(c), /本地规则 · 模板提问/)
  accept(c, 'probe', question())
  assert.match(conversation(c), /模型生成/)
  assert.match(conversation(c), /本地规则 · 模板提问/)
})
test('only the chosen speculative answer survives', async () => {
  const c = initial()
  next(c, 'topic', '', 2)
  accept(c, 'probe', question('A'))
  const cancelled = [],
    requests = []
  const branches = new Branches({
    async Run(r) {
      requests.push(r)
      return r.history.at(-1).content
    },
    CancelJob(id) {
      cancelled.push(id)
    },
  })
  branches.start(c, { has_key: true, values: { prefetch: true, max_rounds: 2 } })
  assert.equal(await branches.take('B'), 'B')
  assert.deepEqual(cancelled, [requests[0].id])
  assert.equal(branches.take('B'), undefined)
  assert.equal(c.history.at(-1).role, 'agent')
})
test('untrusted paper metadata renders as text', () => {
  const c = initial()
  c.search_results = [{ title: '<img src=x>', url: '" onclick="alert(1)', abstract: '<script>' }]
  const html = conversation(c, false)
  assert.doesNotMatch(html, /<img|<script| onclick="/)
})
test('citation direction and node indices preserve the provider mapping', () => {
  const paper = { title: '<test value="unsafe">', year: '2020' }
  const html = graphView({ center: paper, references: [paper], citations: [paper, paper] })
  assert.doesNotMatch(html, /<test/)
  assert.equal(html.match(/data-edge=/g).length, 3)
  assert.match(html, /left:0%[^>]+data-index="1"/)
  assert.match(html, /left:74%[^>]+data-index="3"/)
})
test('matrix exposes evidence, handles gaps, and escapes model and book fields', () => {
  const x = '</textarea><script>alert(1)</script>'
  const book = {
    paper: { title: x, authors: [x] },
    tags: [x],
    status: 'read',
    note: x,
    added_at: '2026-01-01',
  }
  const report = {
    rows: [{ index: 1, title: x, excerpt: x, method: { text: x, quote: x } }],
    comparisons: [{ text: x, sources: [{ quote: x, index: 1 }] }],
    mode: 'ai',
    warning: x,
  }
  const html = reportView(report, x)
  assert.match(html, /核对原句/)
  assert.match(html, /没有可核对的依据/)
  assert.doesNotMatch(html + editor(book) + libraryRow(book, 0), /<script>/)
  assert.doesNotMatch(reportView({ ...report, mode: 'local' }, ''), /AI 证据矩阵/)
})
test('map appearance is scoped to trusted palette values and preserves the payload', () => {
  const doc = '<html lang="zh-CN"><body>$& &lt;title&gt;</body></html>'
  const html = themedMap(doc, {
    getPropertyValue: (name) => (name === '--canvas' ? '#abcdef' : '"><script>bad()</script>'),
  })
  assert.match(html, /data-desktop style="--bg:#abcdef;/)
  assert.doesNotMatch(html, /<script>/)
  assert.equal(html.slice(html.indexOf('<body>')), doc.slice(doc.indexOf('<body>')))
})
test('the assistant mark and text reveal preserve untrusted turn text', () => {
  const c = initial()
  c.messages.push({ role: 'agent', content: '<button data-work="save">paper</button>' })
  const chat = conversation(c, false)
  assert.match(chat, /class="reply">&lt;button/)
  assert.doesNotMatch(chat, /data-work="save"/)
})
import { readingScope, pdfResults } from '../cmd/desktop/web/pdf.js'
import { verdict } from '../cmd/desktop/web/research.js'
test('review states and PDF references are escaped and keep original page numbers', () => {
  const pages = ['alpha', 'beta', 'gamma']
  assert.deepEqual(readingScope(pages, 'page', 2), ['', 'beta'])
  assert.deepEqual(readingScope(pages, 'selection', 1, { page: 3, text: 'gam' }), ['', '', 'gam'])
  assert.deepEqual(readingScope(pages, 'auto', 1), pages)
  assert.equal(verdict({ status: '<img>' }), '')
  const bad = '<img onerror=alert(1)>'
  const html = pdfResults({
    pages: [7],
    characters: 250,
    findings: [{ page: 7, quote: bad, answer: bad, status: 'inference', reason: bad }],
  })
  assert.match(html, /data-page="7"/)
  assert.match(html, /推论/)
  assert.doesNotMatch(html, /<img/)
  assert.match(matchList({ queries: [], matches: [], suggestions: [], total: 0 }, true), /返回首轮/)
})

test('mentor and peer review render only escaped text with linked anchors', () => {
  const bad = '<img onerror=alert(1)>'
  const insight = { text: bad, quote: bad, reason: bad, status: 'inference' }
  const html = reportView(
    {
      perspective: 'reviewer',
      rows: [{ index: 1, title: bad, insight, next: insight }],
      mode: 'ai',
      comparisons: [],
    },
    '',
  )
  assert.match(html, /同行质疑/)
  assert.match(html, /建议补验/)
  assert.doesNotMatch(html, /<img/)
  const panel = reviewView(
    {
      findings: [{ index: 1, quote: bad }],
      panel: [
        { kind: 'gap', indices: [1], text: bad, reason: bad },
        { kind: 'search', indices: [4], text: 'unlinked' },
      ],
    },
    [{ title: bad }],
  )
  assert.match(panel, /研究空白/)
  assert.doesNotMatch(panel, /<img|unlinked/)
})

test('rule fallback and actual query survive the transition to results', () => {
  const c = initial()
  const card = {
    suggested_keywords: {},
    search_plan: { suggested_queries: ['topic A', 'topic B'] },
  }
  accept(c, 'plan', { card, warning: '<img>回退' })
  let html = conversation(c)
  assert.match(html, /本地规则/)
  assert.match(html, /id="searchQuery"/)
  assert.match(html, /data-query-index="1"/)
  assert.doesNotMatch(html, /<img>/)
  accept(c, 'search', { papers: [], query_used: 'topic B <img>' })
  html = conversation(c)
  assert.match(html, /实际检索词 · topic B &lt;img&gt;/)
  assert.doesNotMatch(html, /id="searchQuery"/)
  next(c, 'another topic', 'restate', 1)
  assert.equal(c.plan_warning + c.query_used, '')
})

import { updateView } from '../cmd/desktop/web/update.js'

test('only offer restart after verification and escape update errors', () => {
  const view = (phase) =>
    updateView(
      {
        phase,
        info: { latest: 'v2.10.0', available: true, size: 1048576 },
        error: '<img onerror=alert(1)>',
        progress: 42,
      },
      'v2.5.0',
    )
  assert.match(view('available'), /下载更新 · 1.0 MB/)
  assert.match(view('downloading'), /42%/)
  assert.match(view('ready'), /重启并更新/)
  for (const phase of ['current', 'failed', 'available', 'checking', 'downloading'])
    assert.doesNotMatch(view(phase), /runUpdate|<img/)
  assert.match(view('failed'), /&lt;img/)
})

test('exports preserve plan fields, result numbering and BibTeX separators', () => {
  const plan_card = { research_interest: '城市绿地', suggested_keywords: {}, search_plan: {} }
  const search_results = [
    { title: 'A', bibtex: '@article{a}' },
    { title: 'B' },
    { title: 'C', bibtex: '@article{c}' },
  ]
  const exportAs = (action) => exportContent(action, { plan_card, search_results })
  assert.deepEqual(exportAs('export-plan'), ['txt', '研究兴趣 · 城市绿地'])
  assert.deepEqual(exportAs('export-json'), ['json', JSON.stringify(plan_card, null, 2)])
  assert.deepEqual(exportAs('export-bib'), ['bib', '@article{a}\n\n@article{c}'])
  assert.deepEqual(exportAs('export-results'), [
    'txt',
    '[1] A\n@article{a}\n\n[2] B\n\n[3] C\n@article{c}',
  ])
})

test('direct search during clarification keeps the original topic and maps the actual query', () => {
  for (const stage of ['confirm', 'probe']) {
    const c = initial()
    assert.equal(next(c, '原始主题', '', 4).action, 'restate')
    accept(c, stage === 'confirm' ? 'restate' : 'probe', question('A'))
    assert.match(conversation(c), /data-action="direct"/)
    assert.doesNotMatch(conversation(c), /data-action="map"/)
    const step = next(c, 'edited terms', 'search', 4)
    assert.equal(step.action, 'search')
    const query = requestTopic(c, step.action)
    assert.equal(query, 'edited terms')
    accept(c, 'search', { papers: [{ title: 'Study' }], query_used: query })
    assert.match(conversation(c), /data-action="map"/)
    assert.equal(next(c, '生成文献地图', 'map', 4).action, 'map')
    assert.equal(requestTopic(c, 'map'), 'edited terms')
    accept(c, 'map', { map: { stats: { total_papers: 1, total_topics: 1 }, path: 'map.html' } })
    assert.equal(c.topic, '原始主题')
    assert.equal(c.stage, 'results')
    assert.equal(c.search_results.length, 1)
    assert.equal(next(c, '结束', 'finish', 4).action, 'finish')
    assert.equal(c.query_used, query)
  }
})
