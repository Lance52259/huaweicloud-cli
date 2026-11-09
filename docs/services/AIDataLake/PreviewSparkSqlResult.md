# PreviewSparkSqlResult

预览SparkSql作业的查询结果，此接口为同步接口。仅适用于执行成功的DQL类型作业，可查看作业返回的数据内容，调用成功后直接返回查询结果数据。可通过[查看SparkSql作业详情](ShowSparkSql.xml)接口查看作业详细信息。


- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`POST /v2/workspaces/{{workspace_id}}/spark-sqls/{{statement_id}}/preview`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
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
```

## 请求示例

```bash
hcloud AIDataLake PreviewSparkSqlResult --cli-profile=profileName --statement_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result_format
    string    **参数解释**：查询类SQL结果格式，用于指定结果的存储格式。
    **取值范围**：csv，arrow。
  result_path
    string    **参数解释**：查询类SQL结果的OBS路径，用于存储SQL查询的结果数据。
    **取值范围**：采用OBS路径格式，例如：obs://bucket/aidatalake/workspace_xxx/spark/endpoint_xxx/jobs/sql_result/{statement_id}/result.csv。
  schema.[N].column_name
    string    **参数解释**：列名，用于标识结果数据中的列名称。
    **取值范围**：长度为1~128个字符，例如：col1。
  schema.[N].column_type
    string    **参数解释**：列类型，用于标识结果数据中的列数据类型。
    **取值范围**：支持的数据类型，例如：STRING、INT等。
  rows.[N].[N]
    array<string>    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result_format": "csv",
  "result_path": "obs://zdf-test/aidatalake/workspace_a1b2c3d4/spark/endpoint_e5f6g7h8/jobs/sql_result/01928d08-b98a-73ce-91df-a7a0dc984207/result.csv",
  "rows": [
    [
      "1",
      "test"
    ],
    [
      "2",
      "demo"
    ]
  ],
  "schema": [
    {
      "column_name": "id",
      "column_type": "int"
    },
    {
      "column_name": "name",
      "column_type": "string"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AIDataLake.01011001",
  "error_msg": "Invalid parameter statement",
  "solution_msg": "Please check the input parameters according to the documentation(statement for spark sql)."
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "AIDataLake.01011003",
  "error_msg": "auth token not exists in header",
  "solution_msg": "Please check if auth token is included in the request header."
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "AIDataLake.01011005",
  "error_msg": "current account has no permission",
  "solution_msg": "Please connect administrators to add permission."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
