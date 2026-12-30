package mr

import (
	"strings"
	"testing"
)

func TestListStartsWithPendingStatuses(t *testing.T) {
	m := listModel{items: []displayItem{
		{MR: MR{URL: "https://example.invalid/1", Title: "First"}},
		{MR: MR{URL: "https://example.invalid/2", Title: "Second"}},
	}}
	view := m.View()
	if !strings.Contains(view, "First") || !strings.Contains(view, "Second") || strings.Count(view, "Loading..") != 2 {
		t.Fatalf("expected both titles and two loading statuses: %s", view)
	}
	if m.Init() == nil {
		t.Fatal("expected a status lookup command")
	}
	if (listModel{}).Init() != nil {
		t.Fatal("empty list should not start a lookup")
	}
}

func TestListUpdatesStatusesIndividually(t *testing.T) {
	m := listModel{items: []displayItem{
		{MR: MR{URL: "https://example.invalid/1"}},
		{MR: MR{URL: "https://example.invalid/2"}},
	}}
	first := statusMsg{url: m.items[0].MR.URL, status: Status{State: "merged", Title: "Fetched title"}}
	updated, next := m.Update(first)
	view := updated.View()
	if !strings.Contains(view, "Fetched title") || !strings.Contains(view, "Merged") || strings.Count(view, "Loading..") != 1 || next == nil {
		t.Fatalf("expected one fetched row and one pending row: %s", view)
	}

	// A URL outside the supported providers returns unknown without running a CLI.
	updated, next = updated.Update(next())
	view = updated.View()
	if !strings.Contains(view, "Unknown") || strings.Contains(view, "Loading..") || next != nil {
		t.Fatalf("expected the lookup chain to finish: %s", view)
	}
}

func TestLateStatusAfterRowRemoval(t *testing.T) {
	m := listModel{items: []displayItem{
		{MR: MR{URL: "https://example.invalid/removed"}},
		{MR: MR{URL: "https://example.invalid/remaining"}},
	}}
	inFlight := m.Init()
	m.items = m.items[1:]
	updated, next := m.Update(inFlight())
	if !strings.Contains(updated.View(), "Loading..") || next == nil {
		t.Fatal("a deleted row's result must not replace the remaining row's status")
	}
	updated, next = updated.Update(next())
	if !strings.Contains(updated.View(), "Unknown") || next != nil {
		t.Fatal("the remaining row should still finish loading")
	}
}
