package tests

import (
	"math/rand/v2"
	"path/filepath"
	"testing"
	"unicode/utf8"

	"eucli-cli-base/internal/datadir"
	"eucli-cli-base/internal/store"
)

var highRiskNotes = []string{
	"",
	"   ",
	"中文与 emoji 🐉",
	"line1\nline2\r\n\"double\" 'single' \\slash\\",
	"../traversal/path",
	"__proto__",
	"constructor",
	"$HOME %APPDATA% `backtick`",
}

func TestPropertyConfigRoundTripMonotonicVersion(t *testing.T) {
	resolved, err := datadir.Resolve(true, filepath.Join(t.TempDir(), "prop-data"))
	if err != nil {
		t.Fatal(err)
	}
	st := store.New(resolved)
	rng := rand.New(rand.NewPCG(20261225, 42))
	levels := []string{"debug", "info", "warn", "error"}

	for step := 1; step <= 25; step++ {
		note := highRiskNotes[rng.IntN(len(highRiskNotes))]
		level := levels[rng.IntN(len(levels))]
		expectedVer := step - 1

		saved, err := st.Update(store.UpdateRequest{
			ExpectedVersion: &expectedVer,
			LogLevel:        &level,
			Note:            &note,
		})
		if err != nil {
			t.Fatalf("step %d update failed: %v", step, err)
		}
		if saved.Version != step {
			t.Fatalf("step %d version mismatch: got %d", step, saved.Version)
		}
		loaded, err := st.Load()
		if err != nil {
			t.Fatalf("step %d load failed: %v", step, err)
		}
		if loaded.Note != note || loaded.LogLevel != level || loaded.Version != step {
			t.Fatalf("step %d round-trip mismatch: got %+v", step, loaded)
		}
	}
}

func FuzzConfigNoteRoundTrip(f *testing.F) {
	for _, s := range highRiskNotes {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, note string) {
		if !utf8.ValidString(note) {
			t.Skip("JSON strings are defined over valid UTF-8 text")
		}
		resolved, err := datadir.Resolve(true, filepath.Join(t.TempDir(), "fuzz-data"))
		if err != nil {
			t.Fatal(err)
		}
		st := store.New(resolved)
		if _, err := st.Update(store.UpdateRequest{Note: &note}); err != nil {
			t.Fatalf("update failed for note %q: %v", note, err)
		}
		loaded, err := st.Load()
		if err != nil {
			t.Fatalf("load failed: %v", err)
		}
		if loaded.Note != note {
			t.Fatalf("round-trip mismatch: got %q want %q", loaded.Note, note)
		}
	})
}
