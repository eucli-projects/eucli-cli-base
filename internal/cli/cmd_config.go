package cli

import (
	"fmt"
	"strconv"
	"strings"

	"eucli-cli-base/internal/exitcode"
	"eucli-cli-base/internal/ioinput"
	"eucli-cli-base/internal/store"
)

func (a *appContext) cmdConfig(args []string) error {
	sub := "show"
	rest := args
	if len(args) > 0 {
		first := args[0]
		if first == "-h" || first == "--help" {
			return printSubcommandHelp(a.stdout, "config")
		}
		if !strings.HasPrefix(first, "-") {
			sub = strings.ToLower(first)
			rest = args[1:]
		}
	}
	switch sub {
	case "show":
		return a.cmdConfigShow(rest)
	case "set":
		return a.cmdConfigSet(rest)
	case "reset":
		return a.cmdConfigReset(rest)
	default:
		return exitcode.InvalidArg(fmt.Sprintf("config 未知子命令 %q（支持 show / set / reset）", sub))
	}
}

func (a *appContext) cmdConfigShow(rest []string) error {
	afterDoubleDash := false
	for i := 0; i < len(rest); i++ {
		arg := rest[i]
		if !afterDoubleDash && arg == "--" {
			afterDoubleDash = true
			continue
		}
		if !afterDoubleDash && strings.HasPrefix(arg, "-") && arg != "-" {
			name, inline, hasInline := splitFlag(arg)
			handled, wantHelp, err := a.consumeCommonFlag(rest, &i, name, inline, hasInline)
			if err != nil {
				return err
			}
			if wantHelp {
				return printSubcommandHelp(a.stdout, "config")
			}
			if handled {
				continue
			}
		}
		return exitcode.InvalidArg(fmt.Sprintf("config show 不支持参数 %q", arg))
	}

	st, resolved, err := a.openStore()
	if err != nil {
		return err
	}
	cfg, err := st.Load()
	if err != nil {
		return err
	}
	if a.jsonMode {
		return a.writeJSON(map[string]any{"dataDir": resolved, "config": cfg})
	}
	_, _ = fmt.Fprintf(a.stdout, "数据目录: %s（来源：%s）\n", resolved.Path, resolved.Source)
	_, _ = fmt.Fprintf(a.stdout, "配置版本: %d\n", cfg.Version)
	_, _ = fmt.Fprintf(a.stdout, "日志级别: %s\n", cfg.LogLevel)
	_, _ = fmt.Fprintf(a.stdout, "备注内容: %q\n", cfg.Note)
	return nil
}

func (a *appContext) cmdConfigSet(rest []string) error {
	req, changed, wantHelp, err := a.parseConfigSetArgs(rest)
	if err != nil {
		return err
	}
	if wantHelp {
		return printSubcommandHelp(a.stdout, "config")
	}
	if !changed {
		return exitcode.InvalidArg("config set 未指定任何配置项（可用 --log-level / --note / --note-file）")
	}
	st, resolved, err := a.openStore()
	if err != nil {
		return err
	}
	saved, err := st.Update(req)
	if err != nil {
		return err
	}
	if a.jsonMode {
		return a.writeJSON(map[string]any{"dryRun": req.DryRun, "dataDir": resolved, "config": saved})
	}
	if req.DryRun {
		_, _ = fmt.Fprintf(a.stdout, "[预演] 配置校验通过（目标版本=%d，日志级别=%s，未写入磁盘）\n", saved.Version, saved.LogLevel)
		return nil
	}
	_, _ = fmt.Fprintf(a.stdout, "已更新便携配置（版本=%d，日志级别=%s，目录=%s）\n", saved.Version, saved.LogLevel, resolved.Path)
	return nil
}

func (a *appContext) cmdConfigReset(rest []string) error {
	var expectedVer *int
	dryRun := false
	afterDoubleDash := false

	for i := 0; i < len(rest); i++ {
		arg := rest[i]
		if !afterDoubleDash && arg == "--" {
			afterDoubleDash = true
			continue
		}
		if afterDoubleDash || !strings.HasPrefix(arg, "-") || arg == "-" {
			return exitcode.InvalidArg(fmt.Sprintf("config reset 不支持位置参数 %q", arg))
		}
		name, inline, hasInline := splitFlag(arg)
		switch name {
		case "--dry-run":
			val, err := parseBoolFlag(name, inline, hasInline)
			if err != nil {
				return err
			}
			dryRun = val
		case "--expected-version":
			raw, err := consumeFlagValue(rest, &i, name, inline, hasInline)
			if err != nil {
				return err
			}
			v, err := parseNonNegInt(raw, name)
			if err != nil {
				return err
			}
			expectedVer = &v
		default:
			handled, wantHelp, err := a.consumeCommonFlag(rest, &i, name, inline, hasInline)
			if err != nil {
				return err
			}
			if wantHelp {
				return printSubcommandHelp(a.stdout, "config")
			}
			if !handled {
				return exitcode.InvalidArg(fmt.Sprintf("config reset 不支持参数 %q", arg))
			}
		}
	}

	st, resolved, err := a.openStore()
	if err != nil {
		return err
	}
	saved, err := st.Reset(expectedVer, dryRun)
	if err != nil {
		return err
	}
	if a.jsonMode {
		return a.writeJSON(map[string]any{"dryRun": dryRun, "dataDir": resolved, "config": saved})
	}
	if dryRun {
		_, _ = fmt.Fprintf(a.stdout, "[预演] 重置配置校验通过（目标版本=%d，未写入磁盘）\n", saved.Version)
		return nil
	}
	_, _ = fmt.Fprintf(a.stdout, "已重置便携配置为默认值（版本=%d，目录=%s）\n", saved.Version, resolved.Path)
	return nil
}

type configSetParseState struct {
	req           store.UpdateRequest
	changed       bool
	noteDirectSet bool
	noteDirectVal string
	noteFileSet   bool
	noteFilePath  string
}

func (a *appContext) parseConfigSetArgs(rest []string) (store.UpdateRequest, bool, bool, error) {
	var st configSetParseState
	afterDoubleDash := false

	for i := 0; i < len(rest); i++ {
		arg := rest[i]
		if !afterDoubleDash && arg == "--" {
			afterDoubleDash = true
			continue
		}
		if afterDoubleDash || !strings.HasPrefix(arg, "-") || arg == "-" {
			return st.req, false, false, exitcode.InvalidArg(fmt.Sprintf("config set 不支持位置参数 %q", arg))
		}
		wantHelp, err := a.applyConfigSetFlag(rest, &i, arg, &st)
		if err != nil {
			return st.req, false, false, err
		}
		if wantHelp {
			return st.req, false, true, nil
		}
	}

	inputSess := ioinput.NewSession(a.stdin)
	noteText, noteProvided, err := inputSess.ReadTextOption(st.noteDirectSet, st.noteDirectVal, st.noteFileSet, st.noteFilePath, "note")
	if err != nil {
		return st.req, false, false, err
	}
	if noteProvided {
		st.req.Note = &noteText
		st.changed = true
	}
	return st.req, st.changed, false, nil
}

func (a *appContext) applyConfigSetFlag(rest []string, idx *int, arg string, st *configSetParseState) (bool, error) {
	name, inline, hasInline := splitFlag(arg)
	switch name {
	case "--dry-run":
		val, err := parseBoolFlag(name, inline, hasInline)
		if err != nil {
			return false, err
		}
		st.req.DryRun = val
		return false, nil
	case "--log-level":
		raw, err := consumeFlagValue(rest, idx, name, inline, hasInline)
		if err != nil {
			return false, err
		}
		st.req.LogLevel = &raw
		st.changed = true
		return false, nil
	case "--note":
		raw, err := consumeFlagValue(rest, idx, name, inline, hasInline)
		if err != nil {
			return false, err
		}
		st.noteDirectSet = true
		st.noteDirectVal = raw
		return false, nil
	case "--note-file":
		raw, err := consumeFlagValue(rest, idx, name, inline, hasInline)
		if err != nil {
			return false, err
		}
		st.noteFileSet = true
		st.noteFilePath = raw
		return false, nil
	case "--expected-version":
		raw, err := consumeFlagValue(rest, idx, name, inline, hasInline)
		if err != nil {
			return false, err
		}
		v, err := parseNonNegInt(raw, name)
		if err != nil {
			return false, err
		}
		st.req.ExpectedVersion = &v
		return false, nil
	default:
		handled, wantHelp, err := a.consumeCommonFlag(rest, idx, name, inline, hasInline)
		if err != nil {
			return false, err
		}
		if wantHelp {
			return true, nil
		}
		if !handled {
			return false, exitcode.InvalidArg(fmt.Sprintf("config set 不支持参数 %q", arg))
		}
		return false, nil
	}
}

func parseNonNegInt(raw, flagName string) (int, error) {
	v, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || v < 0 {
		return 0, exitcode.InvalidArg(fmt.Sprintf("%s 必须是非负整数，收到 %q", flagName, raw))
	}
	return v, nil
}
