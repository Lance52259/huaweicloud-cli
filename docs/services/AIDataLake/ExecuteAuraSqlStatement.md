# ExecuteAuraSqlStatement

在指定的Session下执行SQL语句。
用户可通过此接口执行SQL语句，输入为SQL语句、SQL Session id、绑定参数等信息，返回语句执行结果或statement id。
此接口支持异步和同步两种执行模式，由入参is_sync参数决定。如果是异步执行，配套使用[查看SQL执行结果](ShowAuraV2SqlStatementResult.xml)接口查询语句结果。
如果是同步执行，接口会等待一段时间接收结果，如果执行完毕会返回执行结果，如果没有执行完毕，会返回一个运行中状态，后续可以使用[查看SQL执行结果](ShowAuraV2SqlStatementResult.xml)接口查询语句结果。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`POST /v2/workspaces/{{workspace_id}}/aura-sessions/statements`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --workspace_id
    required    string    path    **参数解释**：工作空间的ID。
    **约束限制**：不涉及。
    **取值范围**：长度为1~36个字符，支持大小写英文字母、数字、连字符。
    **默认取值**：不涉及。
  --session_id
    required    string    body    **参数解释**：Session的ID。
    **取值范围**：长度为1~36个字符，支持大小写英文字母、数字、连字符。
  --statement
    required    string    body    **参数解释**：SQL statement信息。
    **约束限制**：不涉及。
    **取值范围**：长度为1~10000000个字符。
    **默认取值**：不涉及。
  --bindings.[N].[N]
    optional    array<array<string>>    body    **参数解释**：SQL语句的参数绑定列表，用于绑定变量传参。外层数组为绑定集合（实际使用首个元素 bindings[0]），内层数组为单条SQL的参数值列表，每个字符串元素为单个参数值。
    **约束限制**：
      - 外层数组元素个数：0~1。
      - 内层数组元素个数：0~200。
      - 每个参数值字符串长度：0~500个字符。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --is_maintain_statement
    optional    boolean    body    **参数解释**：是否来自运维通道。
    **约束限制**：不涉及。
    **取值范围**：
     - true：运维通道语句。
     - false：不是运维通道语句。
    **默认取值**：false
  --is_sync
    optional    boolean    body    **参数解释**：同步执行或异步执行。
    **约束限制**：不涉及。
    **取值范围**：
      - true：同步。
      - false：异步。
    **默认取值**：true（未传时默认同步执行）。
  --limit
    optional    integer    body    **参数解释**：返回结果集的最大行数限制。
    **约束限制**：不涉及。
    **取值范围**：1~2147483647，单位：行。
    **默认取值**：不涉及。
  --max_retry_times
    optional    integer    body    **参数解释**：资源不足时重试次数。
    **约束限制**：不涉及。
    **取值范围**：1~6000。
    **默认取值**：不涉及。
  --resultset_fetch_mode
    optional    string    body    **参数解释**：获取结果集的方式。
    **约束限制**：不涉及。
    **取值范围**：
      - DEFAULT：直接返回结果集。
      - READ_OBS：返回结果集在桶上的路径，而不是直接返回结果集。
    **默认取值**：DEFAULT。
  --statement_name
    optional    string    body    **参数解释**：作业名称。
    **约束限制**：长度不超过64个字符，仅允许字母、数字、中文、下划线和连字符。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --statement_type
    optional    string    body    **参数解释**：作业类型。
    **约束限制**：不涉及。
    **取值范围**：
      - SQL：SQL查询。
      - JOB：作业。
    **默认取值**：SQL。
  --wait_timeout
    optional    integer    body    **参数解释**：SQL排队等待时间，单位：秒。
    **约束限制**：不涉及。
    **取值范围**：300~86400。
    **默认取值**：不涉及。
```

## 请求示例

1. 执行 `hcloud AIDataLake ExecuteAuraSqlStatement --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AIDataLake ExecuteAuraSqlStatement --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "bindings": [
      {}
    ],
    "is_maintain_statement": true,
    "is_sync": true,
    "limit": 1,
    "max_retry_times": 1,
    "resultset_fetch_mode": "value",
    "session_id": "value",
    "statement": "value",
    "statement_name": "value",
    "statement_type": "value",
    "wait_timeout": 1
  },
  "path": {
    "workspace_id": "value"
  }
}
```

```bash
hcloud AIDataLake ExecuteAuraSqlStatement --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
