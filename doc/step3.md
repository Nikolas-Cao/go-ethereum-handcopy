# Step 3 - 执行主干：交易、EVM、区块链与交易池

## 目标与前提

- 目标：手抄出执行层主干，支持“交易执行 -> 状态变更 -> 出块/入块验证”的最小闭环。
- 前提：你已完成 Step 2，可稳定得到状态根。
- 本阶段重心是 `core` 与 `consensus` 的执行语义，不追求完整协议细节。

建议目录（示例）：

```bash
mkdir -p handcopy-geth/{core/types,core/vm,core,consensus,miner,core/txpool}
```

## 对应原仓库建议阅读文件（先读后抄）

- `core/types/transaction.go`
- `core/types/block.go`
- `core/types/receipt.go`
- `consensus/consensus.go`
- `core/vm/interpreter.go`
- `core/vm/instructions.go`
- `core/state_transition.go`
- `core/state_processor.go`
- `core/blockchain.go`
- `core/txpool/txpool.go`
- `miner/miner.go`

建议阅读顺序：

```text
types -> consensus interface -> vm -> state_transition -> blockchain -> txpool/miner
```

## 预计耗时与打卡建议

- 预计耗时：`5~8 天`（按每天 2~3 小时）。
- Day 1~2：`core/types` 与签名哈希。
- Day 3~4：`core/vm` 最小执行器。
- Day 5：`state_transition` + `state_processor`。
- Day 6：`blockchain` 导块主流程。
- Day 7~8：`txpool` 与 `miner` 连接执行层。

建议每日打卡重点：

- 今天新增 opcode/交易类型。
- gas 规则是否有差异。
- 状态根、收据根是否稳定。

## 最小可运行 demo

新建示例文件：`examples/step3_exec_smoke/main.go`。

目标：构造一笔最小交易，执行后检查 nonce/balance 变化。

```bash
go run ./examples/step3_exec_smoke
```

预期输出（示例）：

```text
tx execute ok
nonce updated
state root updated
```

## 实现要点

### 1) `core/types`：区块与交易数据结构

优先手抄：

- `Header`、`Block`、`Transaction`、`Receipt`。
- 交易哈希、区块哈希、签名字段读取。
- 交易类型最小集合（先 Legacy，再 EIP-1559）。

建议创建：

- `core/types/block.go`
- `core/types/transaction.go`
- `core/types/receipt.go`
- `core/types/hashing.go`

关键逻辑：

- hash 计算必须基于一致编码（通常 RLP）。
- 交易签名恢复逻辑与 `ChainID` 绑定。

### 2) `consensus`：先接口，后最小引擎

先按 `consensus/consensus.go` 抄接口：

- `Engine` 的 `VerifyHeader`、`FinalizeAndAssemble`、`Seal` 等方法。
- 做一个 `NoopEngine` 或 `DevEngine`（只用于手抄学习闭环）。

建议创建：

- `consensus/engine.go`
- `consensus/devengine.go`

关键逻辑：

- 明确“共识校验”和“执行校验”的边界。
- `Finalize` 阶段负责奖励/提款等后处理（可先留钩子）。

### 3) `core/vm`：最小 EVM 执行器

先手抄最小可跑交易的解释器框架：

- `EVM` 结构与执行上下文。
- gas 扣减流程（简化版也行，但必须可追踪）。
- 常见 opcode 子集（算术、存储、控制流最小集）。

建议创建：

- `core/vm/evm.go`
- `core/vm/interpreter.go`
- `core/vm/opcodes.go`
- `core/vm/gas_table.go`

关键逻辑：

- 程序计数器、栈、内存边界要严谨，避免 panic。
- 失败路径要可区分：`out of gas`、`revert`、`invalid opcode`。

### 4) `core`：状态转换与区块链主流程

优先手抄：

- `StateTransition`：交易执行主流程。
- `StateProcessor`：区块内交易逐笔执行。
- `BlockChain`：导入区块、更新 head、重组基础能力（先简化）。

建议创建：

- `core/state_transition.go`
- `core/state_processor.go`
- `core/blockchain.go`
- `core/block_validator.go`

关键逻辑：

- 导块流程顺序：头校验 -> 执行 -> 状态根校验 -> 写库。
- 失败交易与失败区块的错误传播要清晰。

### 5) `core/txpool` + `miner`

先做最小能力：

- txpool：按 nonce 与费用的基础过滤。
- miner：从 txpool 打包交易，调用执行层构建候选区块。

建议创建：

- `core/txpool/txpool.go`
- `miner/miner.go`

关键逻辑：

- txpool 与状态读取之间要定义一致视图（pending/base state）。
- 打包时注意 nonce 连续性。

## 验收步骤

- [ ] `go test ./core/types -v` 通过（哈希、签名、编解码）。
- [ ] `go test ./consensus -v` 通过（最小引擎行为）。
- [ ] `go test ./core/vm -v` 通过（至少覆盖成功执行与 OOG 失败）。
- [ ] `go test ./core -v` 通过（导入一个最小区块链片段）。
- [ ] `go test ./core/txpool ./miner -v` 通过（交易进入池并可被打包）。
- [ ] 构建一个 mini e2e：发送交易后区块导入，余额/nonce 变化符合预期。

建议命令：

```bash
go test ./core/types ./consensus ./core/vm ./core ./core/txpool ./miner -v
go test ./... -run TestBlock -v
```

## 常见问题

- 交易签名恢复不一致：通常是 `ChainID` 或 RLP 编码不一致。
- gas 计算漂移：建议先跑固定向量用例再扩展 opcode。
- 区块导入后状态根不匹配：优先检查执行顺序和 receipt/hash 计算。
- txpool 出块顺序异常：nonce 处理和替换策略常是根因。
