# ShowAuraSqlStatementResult

查询SQL语句执行结果。
用户可通过该接口查询SQL语句执行结果，输入为SQL Session id、statement id，返回执行结果。
此接口为同步接口，无配套使用接口和特殊场景。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`GET /v2/workspaces/{{workspace_id}}/aura-sessions/{{session_id}}/statements/{{statement_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --session_id
    required    string    path    **参数解释**：会话ID。
    **约束限制**：不涉及。
    **取值范围**：长度为1~36个字符，支持大小写英文字母、数字、连字符。
    **默认取值**：不涉及。
  --statement_id
    required    string    path    **参数解释**：statement id。
    **约束限制**：不涉及。
    **取值范围**：长度为1~36个字符，支持大小写英文字母、数字、下划线。
    **默认取值**：不涉及。
  --workspace_id
    required    string    path    **参数解释**：工作空间ID，可通过[获取工作空间ID](aidatalake_02_0044.xml)获取。
    **约束限制**：不涉及。
    **取值范围**：长度为32~36的英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
  --is_enable_obs_path
    optional    boolean    query    **参数解释**：是否返回结果集的obs路径。
    **约束限制**：不涉及。
    **取值范围**：
      - true：返回结果集的obs路径。
      - false：返回结果集。
    **默认取值**：不涉及。
  --page_num
    optional    integer    query    **参数解释**：查询页码。
    **约束限制**：不涉及。
    **取值范围**：1~2147483647。
    **默认取值**：不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AIDataLake ShowAuraSqlStatementResult --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AIDataLake ShowAuraSqlStatementResult --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "session_id": "value",
    "statement_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "is_enable_obs_path": true,
    "page_num": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AIDataLake ShowAuraSqlStatementResult --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    **参数解释**：SQL执行结果，可见下方响应示例。
    **取值范围**：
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
    - **results**（Array of StatementResult objects）：每条SQL执行结果。
    ---
    ## StatementResult
    - **status**（String）：SQL执行状态。
      - PGRES_TUPLES_OK：查询成功并含结果集。
      - PGRES_COMMAND_OK：查询成功并含结果集。
      - PGRES_FATAL_ERROR：执行失败。
    - **statement_id**（String）：语句ID。
    - **num_rows**（Integer）：查询结果总行数。
    - **row_count**（Integer）：当前页实际返回行数。
    - **page_no**（Integer）：当前页码。
    - **page_count**（Integer）：总页数。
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
{
  "results": [
    {
      "err_code": "0",
      "message": "",
      "num_rows": 2,
      "page_count": 1,
      "page_no": 1,
      "result_set": {
        "columns": [
          {
            "column_id": 1,
            "format": 0,
            "name": "a",
            "size": 4,
            "table_id": 2147483647,
            "type": 23,
            "type_mod": -1
          },
          {
            "column_id": 2,
            "format": 0,
            "name": "b",
            "size": 4,
            "table_id": 2147483647,
            "type": 23,
            "type_mod": -1
          }
        ],
        "rows": [
          [
            "1",
            "2"
          ],
          [
            "1",
            "2"
          ]
        ]
      },
      "row_count": 2,
      "sql_state": "0",
      "statement_id": "49131d25-1824-4f29-860c-832bdd19dfd3",
      "status": "PGRES_TUPLES_OK"
    }
  ],
  "session_id": "6399466e-8908-4c9d-8399-48479c8b06f7",
  "statement_id": "49131d25-1824-4f29-860c-832bdd19dfd3",
  "status": 0
}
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
