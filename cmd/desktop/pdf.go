package main

import (
	"github.com/wailsapp/wails/v2/pkg/runtime"
	"github.com/weixiao-czy/data_base_agent/internal/fulltext"
)

func (a *App) OpenPDF() (*fulltext.Document, error) {
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{Title: "打开文字型 PDF", Filters: []runtime.FileFilter{{DisplayName: "PDF", Pattern: "*.pdf"}}})
	if err != nil || path == "" {
		return nil, err
	}
	return fulltext.Open(path)
}

func (a *App) PreviewPDF(pages []string, q string) (fulltext.Selection, error) {
	return fulltext.Preview(pages, q)
}

func (a *App) AskPDF(pages []string, q string, consent bool) (fulltext.Report, error) {
	ctx, finish, err := a.startJob("pdf", 0, "已有 PDF 阅读任务")
	if err != nil {
		return fulltext.Report{}, err
	}
	defer finish()
	llm := a.settings().modelClient()
	llm.Progress = a.progress(ctx, "pdf")
	return fulltext.Ask(ctx, pages, q, consent, llm)
}
