# Changelog

本仓库遵循三段式语义化版本规范（`MAJOR.MINOR.PATCH`），每次发版同步打对应 `vX.Y.Z` Git 标签并在本文件记录面向下游的变更摘要。

## [0.3.0] - 2026-12-26

- 对齐上游 `eucli-test-base@0.6.0`：同步引入可运行去硬编码占位入口 `verify-path-centralization`（路径与文件名函数化归口，注册为 `atom-verify-path-centralization` 并接入 `verify-placeholders`），同步补齐根 `README.md` 与 `.dev-tools/README.md` 一跳索引；本仓为纯无界面独立单体 CLI 模板，按需裁剪上游 `verify-visual-tokens` 占位。

## [0.2.0] - 2026-12-26

- 对齐上游 `eucli-test-base@0.5.0`：同步升级 `verify-test-system` 元自检（新增跨语言单文件行数上限 `SIZE-01`、`CI-01`/`CI-02` 工作流并发与防重触发门禁、`AP-01` 硬编码超时静态反模式、按需激活多栈 Lint `LINT-09`/`LINT-10`/`LINT-11` 与仓根同级目录隔离 `ISO-02`）。
- 同步升级 `common/actionrunner`、`common/localinst`（修复 Unix 进程组孙进程遗留清扫并补齐基准基线回归辅助）与 `common/toolutil`（新增占位验证执行器 `PlaceholderSpec` / `RunPlaceholder`）。
- 同步升级 `verify-repro-build`（支持通用命令与归档逐项差异定位）并新增 `verify-benchmark` 性能基准验收原子（注册为 `atom-verify-benchmark` 并接入 `verify-instances-local`）。
- 引入适用于纯独立单体 CLI 的 6 颗按仓定制可运行占位验证入口（`verify-functional`、`verify-data-migration`、`verify-extension-install`、`verify-subprocess-safety`、`verify-security-policy`、`verify-build-cache`），统一经 `verify-placeholders` 接入 `verify-instances-local` 并补齐根 `README.md` 与 `.dev-tools/README.md` 一跳索引。

## [0.1.0] - 2026-12-25

- 初始化纯标准库 Go 独立单体 CLI 白板参考模板，内置全部七项 CLI 本体规范、分层契约/E2E/属性/基准测试与三平台云端发布接入。
- 接入根层 `eucli-templates.json`、`CHANGELOG.md` 与 `TPL-01` 模板版本印记强校验，对齐上游 `eucli-repo-base@0.1.0` 与 `eucli-test-base@0.1.0`。
