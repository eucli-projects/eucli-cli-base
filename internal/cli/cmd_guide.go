package cli

import (
	"fmt"
	"strings"

	"eucli-cli-base/internal/exitcode"
	"eucli-cli-base/internal/guide"
)

func (a *appContext) cmdGuide(args []string) error {
	var pos []string
	afterDoubleDash := false
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if !afterDoubleDash && arg == "--" {
			afterDoubleDash = true
			continue
		}
		if !afterDoubleDash && strings.HasPrefix(arg, "-") && arg != "-" {
			name, inline, hasInline := splitFlag(arg)
			handled, wantHelp, err := a.consumeCommonFlag(args, &i, name, inline, hasInline)
			if err != nil {
				return err
			}
			if wantHelp {
				return printSubcommandHelp(a.stdout, "guide")
			}
			if !handled {
				return exitcode.InvalidArg(fmt.Sprintf("guide 不支持参数 %q", arg))
			}
			continue
		}
		pos = append(pos, arg)
	}

	if len(pos) > 1 {
		return exitcode.InvalidArg(fmt.Sprintf("guide 最多接受 1 个主题名，收到多余参数 %q", pos[1]))
	}
	if len(pos) == 0 {
		topics := guide.List()
		if a.jsonMode {
			return a.writeJSON(map[string]any{"topics": topics})
		}
		_, _ = fmt.Fprintln(a.stdout, "可用离线指南主题（传 <主题名> 阅读全文，或传 all 顺序读全集）：")
		for _, t := range topics {
			_, _ = fmt.Fprintf(a.stdout, "  %-12s %s —— %s\n", t.Name, t.Title, t.Summary)
		}
		return nil
	}

	name := strings.ToLower(strings.TrimSpace(pos[0]))
	if name == "all" {
		body, err := guide.ReadAll()
		if err != nil {
			return err
		}
		if a.jsonMode {
			return a.writeJSON(map[string]any{"topic": "all", "content": body})
		}
		_, _ = fmt.Fprint(a.stdout, body)
		return nil
	}

	topic, body, err := guide.Read(name)
	if err != nil {
		return err
	}
	if a.jsonMode {
		return a.writeJSON(map[string]any{"topic": topic, "content": body})
	}
	_, _ = fmt.Fprint(a.stdout, body)
	return nil
}
