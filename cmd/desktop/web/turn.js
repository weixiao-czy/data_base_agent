// State belongs to a single conversation. Commit a turn only after the backend returns.
export function initial() {
  return {
    id: crypto.randomUUID(),
    title: '新对话',
    messages: [],
    stage: 'start',
    history: [],
    round: 0,
  }
}
export function requestTopic(c, action, edited) {
  if (action === 'map') return c.query_used || c.topic
  if (action === 'search')
    return (
      edited ??
      c.query_draft ??
      c.plan_card?.search_plan.suggested_queries[0] ??
      c.topic
    ).trim()
  return c.topic
}

export function next(c, text, action, max) {
  const match = c.question?.options.find(
    (o) => o.key.toLowerCase() === text.toLowerCase() || o.label === text,
  )
  const label = match?.label || text
  const key = match?.key || text
  const skip = action === 'skip' || ['跳过', 'skip'].includes(text.toLowerCase())
  c.messages.push({ role: 'user', content: label })
  if (c.stage === 'results' && (action === 'map' || action === 'finish')) return { action }
  if ((c.stage === 'confirm' || c.stage === 'probe') && action === 'search') {
    c.question = null
    c.query_draft = text
    return { action }
  }
  if (c.stage === 'start' || c.stage === 'results' || c.stage === 'done') {
    c.title = Array.from(text).slice(0, 42).join('')
    c.topic = c.focus = text
    c.round = 0
    c.history = [{ role: 'user', content: text }]
    c.plan_card = null
    delete c.query_draft
    c.plan_warning = c.query_used = ''
    c.search_results = []
    c.sources = []
    c.mapped = false
    return { action: 'restate' }
  }
  if (c.stage === 'plan') {
    if (!action)
      action = {
        1: 'search',
        确认: 'search',
        3: 'plan',
        重新生成: 'plan',
        4: 'finish',
        跳过: 'finish',
      }[text]
    if (!action) {
      c.history.push({ role: 'user', content: '调整: ' + text })
      c.focus += '；' + text
      action = 'plan'
    }
    return { action }
  }
  if (c.stage === 'confirm') {
    c.focus = skip ? c.topic : label
    c.history.push({ role: 'user', content: c.focus })
  } else {
    c.history.push({ role: 'user', content: key })
  }
  c.question = null
  if (skip || c.round >= max) return { action: 'plan' }
  c.round++
  return { action: 'probe', key: match?.key }
}

export function accept(c, action, r) {
  const answer = (content) => c.messages.push({ role: 'agent', content })
  if (r.question) {
    c.stage = action === 'restate' ? 'confirm' : 'probe'
    const q = (c.question = r.question)
    c.messages.push({ role: 'agent', content: q.body, via: q.warning ? 'rules' : 'model' })
    c.history.push({
      role: 'agent',
      content: [q.body, ...q.options.map((o) => o.key + '. ' + o.label)].join('\n'),
    })
  } else if (r.card) {
    c.stage = 'plan'
    c.plan_card = r.card
    delete c.query_draft
    c.plan_warning = r.warning || ''
    c.query_used = ''
    c.mapped = false
  } else if (action === 'map') {
    c.mapped = true
    const s = r.map.stats
    answer(
      `已生成文献地图 · ${s.total_papers} 篇论文，${s.total_topics} 个方向。\nHTML、Markdown、JSON 已保存至 ${r.map.path.replace(/[^/\\]+$/, '')}`,
    )
    if (!c.plan_card && c.stage !== 'results') c.stage = 'done'
  } else if (action === 'search') {
    c.stage = 'results'
    c.search_results = r.papers || []
    delete c.query_draft
    c.query_used = r.query_used || ''
    c.sources = r.sources || []
    answer(
      c.search_results.length
        ? `检索到 ${c.search_results.length} 篇论文`
        : '未找到相关论文，请调整关键词。',
    )
  } else if (action === 'finish') {
    c.stage = 'done'
    answer('本次对话已结束。')
  }
}

// A branch can only be consumed by the exact option and context that created it.
export class Branches {
  constructor(api) {
    this.api = api
    this.pending = new Map()
  }
  start(c, prefs) {
    this.take()
    if (
      !prefs.has_key ||
      !prefs.values.prefetch ||
      c.stage !== 'probe' ||
      c.round >= prefs.values.max_rounds
    )
      return
    for (const { key } of c.question.options) {
      const id = crypto.randomUUID()
      const history = [...c.history, { role: 'user', content: key }]
      const result = this.api
        .Run({ id, action: 'probe', topic: c.topic, focus: c.focus, history, round: c.round + 1 })
        .catch(() => null)
      this.pending.set(key, { id, result })
    }
  }
  take(key) {
    const chosen = this.pending.get(key)
    for (const item of this.pending.values()) if (item !== chosen) this.api.CancelJob(item.id)
    this.pending.clear()
    return chosen?.result
  }
}
