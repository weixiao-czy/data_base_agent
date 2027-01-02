package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v2/pkg/runtime"
	"github.com/weixiao-czy/data_base_agent/internal/fulltext"
)

type PDFFile struct {
	Name string `json:"name"`
	Data string `json:"data"`
}

// OpenPDF uses a native dialog because restoring focus after a WebView file
// input closes can cause a fatal WebView2 MoveFocus error in Wails.
func (a *App) OpenPDF() (*PDFFile, error) {
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{Title: "打开 PDF", Filters: []runtime.FileFilter{{DisplayName: "PDF", Pattern: "*.pdf"}}})
	if err != nil || path == "" {
		return nil, err
	}
	return readPDFFile(path)
}

func readPDFFile(path string) (*PDFFile, error) {
	const limit = 32 << 20
	if !strings.EqualFold(filepath.Ext(path), ".pdf") {
		return nil, errors.New("请选择 PDF 文件")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, errors.New("无法打开 PDF 文件")
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() == 0 || info.Size() > limit {
		return nil, errors.New("请选择 32 MiB 以内的 PDF")
	}
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil || len(data) > limit || !bytes.Contains(data[:min(len(data), 1024)], []byte("%PDF-")) {
		return nil, errors.New("无法读取 PDF，请检查文件格式和大小")
	}
	return &PDFFile{Name: filepath.Base(path), Data: base64.StdEncoding.EncodeToString(data)}, nil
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

// SavePDFCopy writes only to a new file picked by the user, never over the source.
func (a *App) SavePDFCopy(encoded string) (bool, error) {
	data, err := decodePDF(encoded)
	if err != nil {
		return false, err
	}
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{Title: "另存带批注的 PDF", DefaultFilename: "批注副本.pdf", Filters: []runtime.FileFilter{{DisplayName: "PDF", Pattern: "*.pdf"}}})
	if err != nil || path == "" {
		return false, err
	}
	if !strings.EqualFold(filepath.Ext(path), ".pdf") {
		path += ".pdf"
	}
	if err = writePDFCopy(path, data); err != nil {
		return false, err
	}
	return true, nil
}

func decodePDF(encoded string) ([]byte, error) {
	if len(encoded) > base64.StdEncoding.EncodedLen(64<<20) {
		return nil, errors.New("批注副本超过 64 MiB，请缩小插图")
	}
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || !bytes.HasPrefix(data, []byte("%PDF-")) || !bytes.Contains(data, []byte("%%EOF")) {
		return nil, errors.New("无效的 PDF 副本")
	}
	return data, nil
}

func writePDFCopy(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if errors.Is(err, os.ErrExist) {
		return errors.New("文件已存在，请使用新文件名，原文件未改动")
	}
	if err != nil {
		return errors.New("无法创建 PDF 副本，请选择可写目录")
	}
	_, err = f.Write(data)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(path)
		return errors.New("保存失败，请检查磁盘空间")
	}
	return nil
}

func (a *App) SetPDFDirty(dirty bool) { a.pdfDirty.Store(dirty) }

func (a *App) beforeClose(ctx context.Context) bool {
	if !a.pdfDirty.Load() {
		return false
	}
	answer, err := runtime.MessageDialog(ctx, runtime.MessageDialogOptions{Type: runtime.QuestionDialog, Title: "尚未保存 PDF 批注", Message: "直接退出将丢失未保存的批注。确定退出吗？", Buttons: []string{"Yes", "No"}, DefaultButton: "No", CancelButton: "No"})
	return err != nil || answer != "Yes"
}
