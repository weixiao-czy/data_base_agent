import { esc, icon, folio } from './visual.js'
import { paperTools, sourceList } from './research.js'

export function planText(c) {
  const k = c.suggested_keywords,
    plan = c.search_plan
  return [
    ['研究兴趣', c.research_interest],
    ['解读问题', c.interpreted_question],
    ['研究类型', c.research_intent_type],
    ['关键维度', c.key_dimensions],
    ['主要关键词', k.primary],
    ['变体', k.variants],
    ['相邻领域', k.adjacent_fields],
    ['不确定性', c.uncertainties],
    ['检索模式', plan.mode],
    ['建议查询', plan.suggested_queries],
    ['下一步', c.next_actions],
  ]
    .filter(([, v]) => (Array.isArray(v) ? v.length : v))
    .map(([k, v]) => k + ' · ' + (Array.isArray(v) ? v.join(' / ') : v))
    .join('\n')
}
export function paperText(p, i) {
  return [
    `[${i + 1}] ${p.title}`,
    (p.authors || []).join(', '),
    p.year,
    p.venue,
    p.source,
    p.doi,
    p.url,
    p.abstract,
    p.bibtex,
  ]
    .filter(Boolean)
    .join('\n')
}
export function exportContent(action, { plan_card, search_results }) {
  switch (action) {
    case 'export-plan':
      return ['txt', planText(plan_card)]
    case 'export-json':
      return ['json', JSON.stringify(plan_card, null, 2)]
    case 'export-bib':
      return [
        'bib',
        search_results
          .map((p) => p.bibtex)
          .filter(Boolean)
          .join('\n\n'),
      ]
    default:
      return ['txt', search_results.map(paperText).join('\n\n')]
  }
}

function card(c, warning) {
  return `<section class="card"><h2>${icon('book')}需求翻译卡</h2>${warning ? `<div class="warning">本地规则 · ${esc(warning)}</div>` : ''}${planText(
    c,
  )
    .split('\n')
    .map((line) => {
      const [name, ...rest] = line.split(' · ')
      return `<p><b>${esc(name)}</b>${esc(rest.join(' · '))}</p>`
    })
    .join('')}</section>`
}
function paper(p, i) {
  const meta = [(p.authors || []).join(', '), p.year, p.venue, p.source].filter(Boolean).join(' · ')
  return `<section class="paper"><h3>${i + 1}. ${esc(p.title)}</h3><p>${esc(meta)}</p>
 ${p.doi ? `<p>DOI · ${esc(p.doi)}</p>` : ''}
 ${p.abstract ? `<details><summary>摘要</summary><p>${esc(p.abstract)}</p></details>` : ''}
 <div class="actions">${paperTools(i, 'result')}${p.url ? `<button data-url="${esc(p.url)}" class="choice">${icon('link')}打开论文</button>` : ''}
 ${p.bibtex ? `<button data-bib="${i}" class="quick">${icon('copy')}复制 BibTeX</button>` : ''}</div></section>`
}
function attribution(via) {
  if (via === 'rules')
    return '<small class="via" title="按关键词与轮次选择预设问题">本地规则 · 模板提问</small>'
  if (via === 'model') return '<small class="via">模型生成</small>'
  return ''
}
export function conversation(c, busy) {
  let html = c.messages
    .map((m, i) =>
      m.role === 'user'
        ? `<div class="${busy && i === c.messages.length - 1 ? 'user sent' : 'user'}">${esc(m.content)}</div>`
        : `<div class="agent"><span class="folio">${folio}</span><div class="response"><div class="reply">${esc(m.content)}</div>${attribution(m.via)}</div></div>`,
    )
    .join('')
  if (c.plan_card) html += card(c.plan_card, c.plan_warning)
  if (c.query_used) html += `<p class="hint">实际检索词 · ${esc(c.query_used)}</p>`
  if (!busy && c.stage === 'plan' && c.plan_card?.search_plan?.suggested_queries?.length) {
    const terms = c.plan_card.search_plan.suggested_queries
    html += `<section class="query-editor">
    <label for="searchQuery">发送给论文库的检索词</label>
    <input id="searchQuery" maxlength="2000" value="${esc(c.query_draft ?? terms[0])}" spellcheck="false">
    ${terms.length > 1 ? `<div class="actions">${terms.map((q, i) => `<button class="choice" data-query-index="${i}">${esc(q)}</button>`).join('')}</div>` : ''}
    </section>`
  }
  html += sourceList(c.sources)
  if (!busy && c.stage === 'results' && c.search_results?.length)
    html += `<div class="actions"><button class="choice" data-action="map">${icon('map')}${c.mapped ? '重新生成文献地图' : '生成文献地图'}</button></div>`
  if (c.search_results?.length) html += c.search_results.map(paper).join('')
  if (busy)
    return (
      html +
      `<div class="waiting" role="status"><span class="folio">${folio}</span>正在处理 <i></i><i></i><i></i></div>`
    )
  const button = (action, label, cls = 'choice') =>
    `<button class="${cls}" data-action="${action}">${label}</button>`
  html += '<div class="actions">'
  if (c.question) {
    for (const opt of c.question.options || [])
      html += button('option', '<em>' + esc(opt.key) + '</em>' + esc(opt.label))
    html +=
      button('other', '其他 · 自己输入', 'quick') +
      button('skip', '跳过，生成计划', 'quick') +
      button('direct', icon('search') + '直接检索', 'choice')
  }
  if (c.stage === 'plan') {
    html +=
      button('search', '开始检索', 'solid') +
      button('other', '调整计划') +
      button('plan', '重新生成') +
      button('finish', '跳过检索', 'quick')
  }
  if (c.stage === 'results') html += button('refine', '细化检索') + button('finish', '结束')
  if (c.stage === 'done') html += button('new', '新建对话')
  html += '</div><div class="actions">'
  if (c.plan_card)
    html +=
      button('export-plan', icon('save') + '翻译卡 TXT', 'quick') +
      button('export-json', '计划 JSON', 'quick')
  if (c.search_results?.length)
    html +=
      button('export-results', icon('save') + '结果 TXT', 'quick') +
      button('export-bib', 'BibTeX', 'quick')
  return html + '</div>'
}

export function settings(p) {
  const v = p.values
  const field = (label, k, type = 'text', extra = '') =>
    `<label>${label}<input name="${k}" value="${esc(v[k])}" type="${type}" ${extra}></label>`
  const check = (label, k) =>
    `<label class="check"><input name="${k}" type="checkbox" ${v[k] ? 'checked' : ''}>${label}</label>`
  return `<div id="updates"></div><form id="preferences" autocomplete="off">
 <div class="storage"><div>本机数据目录<p id="folder"></p></div><button type="button" class="choice" id="openFolder">${icon('folder')}打开文件夹</button></div>
 <h3>模型服务</h3><p>${
   p.has_key
     ? '已从本机配置读取模型密钥。调用模型可能产生费用。留空会保留密钥，勾选下方选项可清除。'
     : '当前使用本地规则，未配置模型密钥。澄清和规划可在本机完成，公开检索只需联网。AI 解读需另配密钥。'
 }</p>
 <p>密钥以明文保存在本机 config.json，升级后会沿用。请勿分享该文件。</p>
 ${field('模型 API Key', 'openai_api_key', 'password', p.has_key ? 'placeholder="已配置"' : '')}
 ${p.has_key ? check('清除现有模型密钥', 'clearKey') : ''}
 ${field('OpenAI 兼容地址', 'openai_base_url', 'url')}
 ${field('模型名称', 'openai_model')}
 ${field('单次模型请求超时（秒）', 'model_timeout', 'number', 'min="30" max="600" required')}
 ${check('按选项预生成下一题（额外消耗模型额度）', 'prefetch')}
 <details><summary>SciMaster 检索</summary>
 <p>${p.has_sci ? '已从本机配置读取 SciMaster 密钥。留空会保留密钥。' : '未配置 SciMaster 密钥，可检索 Crossref、arXiv、OpenAlex 和 Europe PMC。'}</p>
 ${field('SciMaster API Key', 'scimaster_api_key', 'password', p.has_sci ? 'placeholder="已配置"' : '')}
 ${p.has_sci ? check('清除 SciMaster 密钥', 'clearSci') : ''}
 ${field('SciMaster 地址', 'scimaster_base_url', 'url')}
 ${check('公共检索无结果时调用本机 sci 命令', 'enable_cli')}</details>
 <h3>检索偏好</h3><div class="pair">${field('澄清轮次', 'max_rounds', 'number', 'min="1" max="20" required')}
 ${field('结果数量', 'search_default_limit', 'number', 'min="1" max="50" required')}
 ${field('超时（秒）', 'search_timeout', 'number', 'min="5" max="120" required')}</div>
 <button class="solid">保存设置</button></form>`
}
