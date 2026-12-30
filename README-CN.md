# wang-clickhouse

[English](README.md) | 简体中文

Wang ClickHouse HTTP 客户端。提供有界同步查询、类型参数占位符、响应状态/错误以及 HTTPS Basic 认证请求构造，不自动重试写入。参数不拼入 SQL；查询模板及 HTTP 服务器必须可信，参数值出现在 URL，不应包含秘密。

## 游戏埋点分块及列批次

`NewTsvReader(列数, 最大行字节, 最大块字节, 每块最大行数)` 创建读取器；`Feed(data, offset, length)` 读取调用方提供的 UTF-8 字节窗口，支持 UTF-8 字符被跨块切开。返回 `TsvBatch`：`RowCount` 与 `Columns`，每列包含等长 `Values` 和 `Nulls`，保留前导零、精确数字文本与 Unicode，不推断 schema。默认 `\N` 为 NULL，`\\N` 是普通字符串。

- 列数 1–128，行/块上限 1–1,048,576 字节，每块行数 1–4,096。非法窗口或过宽块不消费输入；数据解析失败当前批不交付，读取器失效；已交付批次不回滚。整个流结束须 `Finish()` 成功（最后一行 LF 结尾、UTF-8 完整）。
- 范围为默认 ClickHouse TabSeparated 规范 UTF-8 输出；不支持表头、汇总/极值、自定义 NULL 标记、原始转义换行、二进制或嵌套类型解释。
- `EncodeTsvBatch(batch, maximumBytes)` 校验列长度/NULL 掩码，有界序列化，失败不交付部分结果。
- `BuildTsvInsert(endpoint, database, table, columns, batch, maximumBatchBytes, maximumResponseBytes, timeoutMilliseconds)` 验证简单表列标识符、生成有界 INSERT + TSV；调用 `Send` 显式发送，不自动重试。表 schema、幂等去重、网络提交/背压由调用方负责。

`examples/TelemetryBatch.wang` 演示两个假游戏事件及分块输入，只接收显式指定的自有测试端点。HTTP 仍使用缓冲式 `Net.HttpFetch`；增量能力属于数据编解码，不意味着 HTTP streaming 或 TB 数据实测。

Wang 1.0.9（macOS arm64）：VM/Native 7/7，各自含小样本 UTF-8 跨块、NULL/转义、边界等验证；真实 VM localhost HTTP 模拟接收验证两个事件的精确字节。未验证真实 ClickHouse 服务、认证 TLS、Native 网络执行或大数据压力。

所有权修正：TSV 批次由自身管理修改，授权失败返回新错误对象。当前 Mac 编译器严格包检查及 VM/Native 各 7 项通过。

## 可选有界内网传输

`SendBounded(request, allowedEndpoint)` 仅向调用方独立信任的数字 IPv4
及精确 host:port 发送一次明文 HTTP POST。仅适用于可信隔离内网，不发送
凭据，不访问公网，不使用 DNS，不跳转、不重试。重新验证请求描述符、唯一
database / param_ URL 键及转义参数，只允许固定 Content-Type，其他请求头、
认证、额外选项、TLS、非信任地址均在发送前拒绝。URL 4 KiB、完整请求 1 MiB、
含头响应 4 MiB、传输时限 1–60,000 ms；明文不保护数据，勿放入秘密参数。
兼容 Send/Execute/Authorize 仍保留，不具备这个有界合同。

TransportOk 表示完整 HTTP 响应（包括 302/400），UnknownOutcome 表示发送后
结果不确定，绝不自动重试。HTTP 响应不是 ClickHouse 事务、回滚或恰好一次
的保证；2xx 也需检查延后服务端异常。调用者负责恢复与幂等。

wang-http 根 Git 依赖以 v2 锁固定公开 main 提交
30a8fa61a2467e739e7b6a9af4cc455b0afe7732。严格包及调用者检查通过，
新增 VM/Native 各 4 项，使用瞬时本机 HTTP 合成夹具验证 UTF-8 遥测、参数
转义、302/400 不重放、发送前限制和超时截断。早期所有权阶段另有各 7 项。
未连接真实 ClickHouse、未验证 TLS、认证、跨平台及生产验收。

HTTP 根模块精确依赖更新为 `b1b89ca4fe805ac4a7ede1e0072dd90020861dc0`，供后续独立 HTTPS 子包共享同一不可变快照；严格所有权及现有 VM/native 请求/TSV 各 11/11。未修改运行时代码，也不代表真实 ClickHouse 或 TLS 验收。

独立子包 [wang-clickhouse-https](https/README.md) 提供有界原生 TLS1.3 查询/TSV 写入，独立可信端点、证书名与 DER CA，无重定向/重放；推荐替代旧版携凭据 `Authorize`/`Send`。根包明文兼容性不变，仅支持 Linux x64 原生测试通道，不代表真实外部 ClickHouse 或全部延迟错误保证。

官方编译器内置 **CWANG=0** HTTPS 安装依赖实际验证：15/15 类型化查询/写入、异常写入响应、延迟异常头/标记、状态/重定向不重放、错误 CA/主机名、非法鉴权/不安全源/非法表、超限/停顿/截断；无真实数据库。精确 v3 四行锁不变，干净 HOME、Git-only PATH，获取后禁 Git 网络，运行子进程仅 CWANG0/空 PATH，无外部 TLS archive/工具链。物理 AArch64 Kiri 的 amd64 目标 guest，非物理 x64 性能、非真实服务或其他平台验收。详见 [子包收据](https/README.md)。

## Canonical migration receipt

Current source requires PascalCase aliases `ClickHouse`, `ClickHouseHttps`, `WangHttp`, `WangHttps`. Historical lower-alias dependency examples and old HTTP pins above remain historical proof only; current exact HTTP source efa2511f6d8a63b89f3a1be14b043e4e487c2206. CWANG=0 Mac retirement compiler19f2689062bb: root strict ownership clean, 11/11 existing local synthetic VM tests, optional HTTPS local same-candidate graph 10/327/54 ownership clean. No actual cloud/service or new native/TLS peer acceptance.
