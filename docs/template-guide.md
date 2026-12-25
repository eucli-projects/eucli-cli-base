> 归属：[文档总索引](./README.md)

# 模板克隆与改名指南

基于 `eucli-cli-base` 创建新的独立 CLI 项目时，只需完成以下定序替换即可进入业务开发：

## 一、六处必改身份与印记清单

1. **身份单一事实源**：修改 `internal/identity/identity.go` 中的命令名、便携数据目录名、环境变量名与锁文件名。
2. **Go 模块、内嵌包与入口目录**：更新根目录 `go.mod`、`embed.go` 包名与 `.golangci.yml` 的模块名，重命名 `cmd/eucli-cli/` 为 `cmd/<新命令名>/`（同步替换 `cmd/`、`internal/`、`tests/` 内的模块导入前缀）；如同步改名 `.dev-tools/go.mod`，一并更新 `.dev-tools/.golangci.yml` 与根 `.golangci.yml` 的 `depguard` 目标名。
3. **版本、发布清单与云端构建路径**：更新 `version.json`、`eucli-cli.json`（`id`、`name`、`description` 与双平台可执行文件名），以及 `.github/workflows/release.yml` 和 `.github/workflows/ci.yml` 中的构建目标路径与产物名。
4. **模板版本印记**：编辑 `eucli-templates.json`——移除模板仓专用的 `self` 字段，在 `templates` 中追加 `"eucli-cli-base": "<当前对齐版本号>"`（并按需删除模板自身的 `CHANGELOG.md` 改为项目自己的变更记录）；日后升级上游模板时按版本号差量手动合并并更新印记。
5. **动作与忽略配置**：同步更新 `eucli-run.json`（构建与可复现验证目标路径）、`.gitignore` 与 `.gitleaks.toml` 中的便携数据目录名。
6. **文档与内嵌指南**：更新 `README.md`、`docs/overview.md`、`docs/usage.md`，并按需在 `internal/guide/` 增补新业务专题（同步加入 `eucli-cli.json` 的 `include` 列表）。

## 二、扩展业务子命令建议

- 在 `internal/cli/` 按一命令一文件新增子命令，复用统一的 `ioinput`、`datadir`、`store`、`exitcode` 与双模渲染器；
- 新增领域测试统一挂入 `tests/`（契约测试、黑盒 E2E、固定种子属性/模糊测试、基准测试），保留 `tests/cli_contract_test.go` 持续守护 CLI 基础七项规范不退化。
