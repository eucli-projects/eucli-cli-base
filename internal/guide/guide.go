package guide

import (
	"fmt"
	"strings"

	eucliclibase "eucli-cli-base"
	"eucli-cli-base/internal/exitcode"
)

// Topic describes one embedded offline guide chapter (single source of truth in docs/*.md).
type Topic struct {
	Name    string `json:"name"`
	Title   string `json:"title"`
	Summary string `json:"summary"`
	When    string `json:"when"`
	Path    string `json:"-"`
}

var catalog = []Topic{
	{
		Name:    "overview",
		Title:   "体系概览与七项 CLI 契约",
		Summary: "独立单体边界、帮助与指南分职、便携配置、双模输出、防转义通道与写操作保护",
		When:    "首次接触本 CLI 或理解整体设计原则时",
		Path:    "docs/overview.md",
	},
	{
		Name:    "usage",
		Title:   "配置、输出与安全写操作",
		Summary: "便携数据目录优先级、JSON 统一信封、语义退出码、--*-file/stdin 与乐观锁预演",
		When:    "接入自动化脚本或扩展读写子命令时",
		Path:    "docs/usage.md",
	},
}

// List returns all registered embedded guide topics.
func List() []Topic {
	out := make([]Topic, len(catalog))
	copy(out, catalog)
	return out
}

// Read returns one embedded topic's metadata and cleaned Markdown body.
func Read(name string) (Topic, string, error) {
	key := strings.ToLower(strings.TrimSpace(name))
	for _, t := range catalog {
		if t.Name == key {
			raw, err := eucliclibase.DocsFS.ReadFile(t.Path)
			if err != nil {
				return Topic{}, "", exitcode.InternalErr(fmt.Sprintf("读取内嵌指南 %q 失败", key), err)
			}
			return t, cleanDocForCLI(string(raw)), nil
		}
	}
	names := make([]string, 0, len(catalog))
	for _, t := range catalog {
		names = append(names, t.Name)
	}
	return Topic{}, "", exitcode.NotFoundErr(
		"GUIDE_NOT_FOUND",
		fmt.Sprintf("指南主题 %q 不存在；可用主题：%s（或 all）", name, strings.Join(names, ", ")),
	)
}

// ReadAll concatenates all embedded guide chapters in catalog order.
func ReadAll() (string, error) {
	var b strings.Builder
	for i, t := range catalog {
		raw, err := eucliclibase.DocsFS.ReadFile(t.Path)
		if err != nil {
			return "", exitcode.InternalErr(fmt.Sprintf("读取内嵌指南 %q 失败", t.Name), err)
		}
		if i > 0 {
			b.WriteString("\n\n---\n\n")
		}
		b.WriteString(strings.TrimSpace(cleanDocForCLI(string(raw))))
	}
	b.WriteByte('\n')
	return b.String(), nil
}

func cleanDocForCLI(raw string) string {
	lines := strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n")
	if len(lines) > 0 && strings.HasPrefix(strings.TrimSpace(lines[0]), "> 归属：") {
		lines = lines[1:]
		for len(lines) > 0 && strings.TrimSpace(lines[0]) == "" {
			lines = lines[1:]
		}
	}
	return strings.TrimSpace(strings.Join(lines, "\n")) + "\n"
}
