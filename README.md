# go-ethereum-handcopy

本仓库是一个**学习用**项目：以「手抄」方式对照 [go-ethereum](https://github.com/ethereum/go-ethereum)（下称**原仓库**）逐步实现核心模块，在动手复现的过程中理解执行客户端的数据结构、状态机与网络栈，而不是 fork 后直接改业务逻辑。

「手抄」在这里指：**先读原仓库源码，再在本仓库中按相同思路写出可编译、可测试的实现**，并配合文档中的阶段目标与验收步骤推进。

## 学习计划（doc）

完整路线与依赖关系见 **[`doc/index.md`](./doc/index.md)**（go-ethereum 手抄学习总导航）。执行顺序为：

| 阶段 | 文档 | 主题概要 |
|------|------|----------|
| Step 1 | [`doc/step1.md`](./doc/step1.md) | 基础类型、编码与密码学（`common` / `rlp` / `crypto` / `params`） |
| Step 2 | [`doc/step2.md`](./doc/step2.md) | 数据库、Trie 与状态存储（`ethdb` → `trie` → `core/state`） |
| Step 3 | [`doc/step3.md`](./doc/step3.md) | 交易、EVM、区块链与交易池 |
| Step 4 | [`doc/step4.md`](./doc/step4.md) | 节点运行时：P2P、协议与同步 |
| Step 5 | [`doc/step5.md`](./doc/step5.md) | RPC、`ethapi`、`ethclient` 等对外能力 |
| Step 6 | [`doc/step6.md`](./doc/step6.md) | CLI、配置、构建与测试收口 |

各阶段文档中包含：目标与前提、实现要点、验收步骤、建议阅读的原仓库文件、预计耗时与最小可运行 demo 等。请从 **`doc/index.md`** 进入，按 Step 1 → Step 6 顺序推进。

## 与本项目的关系

- **上游参考实现**：[ethereum/go-ethereum](https://github.com/ethereum/go-ethereum)。
- **本仓库**：承载手抄代码与本地实验；进度与打卡方式以 `doc/` 下的说明为准。

## 环境

- Go 版本以本仓库 [`go.mod`](./go.mod) 为准（文档中建议 `Go 1.24+` 作为阅读前提时，以实际 `go.mod` 为准）。

## 许可说明

若本仓库包含来自 go-ethereum 的代码，应遵循其原有开源许可；新增注释与学习笔记的版权由贡献者自行约定。使用前请查阅原仓库许可证与本仓库文件头声明。
