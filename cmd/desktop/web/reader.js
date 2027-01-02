// Keep the viewer API and event names for the pinned Mozilla build in one place.
export async function attachReader(frame, callbacks) {
  const app = await new Promise((resolve, reject) => {
    const timer = setTimeout(() => {
      document.removeEventListener('webviewerloaded', configure)
      reject(new Error('阅读器加载失败，请更新 WebView2 后重试'))
    }, 15000)
    function configure(event) {
      const win = event.detail?.source
      if (win !== frame.contentWindow) return
      document.removeEventListener('webviewerloaded', configure)
      clearTimeout(timer)
      const style = win.document.createElement('link')
      style.rel = 'stylesheet'
      style.href = '/reader.css'
      win.document.head.append(style)
      win.PDFViewerApplicationOptions.setAll({
        disablePreferences: true,
        defaultUrl: '',
        localeProperties: { lang: 'zh-CN' },
        enableScripting: false,
        enableXfa: false,
        enableAltTextModelDownload: false,
        enableComment: true,
        enableHighlightFloatingButton: true,
        enablePermissions: true,
        defaultZoomValue: 'page-width',
        disableHistory: true,
      })
      const viewer = win.PDFViewerApplication
      viewer.initializedPromise.then(() => resolve(viewer), reject)
    }
    document.addEventListener('webviewerloaded', configure)
    frame.src = '/pdfjs/web/viewer.html?file='
  })
  const win = frame.contentWindow
  const doc = win.document
  app.downloadOrSave = callbacks.save
  app.downloadManager.openOrDownloadData = () => false
  const intercept = (e) => {
    e.preventDefault()
    e.stopImmediatePropagation()
  }
  win.addEventListener('drop', intercept, true)
  win.addEventListener(
    'keydown',
    (e) => {
      if (!e.ctrlKey && !e.metaKey) return
      const key = e.key.toLowerCase()
      if (key === 'o' || key === 's') {
        intercept(e)
        if (key === 's') callbacks.save()
        else callbacks.pick()
      }
    },
    true,
  )
  doc.addEventListener(
    'click',
    (e) => {
      const link = e.target.closest('a[href]')
      if (
        link &&
        !link.classList.contains('internalLink') &&
        !link.getAttribute('href').startsWith('#')
      ) {
        intercept(e)
        if (/^https?:/.test(link.href) && link.origin !== location.origin) callbacks.link(link.href)
      }
    },
    true,
  )
  doc.addEventListener('selectionchange', () => {
    const selection = win.getSelection()
    const layer = selection.anchorNode?.parentElement?.closest('.page .textLayer')
    if (!layer || selection.isCollapsed) return
    const page = layer.closest('.page')
    if (!page.contains(selection.focusNode)) return
    callbacks.select(Number(page.dataset.pageNumber), selection.toString().trim())
  })
  app.eventBus.on('pagechanging', ({ pageNumber }) => callbacks.page(pageNumber))
  const viewer = app.pdfViewer
  return {
    async load(file) {
      const bytes = new win.Uint8Array(await file.arrayBuffer())
      await app.open({ data: bytes, filename: file.name })
      const pdf = app.pdfDocument
      if (!pdf) throw new Error('无法打开这份 PDF')
      // The viewer installs its own storage callbacks when the first page resolves.
      await viewer.firstPagePromise
      const storage = pdf.annotationStorage
      const mark = storage.onSetModified
      storage.onSetModified = () => {
        mark?.()
        callbacks.dirty()
      }
      return pdf
    },
    async exportData() {
      viewer._layerProperties.annotationEditorUIManager?.endCurrentEditing()
      const pdf = app.pdfDocument
      const data = pdf.annotationStorage.size ? await pdf.saveDocument() : await pdf.getData()
      if (data.length > 64 * 1024 ** 2) throw new Error('批注副本超过 64 MiB，请缩小插图')
      return data.toBase64()
    },
    jump(n, quote) {
      viewer.currentPageNumber = n
      if (quote)
        app.eventBus.dispatch('find', {
          source: app,
          type: '',
          query: quote,
          highlightAll: true,
          caseSensitive: false,
          entireWord: false,
          findPrevious: false,
        })
    },
    resize() {
      viewer.update()
    },
  }
}

export async function pageText(pdf, n) {
  const page = await pdf.getPage(n)
  const { items } = await page.getTextContent()
  return items
    .map((x) => x.str + (x.hasEOL ? ' ' : ''))
    .join('')
    .replace(/\s+/gu, ' ')
    .trim()
}
