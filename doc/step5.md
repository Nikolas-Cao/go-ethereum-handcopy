# Step 5 - 对外能力：RPC、过滤器、客户端 SDK

## 目标与前提

- 目标：手抄出“可被外部程序调用”的接口层，打通 `rpc -> API backend -> ethclient`。
- 前提：你已完成 Step 4，节点具备运行和同步能力。
- 本阶段完成后，应可通过 HTTP/WS 调用链上查询与交易发送接口。

建议目录（示例）：

```bash
mkdir -p handcopy-geth/{rpc,internal/ethapi,eth/filters,ethclient,graphql}
```

## 对应原仓库建议阅读文件（先读后抄）

- `rpc/server.go`
- `rpc/client.go`
- `rpc/http.go`
- `rpc/websocket.go`
- `internal/ethapi/backend.go`
- `internal/ethapi/api.go`
- `eth/filters/filter.go`
- `eth/filters/api.go`
- `ethclient/ethclient.go`

建议阅读顺序：

```text
rpc core -> ethapi bridge -> filters -> ethclient
```

## 预计耗时与打卡建议

- 预计耗时：`3~5 天`（按每天 2~3 小时）。
- Day 1：RPC Server 基础调用链。
- Day 2：`internal/ethapi` 关键查询接口。
- Day 3：日志过滤与订阅。
- Day 4：`ethclient` 类型化封装。
- Day 5：端到端联调（查余额/发交易/查回执）。

建议每日打卡重点：

- 今天新增了哪些 RPC 方法。
- 错误码/错误语义是否统一。
- 订阅链路是否稳定（断线/取消）。

## 最小可运行 demo

新建示例文件：`examples/step5_rpc_client_smoke/main.go`。

目标：通过 `ethclient` 调用本地节点执行“查区块号 -> 查余额”。

```bash
go run ./examples/step5_rpc_client_smoke
```

预期输出（示例）：

```text
block number: <n>
balance: <wei>
rpc smoke ok
```

## 实现要点

### 1) `rpc`：服务端与连接抽象

参考 `rpc/server.go`：

- `Server`：`RegisterName`、`ServeCodec`、`Stop`。
- 批量请求限制（batch item/response size）。
- 基于上下文的连接元信息（peer info）。

建议创建：

- `rpc/server.go`
- `rpc/client.go`
- `rpc/json_codec.go`
- `rpc/http.go`
- `rpc/websocket.go`

关键逻辑：

- 先确保请求-响应正确，再做订阅与通知。
- `Stop` 时要关闭所有 codec，避免悬挂请求。

### 2) `internal/ethapi`：执行层到 RPC 的适配层

这是关键“桥接层”，负责把内部对象暴露为 RPC 方法：

- 区块、交易、账户状态查询 API。
- 交易发送 API（raw tx）。
- gas 估算、费用建议接口。

建议创建：

- `internal/ethapi/backend.go`（接口定义）
- `internal/ethapi/api.go`（方法实现）

关键逻辑：

- API 层不直接依赖具体实现，依赖 backend 接口。
- 错误语义统一（例如未找到对象时返回一致错误码）。

### 3) `eth/filters`：日志过滤与订阅

先手抄最常用功能：

- `eth_getLogs` 的范围过滤。
- `logs` 订阅（新块日志推送）。
- 过滤器生命周期管理（超时清理）。

建议创建：

- `eth/filters/filter.go`
- `eth/filters/api.go`
- `eth/filters/filter_system.go`

关键逻辑：

- 重组（reorg）时要支持 `Removed` 语义（学习版可先记录 TODO）。
- 过滤参数中 `blockHash` 与 `from/to` 冲突要显式报错。

### 4) `ethclient`：类型化客户端

参考 `ethclient/ethclient.go`，优先手抄：

- `Dial`/`DialContext`。
- 区块、交易、收据、日志查询 API。
- `SendTransaction` 与 `EstimateGas`。

建议创建：

- `ethclient/client.go`

关键逻辑：

- `NotFound` 行为与服务端保持一致。
- 对 JSON-RPC 返回的 `null` 做明确处理。

## 验收步骤

- [ ] `go test ./rpc -v` 通过，覆盖注册/调用/停止。
- [ ] `go test ./internal/ethapi -v` 通过，覆盖常见查询 API。
- [ ] `go test ./eth/filters -v` 通过，覆盖日志过滤参数与订阅。
- [ ] `go test ./ethclient -v` 通过，覆盖查询与发送交易。
- [ ] 用一个外部小程序调用你手抄节点，完成：查余额 -> 发交易 -> 查回执。

建议命令：

```bash
go test ./rpc ./internal/ethapi ./eth/filters ./ethclient -v
```

示例自测程序（建议新建 `examples/rpc_smoke/main.go`）：

```bash
go run ./examples/rpc_smoke
```

## 常见问题

- RPC 可以连通但方法报错：多半是 API 注册命名空间不一致。
- 批量请求异常：注意 batch 限制和错误聚合返回格式。
- 事件订阅中断：要检查 WS 连接保活与取消上下文传播。
- 客户端解析失败：通常是 JSON 字段类型与链上返回不一致。
