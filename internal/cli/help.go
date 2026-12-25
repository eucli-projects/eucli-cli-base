package cli

import (
	"fmt"
	"io"

	eucliclibase "eucli-cli-base"
	"eucli-cli-base/internal/exitcode"
	"eucli-cli-base/internal/identity"
)

func printRootHelp(w io.Writer) {
	_, _ = fmt.Fprintf(w, `%s %s - %s

用法:
  %s [全局选项] <子命令> [参数...]

子命令:
  config    管理自身便携配置（show / set / reset）
  guide     阅读离线内嵌多主题指南（无参数列目录 / <主题名> / all）
  version   输出语义化版本号
  help      查看根帮助或子命令帮助

全局选项:
  --data-dir <DIR>   显式覆盖便携数据目录（优先级高于 %s 与默认便携目录）
  --json             以稳定 JSON 信封输出结果
  -v, --version      输出版本号
  -h, --help         显示帮助信息

退出码:
  0  成功
  1  内部/通用错误
  2  参数或校验错误
  3  配置或数据目录非法
  4  外部 I/O 或输入源失败
  5  目标资源不存在
  6  并发版本冲突或锁超时
`, identity.BinName, eucliclibase.Version(), identity.Summary, identity.BinName, identity.DataDirEnvVar)
}

func printSubcommandHelp(w io.Writer, sub string) error {
	switch sub {
	case "config":
		_, _ = fmt.Fprintf(w, `%s config - 管理便携配置

用法:
  %s config [show]
  %s config set [--log-level debug|info|warn|error] [--note <TEXT> | --note-file <PATH|->] [--expected-version <N>] [--dry-run]
  %s config reset [--expected-version <N>] [--dry-run]
`, identity.BinName, identity.BinName, identity.BinName, identity.BinName)
		return nil
	case "guide":
		_, _ = fmt.Fprintf(w, `%s guide - 阅读离线内嵌多主题指南

用法:
  %s guide            列出全部内嵌指南主题目录
  %s guide <主题名>   阅读指定主题全文
  %s guide all        顺序输出全部指南主题
`, identity.BinName, identity.BinName, identity.BinName, identity.BinName)
		return nil
	case "version":
		_, _ = fmt.Fprintf(w, "%s version - 输出来自 version.json 的唯一语义化版本号\n", identity.BinName)
		return nil
	case "help":
		_, _ = fmt.Fprintf(w, "%s help [config|guide|version|help] - 查看根帮助或指定子命令帮助\n", identity.BinName)
		return nil
	default:
		return exitcode.InvalidArg(fmt.Sprintf("未知帮助主题 %q（可用: config | guide | version | help）", sub))
	}
}
