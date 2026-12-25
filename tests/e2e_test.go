package tests

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"

	eucliclibase "eucli-cli-base"
	"eucli-cli-base/internal/identity"
)

func buildBinaryForE2E(t *testing.T) string {
	t.Helper()
	binDir := t.TempDir()
	name := identity.BinName
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	binPath := filepath.Join(binDir, name)
	cmd := exec.Command("go", "build", "-o", binPath, "../cmd/"+identity.BinName)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go build CLI binary failed: %v\n%s", err, string(out))
	}
	return binPath
}

func TestE2EPortableZeroCWDPollutionAndStdin(t *testing.T) {
	binPath := buildBinaryForE2E(t)
	emptyCWD := t.TempDir()

	// Ensure ambient env var is unset (not empty string!) so portable default is exercised.
	t.Setenv(identity.DataDirEnvVar, "")
	_ = os.Unsetenv(identity.DataDirEnvVar)

	// 1. Check --version matches single source of truth.
	vCmd := exec.Command(binPath, "--version")
	vCmd.Dir = emptyCWD
	vOut, err := vCmd.CombinedOutput()
	if err != nil || !strings.Contains(string(vOut), eucliclibase.Version()) {
		t.Fatalf("--version failed: err=%v out=%q", err, string(vOut))
	}

	// 2. Write via stdin (`--note-file -`) in default portable mode from empty CWD.
	payload := "多行便携测试\n\"quotes\" & $ENV_VAR \\path\\"
	wCmd := exec.Command(binPath, "--json", "config", "set", "--note-file", "-")
	wCmd.Dir = emptyCWD
	wCmd.Stdin = strings.NewReader(payload)
	if out, err := wCmd.CombinedOutput(); err != nil {
		t.Fatalf("portable config set failed: %v\n%s", err, string(out))
	}

	// Empty CWD MUST remain 100% spotless!
	entries, err := os.ReadDir(emptyCWD)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("CWD pollution detected! unexpected entries: %v", entries)
	}

	// Portable data MUST have landed next to executable (`<exeDir>/<DataDirSubfolder>`).
	expectedCfg := filepath.Join(filepath.Dir(binPath), identity.DataDirSubfolder, "config.json")
	if _, err := os.Stat(expectedCfg); err != nil {
		t.Fatalf("expected portable config at %q, stat err=%v", expectedCfg, err)
	}

	// Read back via --json and verify verbatim round-trip.
	rCmd := exec.Command(binPath, "--json", "config", "show")
	rCmd.Dir = emptyCWD
	var stdout bytes.Buffer
	rCmd.Stdout = &stdout
	if err := rCmd.Run(); err != nil {
		t.Fatalf("config show failed: %v", err)
	}
	var res struct {
		OK   bool `json:"ok"`
		Data struct {
			DataDir struct {
				Source string `json:"source"`
			} `json:"dataDir"`
			Config struct {
				Version int    `json:"version"`
				Note    string `json:"note"`
			} `json:"config"`
		} `json:"data"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &res); err != nil {
		t.Fatalf("invalid JSON from config show: %v\n%s", err, stdout.String())
	}
	if !res.OK || res.Data.DataDir.Source != "portable" || res.Data.Config.Version != 1 || res.Data.Config.Note != payload {
		t.Fatalf("unexpected portable show payload: %+v", res)
	}
}

func TestE2EConcurrentWritesSerializedByFileLock(t *testing.T) {
	binPath := buildBinaryForE2E(t)
	dataDir := filepath.Join(t.TempDir(), "concurrent-data")
	emptyCWD := t.TempDir()

	const workers = 6
	var wg sync.WaitGroup
	errs := make(chan error, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			cmd := exec.Command(binPath, "--data-dir", dataDir, "--json", "config", "set", "--note", "worker")
			cmd.Dir = emptyCWD
			if out, err := cmd.CombinedOutput(); err != nil {
				errs <- &exec.ExitError{}
				t.Errorf("worker %d failed: %v (%s)", idx, err, string(out))
			}
		}(i)
	}
	wg.Wait()
	close(errs)
	if len(errs) > 0 {
		t.Fatalf("%d concurrent writes failed", len(errs))
	}

	cmd := exec.Command(binPath, "--data-dir", dataDir, "--json", "config", "show")
	cmd.Dir = emptyCWD
	raw, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("config show after concurrent writes failed: %v (%s)", err, string(raw))
	}
	var res struct {
		Data struct {
			Config struct {
				Version int `json:"version"`
			} `json:"config"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &res); err != nil {
		t.Fatalf("corrupt config.json after concurrent writes: %v (%s)", err, string(raw))
	}
	if res.Data.Config.Version != workers {
		t.Fatalf("lost update under concurrent writes: version=%d want=%d", res.Data.Config.Version, workers)
	}
}
