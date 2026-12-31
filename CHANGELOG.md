# Changelog

本仓库遵循三段式语义化版本规范（`MAJOR.MINOR.PATCH`），每次发版同步打对应 `vX.Y.Z` Git 标签并在本文件记录面向下游的变更摘要。

## [0.5.1] - 2026-12-31

- 优化 `.github/workflows/ci.yml` 与 `.github/workflows/release.yml` 的 `actions/setup-go` 配置：由精确读取 `go-version-file: go.mod` 改为向上兼容范围 `go-version: '^1.24.0'`，在云端构建机直接命中预装 Go 工具链，省去每次现场下载解压耗时。

## [0.5.0] - 2026-12-26

- 对齐上游 `eucli-test-base@0.8.0`：将原先内嵌在 `verify-test-system` 中的技术栈有界静态检查拆离为两颗平级「通用基线 + 高信息量模板提示」原子——`verify-lint-baseline`（`atom-verify-lint-baseline`，递归扫描全仓 Rust/TS/Python 严格 Lint 基线）与 `verify-timeout-baseline`（`atom-verify-timeout-baseline`，无 `tsconfig.json` 前置地全仓扫描非测试 Go 与 JS/TS 一刀切硬编码超时字面量），统一接入 `verify-static`。
- 同步 `common/toolutil` 跨原子共享源码扫描与路径解析原语，`verify-test-system` 回归纯技术栈无关元自检；同步更新根 `README.md`、`.dev-tools/README.md` 与 `.dev-tools/common/README.md` 一跳索引。

## [0.4.0] - 2026-12-26

- 对齐上游 `eucli-test-base@0.7.0`：升级 `common/toolutil/placeholder.go`（新增占位编号 `Checklist` 与 `BaselineNoticeSpec` / `PrintBaselineNotice` 通用基线模板提示原语），同步引入跨清单版本一致性与单一事实源通用基线验证原子 `verify-ssot`（注册为 `atom-verify-ssot` 并接入 `verify-static`，自动校验 `eucli-templates.json` 与 `version.json` 一致性）。
- 为 `verify-build-cache` 与 `verify-path-centralization` 两颗占位补充 3 项结构化核查清单，继续按需裁剪纯 UI 占位 `verify-visual-tokens`；同步更新根 `README.md`、`.dev-tools/README.md` 与 `.dev-tools/common/README.md` 一跳索引。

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
