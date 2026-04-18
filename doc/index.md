# go-ethereum 手抄学习总导航

## 1. 如何使用这份计划

- 按顺序执行：`step1 -> step2 -> step3 -> step4 -> step5 -> step6`。
- 每个阶段都包含：
  - 目标与前提
  - 实现要点
  - 验收步骤
  - 常见问题
  - 对应原仓库建议阅读文件
  - 预计耗时与打卡建议
  - 最小可运行 demo
- 每完成一个阶段，先跑完本阶段验收，再进入下一阶段。

阶段文档入口：

- [Step 1](./step1.md)
- [Step 2](./step2.md)
- [Step 3](./step3.md)
- [Step 4](./step4.md)
- [Step 5](./step5.md)
- [Step 6](./step6.md)

## 2. 六阶段依赖关系（谁依赖谁）

```text
Step1(基础类型/编码/密码学)
  -> Step2(数据库+Trie+状态)
    -> Step3(交易+EVM+区块链)
      -> Step4(节点+P2P+同步)
        -> Step5(RPC+ethapi+ethclient)
          -> Step6(CLI+构建+回归收口)
```

简述：

- Step 1 是所有基础抽象的起点。
- Step 2 提供状态读写与状态根，是执行层前置。
- Step 3 提供执行与导块能力，是网络同步前置。
- Step 4 让节点运行并联网，是 API 对外前置。
- Step 5 提供外部访问能力，是最终可用性前置。
- Step 6 做工程化收口，形成可长期维护的手抄版本。

## 3. 总体源码阅读顺序（跨阶段）

```text
common/crypto/rlp/params
  -> ethdb/core/rawdb/trie/core/state
    -> core/types/core/vm/core/*
      -> node/p2p/eth/downloader
        -> rpc/internal/ethapi/ethclient
          -> cmd/geth/cmd/utils/build
```

## 4. 预计总耗时

- 紧凑节奏（每天 3 小时）：约 `19~24 天`。
- 均衡节奏（每天 2 小时）：约 `24~34 天`。

分阶段估算（合计）：

- Step 1：2~4 天
- Step 2：3~6 天
- Step 3：5~8 天
- Step 4：4~7 天
- Step 5：3~5 天
- Step 6：2~4 天

## 5. 两种打卡模板

### 14 天冲刺版（每天约 3~4 小时）

- Day 1-2：Step 1
- Day 3-4：Step 2 前半
- Day 5-6：Step 2 后半
- Day 7-9：Step 3 前半
- Day 10：Step 3 后半
- Day 11：Step 4
- Day 12：Step 5
- Day 13：Step 6
- Day 14：全链路回归与补漏

### 21 天稳妥版（每天约 2~3 小时）

- Day 1-3：Step 1
- Day 4-7：Step 2
- Day 8-12：Step 3
- Day 13-16：Step 4
- Day 17-19：Step 5
- Day 20-21：Step 6 + 总回归

## 6. 最小可运行 demo 总清单

- Step 1：`examples/step1_smoke/main.go`
- Step 2：`examples/step2_state_smoke/main.go`
- Step 3：`examples/step3_exec_smoke/main.go`
- Step 4：`scripts/step4_two_nodes.sh`（或 `.ps1`）
- Step 5：`examples/step5_rpc_client_smoke/main.go`
- Step 6：`scripts/step6_full_smoke.sh`（或 `.ps1`）

建议节奏：每完成一个 Step，当天必须跑对应 demo，再提交打卡记录。

## 7. 每日打卡记录模板（建议复制）

```text
日期：
当前阶段：
今天完成：
关键提交/文件：
测试结果：
阻塞点：
明日计划：
```

## 8. 本次实践成功经验（可复用）

- 先做“函数重排”，再做“注释增强”：阅读顺序先稳定，再解释细节，效率最高。
- 重排只动“定义位置”，不动逻辑/签名/错误语义，能最大化降低回归风险。
- 注释采用“讲义风格”四要素：输入输出、边界行为、常见误区、设计原因。
- 术语采用“中文主叙述 + 关键英文保留”（如 `EIP-55`、`marshal/unmarshal`），兼顾理解和查源码。
- 每次改造后固定执行：`gofmt` + 目录级 `go test`，确保可持续复用。

## 9. Cursor Command：目录级“重排 + 讲义注释”

已内置命令文件：`.cursor/commands/handcopy-refine.md`

建议用法（在 Cursor Chat 中执行）：

```text
/handcopy-refine common
```

或：

```text
/handcopy-refine core/types
```

命令效果：

- 对目标目录下全部 `.go`（默认含 `*_test.go`）做函数定义重排（依赖优先 + 教学友好分层）。
- 将注释统一为中文简体，并对关键/复杂函数补充讲义式说明。
- 自动执行 `gofmt` 与目录级测试（形如 `go test ./<target_dir>/...`）。
- 输出改动文件列表、重点增强函数清单、测试摘要。
