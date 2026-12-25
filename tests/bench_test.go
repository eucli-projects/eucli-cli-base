package tests

import (
	"path/filepath"
	"testing"

	"eucli-cli-base/internal/guide"
)

func BenchmarkConfigShowJSON(b *testing.B) {
	dataDir := filepath.Join(b.TempDir(), "bench-data")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		code, _, _ := runCLI([]string{"--data-dir", dataDir, "--json", "config", "show"}, "")
		if code != 0 {
			b.Fatalf("config show failed with exit %d", code)
		}
	}
}

func BenchmarkGuideReadAll(b *testing.B) {
	for i := 0; i < b.N; i++ {
		if _, err := guide.ReadAll(); err != nil {
			b.Fatalf("guide.ReadAll failed: %v", err)
		}
	}
}
