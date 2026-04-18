# Step 2 - 状态底盘：数据库抽象、Trie 与状态存储

## 目标与前提

- 目标：手抄出“可读写状态”的底层存储闭环，打通 `ethdb -> trie -> state`。
- 前提：你已完成 Step 1 的 `common/crypto/rlp/params`，并能稳定运行单测。
- 本阶段完成后，你应该可以写入账户状态并计算状态根。

建议目录（示例）：

```bash
mkdir -p handcopy-geth/{ethdb,memorydb,trie,triedb,core/state,core/rawdb}
```

## 对应原仓库建议阅读文件（先读后抄）

- `ethdb/database.go`
- `ethdb/batch.go`
- `ethdb/memorydb/memorydb.go`
- `core/rawdb/schema.go`
- `core/rawdb/accessors_*.go`
- `trie/node.go`
- `trie/trie.go`
- `core/state/statedb.go`
- `core/state/state_object.go`

建议阅读顺序：

```text
ethdb -> rawdb -> trie -> core/state
```

## 预计耗时与打卡建议

- 预计耗时：`3~6 天`（按每天 2~3 小时）。
- Day 1：`ethdb` 接口与 `memorydb`。
- Day 2：`rawdb schema` 与访问器。
- Day 3~4：`trie` 核心操作与 commit。
- Day 5~6：`StateDB` 与回滚机制。

建议每日打卡重点：

- 今天新增了哪些 key schema。
- Trie 哪些测试仍失败（路径编码/commit/delete）。
- State root 对比是否稳定。

## 最小可运行 demo

新建示例文件：`examples/step2_state_smoke/main.go`。

目标：写入一个账户余额，commit 后重建状态再读回。

```bash
go run ./examples/step2_state_smoke
```

预期输出（示例）：

```text
set balance ok
commit root: 0x...
reload balance ok
```

## 实现要点

### 1) `ethdb`：先抄接口，再抄实现

对齐原仓库 `ethdb/database.go` 的思想：

- 定义 `KeyValueReader/Writer`、`Batch`、`Iterator` 等接口。
- 提供最小 `memorydb` 实现，作为测试和开发默认后端。
- `Batch` 要支持累计写入后原子提交（哪怕是内存语义）。

建议创建：

- `ethdb/interfaces.go`
- `ethdb/batch.go`
- `memorydb/memorydb.go`

关键逻辑：

- 接口优先，后续 `rawdb` 和 `state` 只依赖接口。
- 迭代器需要确定快照语义（创建时快照或实时视图）。

### 2) `core/rawdb`：数据库键空间约定

先抄最关键的 key 规则和读写函数：

- 块头、块体、收据、状态根等 key 命名。
- `WriteXxx` / `ReadXxx` 成对 API。
- 版本号/元信息读写函数。

建议创建：

- `core/rawdb/schema.go`
- `core/rawdb/accessors.go`

关键逻辑：

- key schema 必须稳定，后续所有层都依赖它。
- 对不存在键的行为要统一（返回 `nil` 或错误）。

### 3) `trie`：Merkle Patricia Trie 最小实现

参考 `trie/trie.go` 的结构，先抄可运行核心：

- 节点类型：`fullNode`、`shortNode`、`valueNode`、`hashNode`。
- API：`Get`、`Update`、`Delete`、`Hash`、`Commit`。
- commit 产出节点集（可先简化为“写回数据库并返回 root”）。

建议创建：

- `trie/node.go`
- `trie/trie.go`
- `trie/encoding.go`
- `trie/hasher.go`

关键逻辑：

- nibble 编码（hex path）必须统一，不然后续 proof 会全错。
- `Commit` 后对象是否可继续写入，要么禁止要么明确 reset 策略。

### 4) `core/state`：账户状态封装

先实现最小状态数据库：

- 账户对象（nonce/balance/codeHash/storageRoot）。
- `StateDB`：`GetBalance`/`SetBalance`/`GetNonce`/`SetNonce`。
- 以 trie 为底层，支持 `IntermediateRoot`/`Commit`。

建议创建：

- `core/state/statedb.go`
- `core/state/state_object.go`
- `core/state/journal.go`（先做简化日志回滚）

关键逻辑：

- 先实现“写入 + 读取 + commit root 一致性”，再补优化。
- journal 回滚即使简化，也要保证交易执行失败可恢复。

## 验收步骤

- [ ] `go test ./ethdb ./memorydb -v` 通过。
- [ ] `go test ./core/rawdb -v` 覆盖 key schema 与成对读写。
- [ ] `go test ./trie -v` 覆盖 `Get/Update/Delete/Commit`。
- [ ] `go test ./core/state -v` 覆盖账户写入、root 变化、重复 commit。
- [ ] 写一个 e2e 用例：`StateDB.SetBalance -> Commit -> 重建 StateDB -> 余额可读`。

建议命令：

```bash
go test ./ethdb ./memorydb ./core/rawdb ./trie ./core/state -v
go test ./... -run TestState -v
```

## 常见问题

- Trie 路径编码错误：表现为同一 key `Update` 后 `Get` 取不回。
- Commit 后状态丢失：通常是节点集没有真正刷入 db。
- `StateDB` 脏标记混乱：重复写相同值时要避免无谓脏写。
- journal 回滚不完整：出错交易后 nonce/balance 未恢复会污染后续执行。
