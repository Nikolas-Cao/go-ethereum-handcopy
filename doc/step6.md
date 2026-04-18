# Step 6 - 装配收口：CLI、配置体系、构建与测试闭环

## 目标与前提

- 目标：手抄并打通最终可执行入口，让你的手抄版本具备“可启动、可配置、可验证”的工程闭环。
- 前提：你已完成 Step 1-5，核心能力可通过包级测试。
- 本阶段关注 `cmd/geth`、配置系统、构建脚本与回归测试策略。

建议目录（示例）：

```bash
mkdir -p handcopy-geth/{cmd/geth,cmd/utils,build,scripts,doc}
```

## 对应原仓库建议阅读文件（先读后抄）

- `cmd/geth/main.go`
- `cmd/geth/config.go`
- `cmd/utils/flags.go`
- `node/defaults.go`
- `Makefile`
- `build/ci.go`

建议阅读顺序：

```text
cmd/geth main -> cmd/geth config -> cmd/utils flags -> Makefile/ci
```

## 预计耗时与打卡建议

- 预计耗时：`2~4 天`（按每天 2~3 小时）。
- Day 1：CLI 参数与配置加载合并。
- Day 2：启动链路与 `--dev` 模式联通。
- Day 3：构建脚本与测试脚本收口。
- Day 4：阶段回归与文档补全。

建议每日打卡重点：

- 启动链路是否可重复运行。
- 参数覆盖优先级是否符合预期。
- 回归脚本是否能一键复现结果。

## 最小可运行 demo

新建脚本：`scripts/step6_full_smoke.sh`（Windows 可做 `.ps1`）。

目标：一键执行“构建 -> 启动 dev 节点 -> RPC 验证 -> 退出”。

```bash
bash ./scripts/step6_full_smoke.sh
```

预期输出（示例）：

```text
build ok
geth --dev started
eth_blockNumber ok
full smoke ok
```

## 实现要点

### 1) `cmd/geth`：主入口与启动链路

参考 `cmd/geth/main.go` 与 `cmd/geth/config.go`：

- 解析 CLI 参数（可先保留核心子集）。
- 组装 `node.Config` 与 `eth.Config`。
- 调用 `makeFullNode`，启动并阻塞等待退出。

建议创建：

- `cmd/geth/main.go`
- `cmd/geth/config.go`
- `cmd/utils/flags.go`（先保留核心 flag）

关键逻辑：

- 启动链路固定为：`cmd/geth -> node.New -> register eth service -> node.Start`。
- 错误尽早失败，避免半启动状态。

### 2) 配置文件与命令行合并策略

先实现最小 TOML 配置支持：

- 默认配置对象。
- 读取配置文件。
- 用命令行 flag 覆盖配置字段。

建议创建：

- `cmd/geth/config_loader.go`

关键逻辑：

- 配置优先级：默认值 < 配置文件 < CLI 参数。
- 未知字段报错，避免配置悄悄失效。

### 3) 构建与测试脚本

参考原仓库 `Makefile` 与 `build/ci.go`，在手抄仓库做轻量版：

- `make all`：构建主可执行文件。
- `make test`：跑核心包测试。
- `make lint`：基础静态检查（可先 `go vet`）。

建议创建：

- `Makefile`
- `build/ci.go`（简化子命令）

### 4) 文档与回归机制

为后续持续手抄留“防回退”机制：

- 把每阶段验收脚本固化为 `scripts/check_stepN.sh`（Windows 可再配 `.ps1`）。
- 在 `doc/` 记录“已实现/未实现能力矩阵”。

建议创建：

- `scripts/check_step1.sh` ... `scripts/check_step6.sh`
- `doc/progress.md`

## 验收步骤

- [ ] `go run ./cmd/geth --help` 可正常输出。
- [ ] `go run ./cmd/geth --dev` 能在本地启动最小开发链。
- [ ] `go test ./...` 全绿。
- [ ] 从外部程序调用 JSON-RPC：`eth_blockNumber`、`eth_getBalance` 正常返回。
- [ ] 手动执行每个 `scripts/check_stepN.sh`，全部通过。
- [ ] 记录当前与上游差异（哪些能力未实现、哪些做了简化）。

建议命令：

```bash
go run ./cmd/geth --dev --http --http.api eth,net,web3
go test ./...
make all
make test
make lint
```

## 常见问题

- 启动时报配置冲突：优先检查 flag 覆盖逻辑与默认值来源。
- CLI 能跑但 RPC 无法访问：常见是模块白名单或监听地址未配置。
- 构建脚本与源码不同步：每次改目录结构后要同步更新 `Makefile`/`ci`。
- 测试慢且不稳定：先分层跑（包级 -> 集成），避免一次性全量定位困难。
