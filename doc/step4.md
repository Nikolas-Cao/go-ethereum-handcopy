# Step 4 - 节点运行时：P2P、协议处理与同步

## 目标与前提

- 目标：手抄出“节点能连网并同步”的运行时骨架，打通 `node -> p2p -> eth protocol -> downloader`。
- 前提：你已完成 Step 3，具备本地区块执行能力。
- 本阶段重点是运行时编排与网络生命周期管理。

建议目录（示例）：

```bash
mkdir -p handcopy-geth/{node,p2p,p2p/enode,eth,eth/protocols/eth,eth/downloader}
```

## 对应原仓库建议阅读文件（先读后抄）

- `node/node.go`
- `node/config.go`
- `node/lifecycle.go`
- `p2p/server.go`
- `p2p/peer.go`
- `p2p/discover/*`
- `eth/backend.go`
- `eth/handler.go`
- `eth/protocols/eth/handler.go`
- `eth/downloader/downloader.go`

建议阅读顺序：

```text
node container -> p2p server -> eth service -> protocols -> downloader
```

## 预计耗时与打卡建议

- 预计耗时：`4~7 天`（按每天 2~3 小时）。
- Day 1：`node` 生命周期与服务注册。
- Day 2~3：`p2p` 连接管理与 peer 集合。
- Day 4：`eth` 服务装配与 Start/Stop。
- Day 5~6：`downloader` 基础同步流程。
- Day 7：双节点联调与稳定性修复。

建议每日打卡重点：

- 节点是否能稳定启动/停止。
- peer 数量与连接状态变化。
- 同步高度推进是否连续。

## 最小可运行 demo

新建脚本：`scripts/step4_two_nodes.sh`（Windows 可做 `.ps1`）。

目标：启动两个本地节点并完成互联。

```bash
bash ./scripts/step4_two_nodes.sh
```

预期输出（示例）：

```text
node1 started
node2 started
peer connected: 1
```

## 实现要点

### 1) `p2p`：连接管理主循环

参考 `p2p/server.go`，先抄最小可用能力：

- `Server` 生命周期：`Start`/`Stop`。
- 入站监听、出站拨号、握手后加入 peer 集合。
- peer 事件订阅机制（新增/删除）。

建议创建：

- `p2p/server.go`
- `p2p/peer.go`
- `p2p/protocol.go`
- `p2p/dial.go`

关键逻辑：

- 连接状态机必须明确（握手前、握手后、已注册、已断开）。
- 任何失败路径都要释放连接资源。

### 2) `node`：服务容器与生命周期编排

参考 `node/node.go`：

- `Node` 作为容器，支持注册 `Lifecycle`、`Protocols`、`RPC APIs`。
- `Start` 时顺序：打开端点 -> 启动服务。
- `Close` 时逆序停止，并释放数据库与锁。

建议创建：

- `node/node.go`
- `node/config.go`
- `node/lifecycle.go`

关键逻辑：

- 生命周期必须幂等或可检测重复调用。
- 启动失败时要回滚已启动组件。

### 3) `eth` 服务与子协议注册

参考 `eth/backend.go` 的主线：

- 构造 `Ethereum` 服务对象（链、txpool、miner、handler）。
- 对外注册协议（`eth`/`snap`）与 API。
- 实现 `Start`/`Stop`，与 node 生命周期对齐。

建议创建：

- `eth/backend.go`
- `eth/handler.go`
- `eth/protocols/eth/handler.go`

关键逻辑：

- `Ethereum.New(...)` 里要完成“依赖装配”，不要把装配分散到运行时。
- `Stop` 顺序先停 peer 相关，再停链与数据库。

### 4) `downloader`：最小同步器

先做学习版同步流程：

- 根据本地高度与远端高度确定同步范围。
- 分批请求区块头/区块体并导入。
- 错误重试与对等端切换（可先简化）。

建议创建：

- `eth/downloader/downloader.go`
- `eth/downloader/peer.go`

关键逻辑：

- 同步过程不要与执行层耦死，尽量只通过接口交互。
- 下载与导入要有背压，避免内存堆积。

## 验收步骤

- [ ] 启动两个本地节点实例，互相发现并建立连接（可静态 peer）。
- [ ] `go test ./p2p ./node -v` 通过，覆盖启动/停止/重复调用场景。
- [ ] `go test ./eth/... -v` 通过，至少覆盖 `Ethereum` 生命周期。
- [ ] 通过模拟远端链，验证 downloader 可将本地高度推进。
- [ ] 节点退出时无 goroutine 泄漏（可配合 `goleak` 检查）。

建议命令：

```bash
go test ./p2p ./node ./eth/... -v
go test ./eth/downloader -v
```

可选本地联调命令（示意）：

```bash
go run ./cmd/geth --datadir ./tmp/node1 --port 30303 --http
go run ./cmd/geth --datadir ./tmp/node2 --port 30304 --bootnodes <node1-enode>
```

## 常见问题

- 节点能启动但不连 peer：多半是发现配置、端口或握手能力集不一致。
- 关闭节点卡住：通常是某个 goroutine 未响应 `quit` 信号。
- 同步高度不前进：检查 downloader 是否真正调用了区块导入接口。
- 大量连接抖动：优先看拨号调度与入站限流策略。
