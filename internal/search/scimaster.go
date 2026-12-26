package search

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Never invoke a shell or install an npm package at query time. Windows npm
// shims are batch scripts, so resolve their already-installed JS entry point.
func localCommand(ctx context.Context, name string, args ...string) (*exec.Cmd, error) {
	path, err := exec.LookPath(name)
	if err != nil {
		return nil, err
	}
	switch strings.ToLower(filepath.Ext(path)) {
	case ".cmd", ".bat":
		dir := filepath.Dir(path)
		packages := filepath.Join(dir, "node_modules")
		if filepath.Base(dir) == ".bin" {
			packages = filepath.Dir(dir)
		}
		pkg := filepath.Join(packages, "scimaster-cli")
		manifest, err := os.ReadFile(filepath.Join(pkg, "package.json"))
		if err != nil {
			return nil, err
		}
		var meta struct{ Bin any }
		if err := json.Unmarshal(manifest, &meta); err != nil {
			return nil, err
		}
		var script string
		switch bin := meta.Bin.(type) {
		case string:
			if name == "scimaster-cli" {
				script = bin
			}
		case map[string]any:
			script, _ = bin[name].(string)
		}
		if !filepath.IsLocal(script) {
			return nil, errors.New("找不到本地 SciMaster 入口")
		}
		path = "node"
		args = append([]string{filepath.Join(pkg, script)}, args...)
	}
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.WaitDelay = time.Second
	hideWindow(cmd)
	return cmd, nil
}

func (c *Client) sciKey() string {
	key := strings.TrimSpace(c.SciMasterKey)
	if strings.EqualFold(key, "your-scimaster-api-key-here") {
		return ""
	}
	return key
}

// Only pass the settings this subprocess needs, never the LLM credentials.
func (c *Client) sciEnv() []string {
	var env []string
	for _, k := range []string{"PATH", "HOME", "USERPROFILE", "TEMP", "TMP", "TMPDIR", "SYSTEMROOT", "APPDATA", "LOCALAPPDATA", "LANG", "HTTPS_PROXY", "HTTP_PROXY", "NO_PROXY"} {
		if v, ok := os.LookupEnv(k); ok {
			env = append(env, k+"="+v)
		}
	}
	if key := c.sciKey(); key != "" {
		env = append(env, "SCIMASTER_API_KEY="+key)
	}
	if base := SafeLink(c.SciMasterURL); base != "" {
		env = append(env, "SCIMASTER_BASE_URL="+base)
	}
	return env
}

func (c *Client) sciMCP(ctx context.Context, query string, limit int) ([]Paper, error) {
	cmd, err := localCommand(ctx, "scimaster-cli")
	if err != nil {
		return nil, err
	}
	cmd.Env = c.sciEnv()
	transport := &mcp.CommandTransport{Command: cmd, TerminateDuration: time.Second}
	return requestPapers(ctx, transport, query, limit)
}

func requestPapers(ctx context.Context, transport mcp.Transport, query string, limit int) ([]Paper, error) {
	client := mcp.NewClient(&mcp.Implementation{Name: "literature-search-agent", Version: "1.0"}, nil)
	session, err := client.Connect(ctx, transport, nil)
	if err != nil {
		return nil, err
	}
	defer session.Close()
	result, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name: "search_papers", Arguments: map[string]any{"query": query, "limit": limit},
	})
	if err != nil || result.IsError {
		return nil, errors.New("SciMaster MCP 调用失败")
	}
	if result.StructuredContent != nil {
		data, err := json.Marshal(result.StructuredContent)
		if err == nil {
			if papers, err := parseSci(data); err == nil {
				return papers, nil
			}
		}
	}
	var papers []Paper
	for _, item := range result.Content {
		if text, ok := item.(*mcp.TextContent); ok {
			if batch, err := parseSci([]byte(text.Text)); err == nil {
				papers = append(papers, batch...)
			}
		}
	}
	return papers, nil
}

// Keep the buffer private so io.Copy cannot bypass Write via bytes.Buffer.ReadFrom.
type limitedOutput struct{ data bytes.Buffer }

func (b *limitedOutput) Write(p []byte) (int, error) {
	if b.data.Len()+len(p) > maxResponse {
		return 0, errors.New("SciMaster 响应过大")
	}
	return b.data.Write(p)
}

func (c *Client) sciCLI(ctx context.Context, query string, limit int) ([]Paper, error) {
	cmd, err := localCommand(ctx, "sci", "search", "--query", query, "--limit", strconv.Itoa(limit), "--format", "json")
	if err != nil {
		return nil, err
	}
	cmd.Env = c.sciEnv()
	var stdout limitedOutput
	cmd.Stdout = &stdout
	if err := cmd.Run(); err != nil {
		return nil, err
	}
	return parseSci(stdout.data.Bytes())
}

// SciMaster has returned both plain arrays and papers/results wrappers.
func parseSci(data []byte) ([]Paper, error) {
	if len(data) > maxResponse {
		return nil, errors.New("SciMaster 响应过大")
	}
	var value any
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if err := decoder.Decode(&value); err != nil {
		return nil, err
	}
	if obj, ok := value.(map[string]any); ok {
		value = obj["papers"]
		if value == nil {
			value = obj["results"]
		}
	}
	items, ok := value.([]any)
	if !ok {
		return nil, errors.New("SciMaster 响应格式无效")
	}
	var papers []Paper
	for _, row := range items {
		item, ok := row.(map[string]any)
		if !ok {
			continue
		}
		get := func(fields ...string) string {
			for _, key := range fields {
				switch v := item[key].(type) {
				case json.Number:
					return string(v)
				case string:
					if v != "" {
						return v
					}
				}
			}
			return ""
		}
		p := Paper{Title: get("title", "paper_title"), Abstract: get("abstract", "summary"),
			Year: get("year", "published_year"), URL: get("url", "link"), DOI: get("doi"),
			Venue: get("venue", "journal", "conference"), Source: "SciMaster"}
		if strings.TrimSpace(p.Title) == "" {
			continue
		}
		names := item["authors"]
		if names == nil {
			names = item["author"]
		}
		if authors, ok := names.([]any); ok {
			for _, a := range authors {
				if name, ok := a.(string); ok {
					p.Authors = append(p.Authors, name)
				}
			}
		} else {
			for _, a := range strings.Split(get("authors", "author"), ",") {
				if name := strings.TrimSpace(a); name != "" {
					p.Authors = append(p.Authors, name)
				}
			}
		}
		papers = append(papers, p)
	}
	return papers, nil
}
