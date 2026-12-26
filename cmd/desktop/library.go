package main

import (
	"cmp"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/weixiao-czy/data_base_agent/internal/search"
)

type Book struct {
	ID      string       `json:"id"`
	Paper   search.Paper `json:"paper"`
	Status  string       `json:"status"`
	Tags    []string     `json:"tags"`
	Note    string       `json:"note"`
	AddedAt string       `json:"added_at"`
}

// Serialise read-modify-write operations without delaying job cancellation.
var libraryMu sync.Mutex
var bookID = regexp.MustCompile(`^[0-9a-f]{32}$`)

func randomID() string {
	var id [16]byte
	rand.Read(id[:])
	return hex.EncodeToString(id[:])
}

func (a *App) DataFolder() string { return a.root }

// The frontend cannot supply a command or destination.
func (a *App) OpenDataFolder() error {
	windows := os.Getenv("SystemRoot")
	if runtime.GOOS != "windows" || !filepath.IsAbs(windows) || !filepath.IsAbs(a.root) {
		return errors.New("无法打开数据文件夹")
	}
	if err := os.MkdirAll(a.root, 0700); err != nil {
		return err
	}
	cmd := exec.Command(filepath.Join(windows, "explorer.exe"), a.root)
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

func (a *App) libraryRoot() (*os.Root, error) {
	if err := os.MkdirAll(a.root, 0700); err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(a.root)
	if err != nil {
		return nil, err
	}
	if err = root.MkdirAll("library", 0700); err != nil {
		root.Close()
		return nil, err
	}
	return root, nil
}

func (a *App) Library() ([]Book, error) {
	libraryMu.Lock()
	defer libraryMu.Unlock()
	root, err := a.libraryRoot()
	if err != nil {
		return nil, err
	}
	defer root.Close()
	books, err := readLibrary(root)
	if err != nil {
		return nil, err
	}
	slices.SortFunc(books, func(a, b Book) int { return strings.Compare(b.AddedAt, a.AddedAt) })
	return books, nil
}

func readLibrary(root *os.Root) ([]Book, error) {
	files, err := fs.ReadDir(root.FS(), "library")
	if err != nil {
		return nil, err
	}
	books := []Book{}
	for _, f := range files {
		id, ok := strings.CutSuffix(f.Name(), ".json")
		if !ok || !bookID.MatchString(id) || !f.Type().IsRegular() {
			continue
		}
		b, err := readBook(root, id)
		if err != nil {
			// A damaged record must not hide the rest of the library. Keep the
			// original file untouched and never accept it as an update target.
			if errors.Is(err, errInvalidBook) {
				continue
			}
			return nil, err
		}
		books = append(books, b)
	}
	return books, nil
}

var errInvalidBook = errors.New("文献记录格式无效")

func readBook(root *os.Root, id string) (Book, error) {
	if !bookID.MatchString(id) {
		return Book{}, errors.New("无效的文献编号")
	}
	path := filepath.Join("library", id+".json")
	info, err := root.Lstat(path)
	if err != nil {
		return Book{}, err
	}
	if !info.Mode().IsRegular() || info.Size() > maxBookBytes {
		return Book{}, errInvalidBook
	}
	data, err := root.ReadFile(path)
	if err != nil {
		return Book{}, err
	}
	var b Book
	if json.Unmarshal(data, &b) != nil || b.ID != id || b.clean() != nil {
		return Book{}, errInvalidBook
	}
	return b, nil
}

func (b *Book) clean() error {
	b.Paper.Title = strings.TrimSpace(b.Paper.Title)
	if b.Paper.Title == "" {
		return errors.New("请填写文献标题")
	}
	b.Paper.URL = search.SafeLink(b.Paper.URL)
	b.Paper.DOI = strings.TrimSpace(b.Paper.DOI)
	if b.Paper.Authors == nil {
		b.Paper.Authors = []string{}
	}
	if b.Status == "" {
		b.Status = "unread"
	}
	switch b.Status {
	case "unread", "reading", "read":
	default:
		return errors.New("无效的阅读状态")
	}
	seen := map[string]bool{}
	tags := []string{}
	for _, tag := range b.Tags {
		tag = strings.TrimSpace(tag)
		key := strings.ToLower(tag)
		if tag != "" && !seen[key] {
			seen[key] = true
			tags = append(tags, tag)
		}
	}
	b.Tags = tags
	return nil
}

func doiKey(p search.Paper) string {
	s := strings.ToLower(p.DOI)
	if s == "" {
		s = strings.ToLower(p.URL)
	}
	for _, prefix := range []string{"https://doi.org/", "http://doi.org/", "https://dx.doi.org/", "http://dx.doi.org/", "doi:"} {
		if doi, ok := strings.CutPrefix(s, prefix); ok {
			return strings.TrimSpace(doi)
		}
	}
	return strings.ToLower(p.DOI)
}

func titleKey(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, s)
}

// Prefer a precise identifier match even if an earlier title also matches.
func matchBook(books []Book, p search.Paper) *Book {
	doi, title := doiKey(p), titleKey(p.Title)
	var byURL, byTitle *Book
	for i := range books {
		b := &books[i]
		if doi != "" && doiKey(b.Paper) == doi {
			return b
		}
		if p.URL != "" && b.Paper.URL == p.URL {
			byURL = b
		}
		if title != "" && titleKey(b.Paper.Title) == title {
			byTitle = b
		}
	}
	if byURL != nil {
		return byURL
	}
	return byTitle
}

func (b *Book) enrich(p search.Paper) {
	b.Paper.Abstract = cmp.Or(b.Paper.Abstract, p.Abstract)
	b.Paper.DOI = cmp.Or(b.Paper.DOI, p.DOI)
	b.Paper.URL = cmp.Or(b.Paper.URL, p.URL)
	b.Paper.BibTeX = cmp.Or(b.Paper.BibTeX, p.BibTeX)
	b.Paper.Year = cmp.Or(b.Paper.Year, p.Year)
	b.Paper.Source = cmp.Or(b.Paper.Source, p.Source)
	b.Paper.Venue = cmp.Or(b.Paper.Venue, p.Venue)
	if len(b.Paper.Authors) == 0 {
		b.Paper.Authors = p.Authors
	}
}

func (a *App) SaveBook(book Book) (Book, error) {
	if err := book.clean(); err != nil {
		return Book{}, err
	}
	libraryMu.Lock()
	defer libraryMu.Unlock()
	root, err := a.libraryRoot()
	if err != nil {
		return Book{}, err
	}
	defer root.Close()
	if book.ID != "" {
		// A stale editor must not resurrect an archived paper or replace its
		// metadata with another search result.
		saved, err := readBook(root, book.ID)
		if err != nil {
			return Book{}, err
		}
		saved.Status, saved.Tags, saved.Note = book.Status, book.Tags, book.Note
		saved.enrich(book.Paper)
		book = saved
	} else {
		books, err := readLibrary(root)
		if err != nil {
			return Book{}, err
		}
		if existing := matchBook(books, book.Paper); existing != nil {
			existing.enrich(book.Paper)
			book = *existing
		} else {
			book.ID = randomID()
			book.AddedAt = time.Now().UTC().Format("2006-01-02T15:04:05.000000000Z")
		}
	}
	if err := writeBook(root, book); err != nil {
		return Book{}, err
	}
	return book, nil
}

const maxBookBytes = 4 << 20

func writeBook(root *os.Root, b Book) error {
	data, err := json.MarshalIndent(b, "", "  ")
	if err != nil {
		return err
	}
	if len(data) > maxBookBytes {
		return errors.New("单篇文献和笔记不能超过 4 MiB")
	}
	tmp := filepath.Join("library", ".save-"+randomID())
	f, err := root.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	defer root.Remove(tmp)
	if _, err = f.Write(data); err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return moveRecord(root, tmp, filepath.Join("library", b.ID+".json"))
}

// Windows virtualized folders can reject handle-relative renameat. Both
// paths here are internal names below directories opened through the root.
func moveRecord(root *os.Root, from, to string) error {
	if runtime.GOOS == "windows" {
		return os.Rename(filepath.Join(root.Name(), from), filepath.Join(root.Name(), to))
	}
	return root.Rename(from, to)
}

func (a *App) RemoveBook(id string) error {
	libraryMu.Lock()
	defer libraryMu.Unlock()
	root, err := a.libraryRoot()
	if err != nil {
		return err
	}
	defer root.Close()
	if _, err := readBook(root, id); err != nil {
		return err
	}
	trash := filepath.Join("trash", "library", fmt.Sprint(time.Now().UnixNano()))
	if err := root.MkdirAll(trash, 0700); err != nil {
		return err
	}
	return moveRecord(root, filepath.Join("library", id+".json"), filepath.Join(trash, id+".json"))
}
