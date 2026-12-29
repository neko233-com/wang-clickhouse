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
