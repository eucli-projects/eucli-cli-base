package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"eucli-cli-base/internal/datadir"
	"eucli-cli-base/internal/exitcode"
	"eucli-cli-base/internal/identity"
)

// Config holds the portable CLI configuration with monotonic optimistic-lock versioning.
type Config struct {
	Version  int    `json:"version"`
	LogLevel string `json:"logLevel"`
	Note     string `json:"note"`
}

// DefaultConfig returns the clean stranger-perspective initial configuration.
func DefaultConfig() Config {
	return Config{
		Version:  0,
		LogLevel: "info",
		Note:     "",
	}
}

// Validate enforces strict schema invariants on Config.
func (c Config) Validate() error {
	if c.Version < 0 {
		return fmt.Errorf("配置版本号不能为负数（收到 %d）", c.Version)
	}
	switch c.LogLevel {
	case "debug", "info", "warn", "error":
		return nil
	default:
		return fmt.Errorf("非法日志级别 %q（可选: debug | info | warn | error）", c.LogLevel)
	}
}

// UpdateRequest describes a partial write against the portable configuration.
type UpdateRequest struct {
	ExpectedVersion *int
	DryRun          bool
	LogLevel        *string
	Note            *string
}

// Store manages atomic, lock-serialized reads and writes in a resolved portable data dir.
type Store struct {
	dir datadir.Resolved
}

func New(dir datadir.Resolved) *Store {
	return &Store{dir: dir}
}

func (s *Store) configPath() string {
	return filepath.Join(s.dir.Path, identity.ConfigFileName)
}

// Load reads config.json, returning DefaultConfig when the file has not yet been created.
// A corrupted config.json fails fast (exit 3) rather than silently resetting user state.
func (s *Store) Load() (Config, error) {
	raw, err := os.ReadFile(s.configPath())
	if err != nil {
		if os.IsNotExist(err) {
			return DefaultConfig(), nil
		}
		return Config{}, exitcode.ConfigErr("CONFIG_READ_FAILED", fmt.Sprintf("读取配置文件失败: %v", err), err)
	}
	var cfg Config
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return Config{}, exitcode.ConfigErr("CONFIG_CORRUPT", fmt.Sprintf("配置文件 JSON 损坏（拒绝静默回退默认值）: %v", err), err)
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, exitcode.ConfigErr("CONFIG_INVALID", err.Error(), err)
	}
	return cfg, nil
}

// Update applies req with optional optimistic-lock CAS and dry-run validation.
func (s *Store) Update(req UpdateRequest) (Config, error) {
	if req.DryRun {
		cur, err := s.Load()
		if err != nil {
			return Config{}, err
		}
		return applyUpdate(cur, req)
	}

	var saved Config
	err := s.dir.WithWriteLock(func() error {
		cur, err := s.Load()
		if err != nil {
			return err
		}
		next, err := applyUpdate(cur, req)
		if err != nil {
			return err
		}
		if err := s.saveLocked(next); err != nil {
			return err
		}
		saved = next
		return nil
	})
	return saved, err
}

// Reset restores default field values while incrementing the optimistic-lock version.
func (s *Store) Reset(expectedVersion *int, dryRun bool) (Config, error) {
	def := DefaultConfig()
	return s.Update(UpdateRequest{
		ExpectedVersion: expectedVersion,
		DryRun:          dryRun,
		LogLevel:        &def.LogLevel,
		Note:            &def.Note,
	})
}

func applyUpdate(cur Config, req UpdateRequest) (Config, error) {
	if req.ExpectedVersion != nil && *req.ExpectedVersion != cur.Version {
		return Config{}, exitcode.ConflictErr(
			"VERSION_CONFLICT",
			fmt.Sprintf("配置版本冲突：期望版本 %d，当前实际版本 %d", *req.ExpectedVersion, cur.Version),
		).WithDetail("expectedVersion", *req.ExpectedVersion).WithDetail("actualVersion", cur.Version)
	}
	next := cur
	if req.LogLevel != nil {
		next.LogLevel = strings.ToLower(strings.TrimSpace(*req.LogLevel))
	}
	if req.Note != nil {
		next.Note = *req.Note
	}
	if err := next.Validate(); err != nil {
		return Config{}, exitcode.InvalidArg(err.Error())
	}
	next.Version = cur.Version + 1
	return next, nil
}

func (s *Store) saveLocked(cfg Config) error {
	raw, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return exitcode.InternalErr("序列化配置失败", err)
	}
	raw = append(raw, '\n')
	return s.dir.AtomicWrite(identity.ConfigFileName, raw, 0o644)
}
