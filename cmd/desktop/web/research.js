import { esc, icon } from './visual.js'

export function sourceList(sources = []) {
  if (!sources.length) return ''
  const warnings = sources.filter((s) => s.warning)
  return `<details class="sources"><summary>检索来源 · ${sources.length} 个${warnings.length ? ' · ' + warnings.length + ' 个未完整返回' : ''}</summary>
    <p>以下为各来源合并前的候选数。</p>${sources
      .map((s) => `<p><b>${esc(s.name)}</b> · ${esc(s.count)} 篇 ${esc(s.warning)}</p>`)
      .join('')}</details>`
}
export const statuses = { unread: '未读', reading: '在读', read: '已读' }
export function meta(p) {
  return esc(
    [p.authors?.slice(0, 3).join(', '), p.year, p.venue || p.source].filter(Boolean).join(' · '),
  )
}
export function paperTools(i, group) {
  const button = (work, label, svg) =>
    `<button class="quick" data-work="${work}" data-group="${group}" data-index="${i}">${icon(svg)}${label}</button>`
  return (
    (group === 'book' ? button('edit', '笔记', 'compose') : button('save', '收藏', 'mark')) +
    button('pick', '加入对比', 'plus') +
    button('read', '解读', 'book') +
    (group === 'node' ? '' : button('graph', '引文网络', 'network'))
  )
}
export const urlButton = (p) =>
  p.url ? `<button class="quick" data-url="${esc(p.url)}">${icon('link')}原文</button>` : ''
export function libraryRow(book, i) {
  const p = book.paper
  return `<article class="entry">
 <div class="state">${statuses[book.status]}<time>${esc(book.added_at.slice(0, 10))}</time></div>
 <h3>${esc(p.title)}</h3><p>${meta(p)}</p>
 <div class="tags">${book.tags.map((tag) => `<span>${esc(tag)}</span>`).join('')}</div>
 ${book.note ? `<p class="clip note">${esc(book.note)}</p>` : ''}
 <div class="actions">${paperTools(i, 'book')}${urlButton(p)}</div></article>`
}
export function editor(b) {
  const p = b?.paper
  return `<form id="editBook">
 ${p ? `<h3>${esc(p.title)}</h3><p>${meta(p)}</p>` : `<label>论文标题<input required name="title" maxlength="1000"></label>`}
 ${p?.doi ? '' : `<label>DOI 或 arXiv 编号<input name="doi" maxlength="512" placeholder="可选，用于查看引文网络"></label>`}
 ${p?.abstract ? `<details><summary>查看摘要</summary><p>${esc(p.abstract)}</p></details>` : '<label>摘要<textarea name="abstract" rows="4" maxlength="12000" placeholder="粘贴原文，供解读和对比使用"></textarea></label>'}
 ${
   p
     ? `<div class="pair"><label>阅读状态<select name="status">${Object.entries(statuses)
         .map(([k, v]) => `<option value="${k}" ${k === b.status ? 'selected' : ''}>${v}</option>`)
         .join('')}</select></label>
 <label>标签<input name="tags" placeholder="用逗号分隔" value="${esc(b.tags.join(', '))}"></label></div>
 <label>阅读笔记<textarea name="note" rows="4">${esc(b.note)}</textarea></label>`
     : ''
 }
 <p class="error"></p>
 <div class="actions"><button class="solid">保存到文献库</button>${p ? `<button type="button" data-work="remove" class="quick">${icon('trash')}移除文献</button>` : ''}</div></form>`
}

const fields = {
  objective: '研究目的',
  method: '方法',
  data: '样本与数据',
  findings: '主要发现',
  limitations: '研究局限',
  answer: '问题回应',
}
export function verdict(v) {
  const labels = { direct: '原文直接支持', inference: '推论 · 待验证', insufficient: '证据不足' }
  if (!Object.hasOwn(labels, v.status)) return ''
  return `<div class="assessment ${v.status}"><b>${labels[v.status]}</b> ${esc(v.reason)}</div>`
}
function quote(q, i) {
  return `<details><summary>${i ? '[' + i + '] ' : ''}核对原句</summary><blockquote>${esc(q)}</blockquote></details>`
}
const perspectives = {
  beginner: ['入门解读', '用例子理解方法，看看哪些结论可以推广。', '举例理解', '想一想'],
  researcher: ['研究生精读', '拆解方法与实验条件，找到复现的切入点。', '设计解读', '复现实验'],
  reviewer: ['审稿人视角', '检查替代解释、证据边界和需要补做的实验。', '同行质疑', '建议补验'],
}
export function readingOptions(selected) {
  return `<div class="lens" role="radiogroup" aria-label="阅读视角">${Object.entries(perspectives)
    .map(
      ([key, [title]]) =>
        `<label><input type="radio" name="perspective" value="${key}" ${selected === key ? 'checked' : ''}><span>${title}</span></label>`,
    )
    .join('')}</div>
 <div class="lens-help">${Object.entries(perspectives)
   .map(
     ([key, [, help]]) =>
       `<span data-lens="${key}" ${selected === key ? '' : 'hidden'}>${help}</span>`,
   )
   .join('')}</div>`
}

export function reportView(report, question) {
  const { rows, comparisons, warning, mode } = report
  const ai = mode === 'ai'
  const tableRow = (label, render) =>
    `<tr><th>${label}</th>${rows.map((r) => `<td>${render(r)}</td>`).join('')}</tr>`
  const cross = comparisons
    .map(
      (c) =>
        `<article class="finding">${esc(c.text)}${verdict(c)}${c.sources.map((s) => quote(s.quote, s.index)).join('')}</article>`,
    )
    .join('')
  const [lens, , insight, next] = perspectives[report.perspective] || perspectives.researcher
  const guidance = rows
    .map((row) => {
      const items = [
        [insight, row.insight],
        [next, row.next],
      ].filter(([, item]) => item)
      if (!items.length) return ''
      return `<section class="guide"><h3>[${esc(row.index)}] ${esc(row.title)}</h3>${items.map(([label, item]) => `<h4>${label}</h4><p>${esc(item.text)}</p>${verdict(item)}${quote(item.quote)}`).join('')}</section>`
    })
    .join('')
  const matrix = Object.entries(fields)
    .filter(([k]) => k !== 'answer' || question)
    .map(([k, v]) =>
      tableRow(v, (r) => {
        const item = r[k]
        return item
          ? esc(item.text) + verdict(item) + quote(item.quote)
          : '<small>没有可核对的依据</small>'
      }),
    )
    .join('')
  return `${warning ? `<p class="warning">${esc(warning)}</p>` : ''}
 <div class="actions"><h2>${ai ? 'AI 证据矩阵' : '本地摘要对照'}</h2><button data-work="export" class="quick">${icon('save')}导出 JSON</button></div>
 ${ai ? `<p>仅依据摘要，已核对引句出处。请自行判断原句是否支持结论。</p>${question ? `<h3>${esc(question)}</h3>` : ''}${cross || (rows.length > 1 ? '<p>没有可核对的跨论文结论。</p>' : '')}` : ''}
 ${ai && guidance ? `<h3 class="guide-title">${lens} · 导读</h3><div class="guides">${guidance}</div>` : ''}
 <div class="table"><table><thead>${tableRow('论文', (r) => `[${r.index}] ${esc(r.title)}`)}</thead>
 <tbody>${ai ? matrix : ''}${tableRow('原摘要', (r) => esc(r.excerpt) || '缺少摘要')}</tbody></table></div>`
}

// Edges run from citing work to cited work. Use a shared coordinate system
// for the connectors and ordinary keyboard-accessible HTML buttons.
export function graphView(g) {
  const cols = [g.citations, g.references]
  const height = Math.max(3, ...cols.map((list) => list.length)) * 49
  const y = height / 2
  let edges = '',
    nodes = ''
  function node(p, index, x, cy) {
    nodes += `<button class="node" style="left:${x}%;top:${cy}px" data-work="node" data-index="${index}" title="${esc(p.title)}"><b>${esc(p.year || '·')}</b><span class="clip">${esc(p.title)}</span></button>`
  }
  node(g.center, 0, 37, y)
  let index = 0
  cols.forEach((list, j) =>
    list.forEach((p, i) => {
      const cy = (height * (i + 0.5)) / list.length
      node(p, ++index, j ? 74 : 0, cy)
      const x = j ? 630 : 260,
        from = j ? y : cy,
        to = j ? cy : y
      edges += `<path data-edge="${index}" d="M${x} ${from} C${x + 55} ${from} ${x + 55} ${to} ${x + 106} ${to}" marker-end="url(#arrow)"/>`
    }),
  )
  return `<div class="legend"><span>引用它的论文 · ${cols[0].length}</span><span>中心论文</span><span>它的参考文献 · ${cols[1].length}</span></div>
 <div class="plot" style="height:${height}px"><svg viewBox="0 0 1000 ${height}" preserveAspectRatio="none"><defs><marker id="arrow" markerWidth="6" markerHeight="6" refX="5" refY="3" orient="auto"><path d="M0 0L6 3L0 6" fill="#7194d6"/></marker></defs>${edges}</svg>${nodes}</div>`
}
