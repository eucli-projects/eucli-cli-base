> 归属：[文档总索引](./README.md)

# 构建、验证与发布

本仓库纯标准库 Go 零外部依赖，离线即可完成编译、静态治理、契约测试与三平台交叉编译。

## 分层验证入口

所有验证动作收口于 [eucli-run.json](../eucli-run.json)，由 `.dev-tools` 中的纯 Go `run-actions` 跨平台统一驱动：

| 层次 | 动作名 | 覆盖范围 |
| --- | --- | --- |
| 静态与元门禁 | `verify-static` | `gofmt` / `go build` / `go vet` / `golangci-lint`（根模块与 `.dev-tools`）、`gitleaks` 三模式密钥扫描、`edm` 一跳文档体检、`verify-test-system` 体系元自检 |
| 单元与契约 | `verify-unit` | `internal/...` 单测、CLI 七项规范契约测试、属性与模糊测试、`.dev-tools` 全量自测 |
| 快速本机闭环 | `verify-fast` | `verify-static` + `verify-unit` |
| 实机与可复现 | `verify-instances` / `verify-instances-local` | 黑盒 CLI 端到端测试、隔离与进程树自检、造数验收、正式 CLI 双目录逐字节可复现构建、性能基准验收与按仓定制占位提示（`verify-placeholders`） |
| 整仓交付验收 | `verify-all` / `verify-all-local` | 默认经 `ci-route` 接管/触发双平台云端 CI；离线兜底跑 `verify-all-local` |

## 三平台云端发布

在 GitHub Actions 手动触发 [`.github/workflows/release.yml`](../.github/workflows/release.yml)：
- 预演模式（`dry_run=true`）：完成三平台静态可复现编译与离线校验，零远端变更；
- 正式发布（`dry_run=false`）：构建 `windows-x86_64`、`linux-x86_64`、`linux-aarch64` 产物并经统一领域发布工作流发布至本仓 GitHub Releases 及共享索引仓。
