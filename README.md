# eucli-cli-base

面向 `eucli` 系列的纯标准库 Go 独立单体 CLI 白板模板仓库（零第三方依赖），完整叠加通用源码仓地基与测试治理底座。

**职责边界**
- 负责：提供不含具体业务的独立 CLI 本体骨架——内置操作手册与离线多主题 `guide` 分职、默认便携落盘与零 CWD 污染、跨平台文件锁与原子写盘、自身 `config` 读写子命令、人机双模输出与统一语义退出码、文件/`stdin` 防转义通道、写操作乐观锁与 `--dry-run` 预演、分层测试与三平台云端发布接入。
- 不负责：承载特定业务领域逻辑，也不内嵌 GUI 客户端或隐式后台常驻服务端（需常驻服务端时采用独立双二进制协作）。

## 场景速查

- **基于本模板创建新 CLI**：先看 [模板克隆与改名指南](docs/template-guide.md)，修改唯一身份配置后直接填充业务子命令。
- **体验白板 CLI**：运行 `go run ./cmd/eucli-cli --help` 看手册、`go run ./cmd/eucli-cli guide` 看离线指南、`go run ./cmd/eucli-cli config show --json` 看便携配置。
- **改动验收**：快速本机闭环运行 `go -C .dev-tools run ./cmd/run-actions --root .. verify-fast`，全量离线运行 `verify-all-local`（或由 `verify-all` 路由云端 CI）。

## 完整总目录

### 一、使用、模板接入与开发文档（[文档总索引](docs/README.md)）

| 章节 | 干嘛的 | 什么时候翻阅 |
| --- | --- | --- |
| [体系概览](docs/overview.md) | 讲清独立单体 CLI 定位、七项内置规范契约与模块边界（同步内嵌为 `guide overview`） | 首次接触本模板或理解 CLI 本体规范落位时 |
| [配置、输出与安全写操作](docs/usage.md) | 说明便携数据目录、人机双模输出、退出码、文件/`stdin` 通道与乐观锁/`--dry-run`（内嵌为 `guide usage`） | 调用 CLI、对接自动化脚本或扩展写操作子命令时 |
| [模板克隆与改名指南](docs/template-guide.md) | 列出基于本模板新建独立 CLI 时的必改身份清单、模板版本印记登记与扩展业务子命令步骤 | 拉取本模板启动新 CLI 项目或对齐上游模板版本时 |
| [构建、验证与发布](docs/development.md) | 说明静态可复现编译、分层测试插槽与三平台云端发布预演/正式流 | 本地编译、跑全量验证或准备发版时 |
| [版本变更记录](CHANGELOG.md) | 按三段式语义化版本记录本 CLI 模板历次改动摘要 | 下游 CLI 仓库比对上游版本并按差量对齐升级时 |

### 二、开发与治理支撑底座（[开发工具总索引](.dev-tools/README.md)）

| 模块 / 工具 | 干嘛的 | 什么时候翻阅 |
| --- | --- | --- |
| [共享支撑底座 (`common/`)](.dev-tools/common/README.md) | 零依赖公共支撑：自隔离会话、进程树回收、哨兵目录、零污染守卫、造数引擎、CI 路由与云端日志归档 | 维护或扩展仓库级验证原子时 |
| [跨平台动作执行器 (`run-actions`)](.dev-tools/cmd/run-actions/README.md) | 按 `eucli-run.json` 顺序或有界并行编排薄封装动作并带循环调用栈保护 | 维护分层验证入口时 |
| [云端 CI 路由器 (`ci-route`)](.dev-tools/cmd/ci-route/README.md) | 将 `verify-all` / `verify-instances` 默认路由云端 CI（跑完自动归档日志）并保留 `*-local` 兜底 | 排查云端验证路由或离线兜底时 |
| [云端日志滚动档案 (`ci-logs`)](.dev-tools/cmd/ci-logs/README.md) | 增量拉取最近 100 次云端测试与发版完整日志、作业耗时与汇总索引，自适应单仓/多分支空间落点并自带局部忽略 | 定期复盘云端耗时瓶颈、偶发抖动与历史失败根因时 |
| [测试数据生成器 (`eucli-testdata`)](.dev-tools/cmd/eucli-testdata/README.md) | **推荐日常开发与排障首选**：确定性外部目录测试数据生成器（`list` / `generate` / `clean`） | 日常开发、联调、压测、复现缺陷生成隔离数据时 |

### 三、独立验证原子（均可独立直调且自带负向反证）

| 验证原子 | 干嘛的 | 覆盖边界 |
| --- | --- | --- |
| [静态文档体检 (`verify-doc-check`)](.dev-tools/cmd/verify-doc-check/README.md) | `edm` 严格一跳文档门禁与双项负向反证 | 死链、野文档、一跳深度与依赖锚点 |
| [静态密钥扫描 (`verify-secret-scan`)](.dev-tools/cmd/verify-secret-scan/README.md) | `gitleaks` 三模式脱敏扫描与陷阱负向反证 | 工作区、暂存区、全历史与官方规则继承 |
| [静态代码检查 (`verify-static-lint`)](.dev-tools/cmd/verify-static-lint/README.md) | `gofmt`、`go build`、`go vet` 与 `golangci-lint` | 根 CLI 模块与 `.dev-tools` 双模块基线门禁 |
| [单一事实源基线 (`verify-ssot`)](.dev-tools/cmd/verify-ssot/README.md) | 通用基线 + 模板提示：自动核对现存根清单版本一致性并输出五类单一事实源按仓核查方向 | 跨清单版本漂移/畸形清单拦截（自动核对 `eucli-templates.json` 与 `version.json`）及 `template_baseline` 定制引导 |
| [多栈 Lint 配置基线 (`verify-lint-baseline`)](.dev-tools/cmd/verify-lint-baseline/README.md) | 通用基线 + 模板提示：递归扫描并核对现存 Rust/TS/Python 严格 Lint 配置基线（`LINT-09/10/11`）并输出多栈扩展清单 | 嵌套子项目与 Cargo workspace 继承覆盖、无对应栈自动跳过与 `template_baseline` 定制引导 |
| [硬编码超时反模式基线 (`verify-timeout-baseline`)](.dev-tools/cmd/verify-timeout-baseline/README.md) | 通用基线 + 模板提示：无 `tsconfig.json` 前置地全仓扫描非测试 Go 与 JS/TS 裸写硬编码超时（`AP-01`）并输出定制清单 | Go `http.Client.Timeout` / `context.WithTimeout`、JS/TS `AbortSignal.timeout` 拦截与 `template_baseline` 定制引导 |
| [测试体系元自检 (`verify-test-system`)](.dev-tools/cmd/verify-test-system/README.md) | 校验测试治理体系自身全部技术栈无关硬规范 | 隔离、原子、`.golangci.yml`/密钥/Git/CI 并发与防重触发 (`CI-01`/`CI-02`)、文件行数 (`SIZE-01`)、一跳文档与洁净度 |
| [隔离与进程树自检 (`verify-isolation`)](.dev-tools/cmd/verify-isolation/README.md) | 真实探针黑盒验证五项隔离与进程树不变量 | 并发、锁/端口冲突、优先级、孙进程清零与零污染 |
| [测试数据基线与端到端验收 (`verify-testdata`)](.dev-tools/cmd/verify-testdata/README.md) | 通用基线 + 模板提示：校验 `eucli-testdata` 目录与全生命周期确定性契约，并提醒日常推荐用法及按仓接入业务主题 | `--static` 快速目录核验与模板提示接入 `verify-static`，全套确定性/防重追加/路径守卫/安全回收与零污染黑盒验收接入 `verify-instances-local` |
| [可复现构建验收 (`verify-repro-build`)](.dev-tools/cmd/verify-repro-build/README.md) | 双目录独立缓存验证正式 CLI 二进制 SHA-256 逐字节一致 | 校验 `./cmd/eucli-cli` 可复现构建、`--version` 探针与通用命令/归档逐项差异定位 |
| [性能基准验收 (`verify-benchmark`)](.dev-tools/cmd/verify-benchmark/README.md) | 预热加多轮采样的中位数/P95 性能门禁原子 | 内置自基准与外部命令基准、绝对阈值与基线 JSON 回归退化双重门禁 |

### 四、按仓定制占位入口（运行即提示补全或删除）

| 占位入口 | 对应场景 | 处理方式 |
| --- | --- | --- |
| [功能正确性 (`verify-functional`)](.dev-tools/cmd/verify-functional/README.md) | 业务逻辑契约、异常分支、历史回归与属性/模糊测试 | 运行查看指引；适用时就地替换，不适用直接删除 |
| [数据迁移与恢复 (`verify-data-migration`)](.dev-tools/cmd/verify-data-migration/README.md) | 本地持久化跨版本升级、旧版兼容、回滚与局部损坏防护 | 运行查看指引；适用时就地替换，不适用直接删除 |
| [扩展安装与破包拦截 (`verify-extension-install`)](.dev-tools/cmd/verify-extension-install/README.md) | 插件或工具包动态安装、更新、防覆盖与破包拒装 | 运行查看指引；适用时就地替换，不适用直接删除 |
| [子进程安全与进程树 (`verify-subprocess-safety`)](.dev-tools/cmd/verify-subprocess-safety/README.md) | 业务派生外部子进程的限流、防洪与整棵进程树清理 | 运行查看指引；适用时就地替换，不适用直接删除 |
| [安全策略判定 (`verify-security-policy`)](.dev-tools/cmd/verify-security-policy/README.md) | 命令安全分析、路径穿越守卫、输入清洗与权限过滤 | 运行查看指引；适用时就地替换，不适用直接删除 |
| [云端构建缓存互通 (`verify-build-cache`)](.dev-tools/cmd/verify-build-cache/README.md) | 按本仓实际技术栈核对日常 CI 与发版流的依赖/编译缓存互通 | 运行查看指引；适用时就地落实，不适用直接删除 |
| [路径与文件名函数化归口 (`verify-path-centralization`)](.dev-tools/cmd/verify-path-centralization/README.md) | 业务配置、数据、缓存、日志等路径与文件名收敛到入口函数派生（去硬拼接） | 运行查看指引；适用时就地替换，不适用直接删除 |
