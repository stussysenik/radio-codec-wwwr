package provenance

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestAppendWritesJSONLine(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	ledger, err := New(root)
	if err != nil {
		t.Fatalf("new ledger: %v", err)
	}

	if err := ledger.Append(Event{
		Timestamp: time.Date(2026, 4, 3, 4, 10, 5, 0, time.UTC),
		Kind:      "test.event",
		Data:      map[string]string{"hello": "world"},
	}); err != nil {
		t.Fatalf("append event: %v", err)
	}

	contents, err := os.ReadFile(filepath.Join(root, "events.jsonl"))
	if err != nil {
		t.Fatalf("read events file: %v", err)
	}

	text := string(contents)
	if !strings.Contains(text, "\"kind\":\"test.event\"") {
		t.Fatalf("expected event kind in ledger, got %q", text)
	}
}
