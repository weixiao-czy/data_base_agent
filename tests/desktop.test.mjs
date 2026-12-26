import test from 'node:test'
import assert from 'node:assert/strict'
import { initial, next, accept, Branches } from '../cmd/desktop/web/turn.js'
import { conversation } from '../cmd/desktop/web/render.js'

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
