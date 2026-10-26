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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
