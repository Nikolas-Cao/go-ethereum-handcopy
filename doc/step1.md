# Step 1 - 先搭地基：公共类型、编码与密码学

## 目标与前提

- 目标：手抄出一个可编译的最小基础库，为后续状态机、区块和网络层提供统一数据类型与工具函数。
- 前提：你已安装 `Go 1.24+`，并能运行 `go test`。
- 本阶段只做“基础设施层”，不涉及区块同步、P2P 或 RPC。

建议先在你自己的手抄仓库中建立如下结构（示例）：

```bash
mkdir -p handcopy-geth/{common,crypto,rlp,params,internal/testutil}
cd handcopy-geth
go mod init handcopy-geth
```

## 对应原仓库建议阅读文件（先读后抄）

- `common/types.go`
- `common/bytes.go`
- `common/hexutil/*`
- `crypto/crypto.go`
- `crypto/signature_*.go`
- `rlp/encode.go`
- `rlp/decode.go`
- `params/config.go`

建议阅读顺序：

```text
common -> rlp -> crypto -> params
```

## 预计耗时与打卡建议

- 预计耗时：`2~4 天`（按每天 2~3 小时）。
- Day 1：`common` 类型与工具函数 + 单测。
- Day 2：`rlp` 编解码核心与边界测试。
- Day 3：`crypto` 哈希/签名闭环。
- Day 4：`params` + 整体回归。

建议每日打卡模板（可复制到你的笔记）：

```text
今天完成：
阻塞点：
新增测试：
明天计划：
```

## 最小可运行 demo

新建示例文件：`examples/step1_smoke/main.go`。

目标：验证 `Address/Hash -> RLP -> Keccak` 最小链路可运行。

```bash
go run ./examples/step1_smoke
```

预期输出（示例）：

```text
address ok
rlp ok
keccak ok
```

## 实现要点

### 1) `common`：统一基础类型

参考原仓库的 `common` 包，先手抄以下核心能力：

- `Hash`（32 字节）与 `Address`（20 字节）类型定义。
- 十六进制编解码工具（含 `0x` 处理）。
- 字节拷贝、左填充、右填充等通用工具。
- 字符串/字节到 `Hash`、`Address` 的转换函数。

建议在手抄仓库创建：

- `common/types.go`
- `common/bytes.go`
- `common/hexutil.go`（可先做简化版）

关键逻辑要点：

- 地址解析要明确“长度不足时左补零”还是“报错”。
- `Hash`/`Address` 的 `String()` 输出统一用 `0x` 前缀。
- 任何对外返回的 `[]byte` 尽量做拷贝，避免别名问题。

### 2) `rlp`：最小可用编码器

RLP 是以太坊核心编码格式，先手抄最小闭环：

- 对 `[]byte`、`string`、整数做 RLP 编码。
- 列表类型编码（递归）。
- 对应解码函数（可先覆盖常用类型）。

建议创建：

- `rlp/encode.go`
- `rlp/decode.go`
- `rlp/types.go`

关键逻辑要点：

- 长度前缀规则要完全正确（短字符串/长字符串、短列表/长列表）。
- 整数编码注意“最短大端表示”。
- 空字符串、空列表要覆盖测试。

### 3) `crypto`：哈希与签名基础

先实现后续必须依赖的密码学能力：

- `Keccak256(data ...[]byte) []byte`
- 私钥生成（secp256k1）
- 公钥推导地址（`keccak(pubkey)[12:]`）
- 消息签名与验签（可先做最小 API）

建议创建：

- `crypto/hash.go`
- `crypto/key.go`
- `crypto/signature.go`

关键逻辑要点：

- 统一消息输入格式，避免重复 hash。
- 明确签名返回格式（`r||s||v` 或 `(r,s,v)`）。
- 对非法私钥、空输入要有错误路径测试。

### 4) `params`：链配置与常量

先做最小链配置结构体：

- `ChainConfig`（链 ID、分叉点字段）
- 常见协议常量（如 `Wei/GWei`，可简化）
- 主网/测试网默认配置占位

建议创建：

- `params/config.go`
- `params/denomination.go`

关键逻辑要点：

- `ChainConfig` 后续会被执行层、交易签名、fork 判断复用，字段命名尽量对齐上游。

## 验收步骤

- [ ] `go test ./common -v` 通过。
- [ ] `go test ./rlp -v` 覆盖空值、短长边界、嵌套列表。
- [ ] `go test ./crypto -v` 覆盖签名与验签闭环。
- [ ] `go test ./params -v` 覆盖基础配置读取。
- [ ] 在 `internal/testutil` 写一个综合用例：`Address -> RLP -> Hash` 全流程跑通。
- [ ] `go test ./...` 全绿且无竞态警告（可选跑 `-race`）。

建议命令：

```bash
go test ./common ./rlp ./crypto ./params -v
go test ./... -race
```

## 常见问题

- RLP 长度前缀写错：通常出在 `55` 和 `56` 边界，先用表驱动测试锁死。
- `Address` 大小写/校验格式混乱：第一版先不实现 checksum，统一小写十六进制。
- 签名失败：大多是哈希流程重复或漏 hash，先固定“签名前必须 hash”的约定。
- byte slice 被外部修改：对外暴露前统一 `copy`，否则会出现隐蔽状态污染。
