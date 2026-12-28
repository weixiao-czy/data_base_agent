package idea

import (
	"context"
	"errors"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/weixiao-czy/data_base_agent/internal/search"
)

func TestCounterPreviewUsesPublicVocabulary(t *testing.T) {
	seed := CounterSeed{
		Queries: []string{"battery", "low temperature"},
		Papers: []search.Paper{
			{Title: "Battery electrolyte conductivity", Abstract: "ignored"},
			{Title: "Conductivity during charging"},
		},
	}
	got, err := PreviewCounter(seed)
	if err != nil || len(got) != 3 || got[0] != "battery conductivity" || got[1] != "battery low temperature" {
		t.Fatalf("preview %v: %v", got, err)
	}
	if _, err := PreviewCounter(CounterSeed{}); err == nil {
		t.Fatal("empty public queries accepted")
	}
}

func TestCounterOnlySendsApprovedQueries(t *testing.T) {
	in := CounterInput{
		Seed: CounterSeed{
			Queries: []string{"battery", "temperature"},
			Papers:  []search.Paper{{Title: "previous title", DOI: "10.123/abc"}},
		},
		Idea: "private prototype", Queries: []string{"conductivity", "electrolytes"},
	}
	var sent []string
	find := func(ctx context.Context, q string, n int) (search.Discovery, error) {
		sent = append(sent, q)
		return search.Discovery{Papers: []search.Paper{
			{Title: "duplicate", DOI: "10.123/ABC"},
			{Title: "Conductivity of electrolytes"},
			{Title: "Battery temperature and conductivity", Abstract: "We measured conductivity under controlled conditions."},
		}}, nil
	}
	r, err := CounterSearch(t.Context(), in, find)
	if err != nil || !slices.Equal(sent, in.Queries) || r.Total != 2 || len(r.Matches) != 2 {
		t.Fatalf("sent %v, results %+v, %v", sent, r, err)
	}
	m := r.Matches[0]
	if !strings.HasPrefix(m.Paper.Title, "Battery") || !strings.Contains(m.Paper.Abstract, m.Evidence) || len(m.Queries) != 2 || !strings.Contains(r.Suggestions[0], m.Paper.Title) {
		t.Fatalf("unverified overlap or bad order %+v", r)
	}
	sent = nil
	for _, qs := range [][]string{nil, {"valid", " "}, {"new approach", "  BaTTERY "}} {
		in.Queries = qs
		if _, err := CounterSearch(t.Context(), in, find); err == nil || len(sent) != 0 {
			t.Fatal("invalid queries sent", qs, sent)
		}
	}
}

func TestCounterNoNewResultsAndCancellation(t *testing.T) {
	in := CounterInput{
		Seed: CounterSeed{Queries: []string{"battery"}, Papers: []search.Paper{{Title: "battery chemistry"}}},
		Idea: "prototype", Queries: []string{"battery chemistry"},
	}
	find := func(context.Context, string, int) (search.Discovery, error) {
		return search.Discovery{Papers: in.Seed.Papers}, nil
	}
	r, err := CounterSearch(t.Context(), in, find)
	if err != nil || len(r.Matches) != 0 || r.Total != 0 || r.Warning == "" || len(r.Suggestions) == 0 {
		t.Fatal(r, err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := CounterSearch(ctx, in, find); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestCounterLive(t *testing.T) {
	if os.Getenv("COUNTER_LIVE") != "1" {
		t.Skip("opt in to search public indexes")
	}
	seed := CounterSeed{Queries: []string{"retrieval augmented generation", "citation verification"}}
	qs, err := PreviewCounter(seed)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 80*time.Second)
	defer cancel()
	client := &search.Client{Timeout: 22 * time.Second}
	report, err := CounterSearch(ctx, CounterInput{Seed: seed, Idea: "Selective retrieval and attribution", Queries: qs}, client.Discover)
	if err != nil || len(report.Matches) == 0 {
		t.Fatal(report.Warning, err)
	}
	t.Log(qs, report.Total)
	for _, m := range report.Matches {
		t.Log(m.Paper.Title)
	}
}
