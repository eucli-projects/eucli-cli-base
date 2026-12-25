package tests

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	eucliclibase "eucli-cli-base"
	"eucli-cli-base/internal/cli"
	"eucli-cli-base/internal/exitcode"
	"eucli-cli-base/internal/identity"
)

var semverThreeSegRe = regexp.MustCompile(`^\d+\.\d+\.\d+$`)

type jsonEnvelope struct {
	OK    bool            `json:"ok"`
	Data  json.RawMessage `json:"data"`
	Error *struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func runCLI(args []string, stdin string) (int, string, string) {
	var out, errBuf bytes.Buffer
	code := cli.Run(args, strings.NewReader(stdin), &out, &errBuf)
	return code, out.String(), errBuf.String()
}

func TestContractVersionAndReleaseManifestSync(t *testing.T) {
	ver := eucliclibase.Version()
	if !semverThreeSegRe.MatchString(ver) {
		t.Fatalf("version.json must hold a valid 3-segment semver, got %q", ver)
	}

	root := filepath.Join("..")
	rawManifest, err := os.ReadFile(filepath.Join(root, "eucli-cli.json"))
	if err != nil {
		t.Fatalf("read eucli-cli.json failed: %v", err)
	}
	var manifest struct {
		ID            string `json:"id"`
		VersionSource string `json:"versionSource"`
		Package       struct {
			WindowsExecutable string   `json:"windowsExecutable"`
			LinuxExecutable   string   `json:"linuxExecutable"`
			Include           []string `json:"include"`
		} `json:"package"`
		Verify struct {
			VersionArgs []string `json:"versionArgs"`
		} `json:"verify"`
	}
	if err := json.Unmarshal(rawManifest, &manifest); err != nil {
		t.Fatalf("invalid eucli-cli.json: %v", err)
	}
	if manifest.VersionSource != "version.json" {
		t.Fatalf("expected versionSource=version.json, got %q", manifest.VersionSource)
	}
	if manifest.Package.WindowsExecutable == "" || manifest.Package.LinuxExecutable == "" {
		t.Fatalf("eucli-cli.json missing executable names: %+v", manifest.Package)
	}
	for _, rel := range manifest.Package.Include {
		if _, statErr := os.Stat(filepath.Join(root, filepath.FromSlash(rel))); statErr != nil {
			t.Fatalf("eucli-cli.json include doc %q does not exist: %v", rel, statErr)
		}
	}

	code, out, errOut := runCLI([]string{"--version"}, "")
	if code != exitcode.OK || !strings.Contains(out, ver) {
		t.Fatalf("--version failed: code=%d out=%q err=%q", code, out, errOut)
	}
}

func TestContractHelpAndGuideSeparation(t *testing.T) {
	code, helpOut, _ := runCLI([]string{"--help"}, "")
	if code != exitcode.OK {
		t.Fatalf("expected --help exit 0, got %d", code)
	}
	for _, want := range []string{identity.BinName, "config", "guide", "version", "--json", "--data-dir"} {
		if !strings.Contains(helpOut, want) {
			t.Fatalf("--help missing %q:\n%s", want, helpOut)
		}
	}

	code, listOut, _ := runCLI([]string{"guide", "--json"}, "")
	if code != exitcode.OK {
		t.Fatalf("guide list failed: %d", code)
	}
	var env jsonEnvelope
	if err := json.Unmarshal([]byte(listOut), &env); err != nil || !env.OK {
		t.Fatalf("expected valid JSON envelope for guide list, got %q", listOut)
	}

	code, topicOut, _ := runCLI([]string{"guide", "overview"}, "")
	if code != exitcode.OK || !strings.Contains(topicOut, "独立单体") {
		t.Fatalf("guide overview failed: code=%d out=%q", code, topicOut)
	}

	code, allOut, _ := runCLI([]string{"guide", "all"}, "")
	if code != exitcode.OK || !strings.Contains(allOut, "便携数据目录") {
		t.Fatalf("guide all failed: code=%d out=%q", code, allOut)
	}

	code, missOut, _ := runCLI([]string{"guide", "nonexistent-topic", "--json"}, "")
	if code != exitcode.NotFound {
		t.Fatalf("expected exit %d for unknown guide topic, got %d (%s)", exitcode.NotFound, code, missOut)
	}
}

func TestContractDataDirPrecedenceAndFailFast(t *testing.T) {
	// Explicit empty --data-dir MUST fail fast with exit 3 (never fall back).
	code, out, _ := runCLI([]string{"--data-dir", "", "--json", "config", "show"}, "")
	if code != exitcode.ConfigInvalid {
		t.Fatalf("expected exit %d for empty --data-dir, got %d (%s)", exitcode.ConfigInvalid, code, out)
	}

	// Regular file passed as --data-dir MUST fail fast with exit 3.
	fileTarget := filepath.Join(t.TempDir(), "not-a-dir.txt")
	if err := os.WriteFile(fileTarget, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, _ = runCLI([]string{"--data-dir", fileTarget, "--json", "config", "show"}, "")
	if code != exitcode.ConfigInvalid {
		t.Fatalf("expected exit %d for file --data-dir, got %d (%s)", exitcode.ConfigInvalid, code, out)
	}

	// CLI --data-dir MUST override ENV without touching ENV dir.
	envDir := filepath.Join(t.TempDir(), "env-dir-never-created")
	cliDir := filepath.Join(t.TempDir(), "cli-dir")
	t.Setenv(identity.DataDirEnvVar, envDir)

	code, out, errOut := runCLI([]string{"--data-dir", cliDir, "--json", "config", "set", "--log-level", "debug"}, "")
	if code != exitcode.OK {
		t.Fatalf("config set failed: code=%d out=%q err=%q", code, out, errOut)
	}
	if _, err := os.Stat(envDir); !os.IsNotExist(err) {
		t.Fatalf("overridden ENV dir %q must never be created", envDir)
	}
}

func TestContractSelfManagedConfigAndWriteSafety(t *testing.T) {
	dataDir := filepath.Join(t.TempDir(), "data")

	// Dry-run validates without writing config.json to disk.
	code, out, errOut := runCLI([]string{"--data-dir", dataDir, "--json", "config", "set", "--log-level", "warn", "--dry-run"}, "")
	if code != exitcode.OK {
		t.Fatalf("dry-run config set failed: code=%d out=%q err=%q", code, out, errOut)
	}
	if _, err := os.Stat(filepath.Join(dataDir, "config.json")); !os.IsNotExist(err) {
		t.Fatal("--dry-run must NOT write config.json to disk")
	}

	// Real write from initial version 0 -> bumps to version 1.
	code, out, errOut = runCLI([]string{"--data-dir", dataDir, "--json", "config", "set", "--log-level", "debug", "--expected-version", "0"}, "")
	if code != exitcode.OK {
		t.Fatalf("config set v0->v1 failed: code=%d out=%q err=%q", code, out, errOut)
	}

	// Stale expected-version 0 MUST fail with exit 6 (Conflict) and leave version 1 intact!
	code, out, _ = runCLI([]string{"--data-dir", dataDir, "--json", "config", "set", "--log-level", "error", "--expected-version", "0"}, "")
	if code != exitcode.Conflict {
		t.Fatalf("expected version conflict exit %d, got %d (%s)", exitcode.Conflict, code, out)
	}
	var env jsonEnvelope
	if err := json.Unmarshal([]byte(out), &env); err != nil || env.OK || env.Error == nil || env.Error.Code != "VERSION_CONFLICT" {
		t.Fatalf("expected VERSION_CONFLICT JSON envelope, got %q", out)
	}

	// Matching expected-version 1 -> succeeds and bumps to version 2.
	code, out, errOut = runCLI([]string{"--data-dir", dataDir, "--json", "config", "set", "--log-level", "error", "--expected-version", "1"}, "")
	if code != exitcode.OK {
		t.Fatalf("config set v1->v2 failed: code=%d out=%q err=%q", code, out, errOut)
	}

	// Reset with matching expected-version 2 succeeds and bumps to version 3 with default logLevel="info".
	code, out, errOut = runCLI([]string{"--data-dir", dataDir, "--json", "config", "reset", "--expected-version", "2"}, "")
	if code != exitcode.OK || !strings.Contains(out, `"logLevel": "info"`) {
		t.Fatalf("config reset failed: code=%d out=%q err=%q", code, out, errOut)
	}
}

func TestContractFileAndStdinEscapeFreeInput(t *testing.T) {
	dataDir := filepath.Join(t.TempDir(), "data")
	tricky := "第一行：含 \"双引号\" 与 '单引号'\n第二行：含 $HOME 与 \\反斜杠\\ 🐉"

	// Stdin channel via `--note-file -`.
	code, out, errOut := runCLI([]string{"--data-dir", dataDir, "--json", "config", "set", "--note-file", "-"}, tricky)
	if code != exitcode.OK {
		t.Fatalf("stdin --note-file - failed: code=%d out=%q err=%q", code, out, errOut)
	}
	code, showOut, _ := runCLI([]string{"--data-dir", dataDir, "--json", "config", "show"}, "")
	if code != exitcode.OK {
		t.Fatalf("config show failed: %d", code)
	}
	var parsed struct {
		OK   bool `json:"ok"`
		Data struct {
			Config struct {
				Note string `json:"note"`
			} `json:"config"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(showOut), &parsed); err != nil || parsed.Data.Config.Note != tricky {
		t.Fatalf("stdin note mismatch: got=%q want=%q (raw=%s)", parsed.Data.Config.Note, tricky, showOut)
	}

	// Mutual exclusion: `--note` and `--note-file` together MUST fail with exit 2.
	code, _, _ = runCLI([]string{"--data-dir", dataDir, "--json", "config", "set", "--note", "a", "--note-file", "-"}, "b")
	if code != exitcode.InvalidArgument {
		t.Fatalf("expected exit %d when both --note and --note-file provided, got %d", exitcode.InvalidArgument, code)
	}

	// Real file input via `--note-file <path>`.
	noteFile := filepath.Join(t.TempDir(), "note.txt")
	if err := os.WriteFile(noteFile, []byte("from-file\nline2"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, _, errOut := runCLI([]string{"--data-dir", dataDir, "config", "set", "--note-file", noteFile}, ""); code != exitcode.OK {
		t.Fatalf("real --note-file failed: code=%d err=%q", code, errOut)
	}
}

func TestContractFlagSafetyEdgeCases(t *testing.T) {
	dataDir := filepath.Join(t.TempDir(), "edge-data")

	// 1. Explicit empty ENV var MUST fail fast with exit 3 (never fall back to portable).
	t.Setenv(identity.DataDirEnvVar, "")
	if code, _, _ := runCLI([]string{"--json", "config", "show"}, ""); code != exitcode.ConfigInvalid {
		t.Fatalf("expected exit %d for explicit empty ENV, got %d", exitcode.ConfigInvalid, code)
	}
	_ = os.Unsetenv(identity.DataDirEnvVar)

	// 2. `--dry-run=false` MUST write to disk; `--dry-run=banana` MUST fail with exit 2.
	if code, _, _ := runCLI([]string{"--data-dir", dataDir, "config", "set", "--log-level", "warn", "--dry-run=banana"}, ""); code != exitcode.InvalidArgument {
		t.Fatalf("expected exit %d for --dry-run=banana, got %d", exitcode.InvalidArgument, code)
	}
	if code, _, errOut := runCLI([]string{"--data-dir", dataDir, "config", "set", "--log-level", "warn", "--dry-run=false"}, ""); code != exitcode.OK {
		t.Fatalf("expected --dry-run=false to write cleanly, got code=%d err=%q", code, errOut)
	}
	if _, err := os.Stat(filepath.Join(dataDir, "config.json")); err != nil {
		t.Fatalf("--dry-run=false failed to persist config.json: %v", err)
	}

	// 3. `-v` on destructive subcommand MUST fail with exit 2 (never silently execute reset!).
	if code, _, _ := runCLI([]string{"--data-dir", dataDir, "config", "reset", "-v"}, ""); code != exitcode.InvalidArgument {
		t.Fatalf("expected exit %d for `config reset -v`, got %d", exitcode.InvalidArgument, code)
	}

	// 4. Value-taking subcommand flags must NOT have `-h` or `--json` stolen as global flags.
	for _, val := range []string{"-h", "--help", "--json", "--"} {
		if code, _, errOut := runCLI([]string{"--data-dir", dataDir, "config", "set", "--note", val}, ""); code != exitcode.OK {
			t.Fatalf("--note %q was stolen by parser: code=%d err=%q", val, code, errOut)
		}
		_, showOut, _ := runCLI([]string{"--data-dir", dataDir, "--json", "config", "show"}, "")
		var parsed struct {
			Data struct {
				Config struct {
					Note string `json:"note"`
				} `json:"config"`
			} `json:"data"`
		}
		if err := json.Unmarshal([]byte(showOut), &parsed); err != nil || parsed.Data.Config.Note != val {
			t.Fatalf("--note %q did not persist verbatim, got %q", val, parsed.Data.Config.Note)
		}
	}

	// 5. `--` stops flag parsing cleanly (positional args rejected with exit 2).
	if code, _, _ := runCLI([]string{"--data-dir", dataDir, "config", "set", "--", "--note", "x"}, ""); code != exitcode.InvalidArgument {
		t.Fatalf("expected exit %d for args after --, got %d", exitcode.InvalidArgument, code)
	}

	// 6. Unknown flag on guide returns exit 2 (not exit 5); `help help` succeeds.
	if code, _, _ := runCLI([]string{"guide", "--unknown-flag"}, ""); code != exitcode.InvalidArgument {
		t.Fatalf("expected exit %d for `guide --unknown-flag`, got %d", exitcode.InvalidArgument, code)
	}
	if code, _, _ := runCLI([]string{"help", "help"}, ""); code != exitcode.OK {
		t.Fatalf("expected exit 0 for `help help`, got %d", code)
	}
}
