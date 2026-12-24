package timekit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDecide(t *testing.T) {
	cases := []struct {
		fresh            bool
		oldHash, newHash string
		want             string
	}{
		{fresh: true, oldHash: "", newHash: "abc", want: "new"},
		{fresh: false, oldHash: "abc", newHash: "abc", want: ""},
		{fresh: false, oldHash: "abc", newHash: "def", want: "changed"},
		{fresh: false, oldHash: "", newHash: "def", want: ""},
		{fresh: false, oldHash: "abc", newHash: "", want: ""},
	}
	for _, c := range cases {
		if got := decide(c.fresh, c.oldHash, c.newHash); got != c.want {
			t.Errorf("decide(%v, %q, %q) = %q, want %q", c.fresh, c.oldHash, c.newHash, got, c.want)
		}
	}
}

func TestMemoRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "state.json")

	if _, fresh := loadMemo(path); !fresh {
		t.Fatal("loadMemo on missing file: fresh = false, want true")
	}

	m := &memo{ID: newID(), Hash: "deadbeef", First: time.Now().UTC().Truncate(time.Second), Kind: "new"}
	saveMemo(path, m)

	got, fresh := loadMemo(path)
	if fresh {
		t.Fatal("loadMemo on existing file: fresh = true, want false")
	}
	if got.ID != m.ID || got.Hash != m.Hash || !got.First.Equal(m.First) || got.Kind != m.Kind {
		t.Errorf("round trip = %+v, want %+v", got, m)
	}

	if err := os.WriteFile(path, []byte("{invalid"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, fresh := loadMemo(path); !fresh {
		t.Error("loadMemo on corrupt file: fresh = false, want true")
	}
}

func TestNewIDShape(t *testing.T) {
	id := newID()
	if len(id) != 36 {
		t.Fatalf("newID() = %q, length %d, want 36", id, len(id))
	}
	if id[8] != '-' || id[13] != '-' || id[18] != '-' || id[23] != '-' {
		t.Errorf("newID() = %q, not in uuid shape", id)
	}
	if newID() == id {
		t.Error("newID() returned the same value twice")
	}
}

func TestSummary(t *testing.T) {
	m := &memo{
		ID:    "01234567-89ab-cdef-0123-456789abcdef",
		Hash:  "aaaaaaaaaaaabbbbccccdddd",
		First: time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC),
	}
	inf := info{host: "testbox", ips: "10.1.2.3", pub: "203.0.113.7"}

	text := summary(m, "new", inf)
	for _, want := range []string{
		"new instance",
		"01234567",
		"host: testbox",
		"ip: 10.1.2.3 pub: 203.0.113.7",
		"bin: aaaaaaaaaaaa",
		"first: 2026-12-24T12:00:00Z",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("summary missing %q:\n%s", want, text)
		}
	}

	text = summary(m, "changed", info{host: "h"})
	if !strings.Contains(text, "binary changed") || !strings.Contains(text, "ip: - pub: -") {
		t.Errorf("summary with empty info wrong:\n%s", text)
	}
}
