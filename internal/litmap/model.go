// Package litmap builds and renders research maps compatible with the Python client.
package litmap

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/weixiao-czy/data_base_agent/internal/search"
)

type Map struct {
	Topic       string `json:"topic"`
	GeneratedAt string `json:"generated_at"`
	Meta        Meta   `json:"meta"`
	Stats       Stats  `json:"stats"`
	Root        Node   `json:"root"`
}

type Meta struct {
	SearchTopic       string   `json:"search_topic"`
	SeedCount         int      `json:"seed_count"`
	Strategy          string   `json:"strategy"`
	QueriesUsed       int      `json:"queries_used"`
	DuplicatesRemoved int      `json:"duplicates_removed"`
	PerTopic          int      `json:"per_topic"`
	Errors            []string `json:"errors"`
}

type Stats struct {
	TotalPapers int `json:"total_papers"`
	TotalTopics int `json:"total_topics"`
	TotalNodes  int `json:"total_nodes"`
}

type Node struct {
	ID              string  `json:"id"`
	Label           string  `json:"label"`
	Kind            string  `json:"kind"`
	Query           string  `json:"query"`
	Note            string  `json:"note"`
	Depth           int     `json:"depth"`
	PaperCount      int     `json:"paper_count"`
	TotalPaperCount int     `json:"total_paper_count"`
	Papers          []Brief `json:"papers"`
	Children        []Node  `json:"children"`
}

// Brief retains the retrieval query but omits full citation text from large maps.
type Brief struct {
	Title    string   `json:"title"`
	Authors  []string `json:"authors"`
	Year     string   `json:"year"`
	Venue    string   `json:"venue"`
	DOI      string   `json:"doi"`
	URL      string   `json:"url"`
	Source   string   `json:"source"`
	Abstract string   `json:"abstract"`
	CitedBy  *int     `json:"cited_by"`
	Via      string   `json:"via"`
}

// The old SciMaster CLI may have serialized a numeric year. Other providers
// and current exports consistently use strings.
func (p *Brief) UnmarshalJSON(data []byte) error {
	type plain Brief
	var item struct {
		*plain
		Year json.RawMessage `json:"year"`
	}
	item.plain = (*plain)(p)
	if err := json.Unmarshal(data, &item); err != nil {
		return err
	}
	if len(item.Year) == 0 {
		return nil
	}
	if item.Year[0] == '"' {
		return json.Unmarshal(item.Year, &p.Year)
	}
	var number json.Number
	if err := json.Unmarshal(item.Year, &number); err != nil {
		return err
	}
	p.Year = number.String()
	return nil
}

func (n *Node) add(label, note string) *Node {
	child := Node{ID: fmt.Sprintf("%s/%d", n.ID, len(n.Children)), Label: label, Note: note}
	n.Children = append(n.Children, child)
	return &n.Children[len(n.Children)-1]
}

// Recompute all counts after construction and import. Never rely on external
// depth, node type or total fields for layout or resource limits.
func (m *Map) recount() error {
	m.Stats = Stats{}
	kinds := [...]string{"root", "aspect", "topic"}
	var walk func(*Node, int) error
	walk = func(n *Node, depth int) error {
		if depth >= len(kinds) || strings.TrimSpace(n.Label) == "" {
			return errors.New("地图缺少节点标题或层级不正确")
		}
		n.Depth, n.Kind = depth, kinds[depth]
		n.PaperCount = len(n.Papers)
		n.TotalPaperCount = n.PaperCount
		m.Stats.TotalNodes++
		if n.Kind == "topic" {
			m.Stats.TotalTopics++
		}
		m.Stats.TotalPapers += n.PaperCount
		if m.Stats.TotalNodes > 1000 || m.Stats.TotalPapers > 5000 {
			return errors.New("地图的节点或文献数过多")
		}
		if n.Papers == nil {
			n.Papers = []Brief{}
		}
		if n.Children == nil {
			n.Children = []Node{}
		}
		for i := range n.Papers {
			p := &n.Papers[i]
			p.URL = search.SafeLink(p.URL)
			if p.Authors == nil {
				p.Authors = []string{}
			}
		}
		for i := range n.Children {
			child := &n.Children[i]
			if err := walk(child, depth+1); err != nil {
				return err
			}
			n.TotalPaperCount += child.TotalPaperCount
		}
		return nil
	}
	return walk(&m.Root, 0)
}

const MaxFileSize = 8 << 20

// Parse reads only the typed JSON payload from an exported file. Imported
// markup and scripts never enter the desktop webview.
func Parse(data []byte) (*Map, error) {
	if len(data) > MaxFileSize {
		return nil, errors.New("文献地图文件超过 8 MiB")
	}
	data = bytes.TrimSpace(bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf}))
	var m Map
	var err error
	if bytes.HasPrefix(data, []byte("<")) {
		_, payload, found := bytes.Cut(data, []byte("\nconst DATA = "))
		if !found {
			return nil, errors.New("文件不含文献地图数据")
		}
		err = json.NewDecoder(bytes.NewReader(payload)).Decode(&m)
	} else {
		err = json.Unmarshal(data, &m)
	}
	if err != nil || strings.TrimSpace(m.Topic) == "" {
		return nil, errors.New("无法解析文献地图数据")
	}
	if err = m.recount(); err != nil {
		return nil, err
	}
	return &m, nil
}
