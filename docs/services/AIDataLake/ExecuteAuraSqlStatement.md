# ExecuteAuraSqlStatement

在指定的Session下执行SQL语句。
用户可通过此接口执行SQL语句，输入为SQL语句、SQL Session id、绑定参数等信息，返回语句执行结果或statement id。
此接口支持异步和同步两种执行模式，由入参is_sync参数决定。如果是异步执行，配套使用[查看SQL执行结果](ShowAuraV2SqlStatementResult.xml)接口查询语句结果。
如果是同步执行，接口会等待一段时间接收结果，如果执行完毕会返回执行结果，如果没有执行完毕，会返回一个运行中状态，后续可以使用[查看SQL执行结果](ShowAuraV2SqlStatementResult.xml)接口查询语句结果。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`POST /v2/workspaces/{{workspace_id}}/aura-sessions/statements`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --workspace_id
    required    string    path    **参数解释**：工作空间ID，可通过[获取工作空间ID](aidatalake_02_0044.xml)获取。
    **约束限制**：不涉及。
    **取值范围**：长度为32~36的英文字符、数字和中划线的组合。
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
    optional    array<string>    body    -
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

1. **获取操作参数JSON骨架**

执行 `hcloud AIDataLake ExecuteAuraSqlStatement --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AIDataLake ExecuteAuraSqlStatement --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "bindings": [
      {}
    ],
    "is_maintain_statement": true,
    "is_sync": true,
    "limit": 100,
    "max_retry_times": 0,
    "resultset_fetch_mode": "DEFAULT",
    "session_id": "bc8111bf-3601-4905-8ddd-b41d3e636a4f",
    "statement": "select * from aaa",
    "statement_name": "test_job_001",
    "statement_type": "string",
    "wait_timeout": 0
  },
  "path": {
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AIDataLake ExecuteAuraSqlStatement --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    **参数解释**：执行SQL的响应信息。
    **取值范围**：
    异步或同步执行超时执行结果：
    ## StatementResponse
    - **status**（Integer）：请求整体执行状态。
      - 0：成功。
      - -1：失败。
      - 1： 执行中。
      - 2：执行完成但无结果集。
      - 3：排队等待中。
      - 4：语句未正常执行。
    - **session_id**（String，UUID）：当前执行会话唯一标识。
    - **statement_id**（String，UUID）：本次语句执行唯一标识。
    同步执行正常返回结果：
    ## StatementResponse
    - **status**（Integer）：请求整体执行状态
      - 0：成功。
      - -1：失败。
      - 1： 执行中。
      - 2：执行完成但无结果集。
      - 3：排队等待中。
      - 4：语句未正常执行。
    - **session_id**（String，UUID）：当前执行会话唯一标识。
    - **statement_id**（String，UUID）：本次语句执行唯一标识。
    - **results**（Array of StatementResult objects）：每条SQL执行结果。
    ---
    ## StatementResult
    - **status**（String）：SQL执行状态。
      - PGRES_TUPLES_OK：查询成功并含结果集。
      - PGRES_COMMAND_OK：执行成功无结果。
      - PGRES_FATAL_ERROR：执行失败。
    - **statement_id**（String）：语句ID。
    - **num_rows**（Integer）：查询结果总行数。
    - **row_count**（Integer）：当前页实际返回行数。
    - **page_no**（Integer）：当前页码。
    - **page_count**（Integer）： 总页数。
    - **err_code**（String）：错误码，0表示无错误，其他数值参见错误信息。
    - **sql_state**（String）：SQL状态码。
    - **message**（String）：执行信息或错误详情。
    - **result_set**（Object，type: StatementResultSet）：仅查询成功时含有效数据，否则为空结构。
    ---
    ## StatementResultSet
    - **columns**（Array of RowType objects）：列元数据列表。
    - **rows**（Array of String arrays）：实际数据行，每行顺序与columns对应。
    ---
    ## RowType
    - **name**（String）：列名。
    - **table_id**（Integer）：表的ID。
    - **column_id**（Integer）：列的ID。
    - **format**（Integer）：格式。
    - **type**（Integer）：PG类型OID。
    - **size**（Integer）：大小。
    - **type_mod**（Integer）：typemod。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AIDataLake.00092031",
  "error_msg": "Invalid parameter name",
  "solution_msg": "Please enter parameters in the correct format."
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "AIDataLake.00090030",
  "error_msg": "Unauthorized requests.",
  "solution_msg": "Check permissions and retry after authorization."
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "AIDataLake.00090009",
  "error_msg": "The resource not exists.",
  "solution_msg": "Please try to use correct info."
}
```
### 错误响应示例（HTTP 408）

```json
{
  "error_code": "common.00000408",
  "error_msg": "timeout exception occurred"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "common.00000500",
  "error_msg": "internal error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
