# ShowSparkSql

查看SparkSql作业的详细信息，此接口为同步接口。包括作业状态、SQL内容、执行参数等，调用成功后直接返回作业详细信息。可通过[执行SparkSql作业](RunSparkSql.xml)接口创建作业，通过[查询SparkSql作业列表](ListSparkSqls.xml)接口查询作业列表。


- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`GET /v2/workspaces/{{workspace_id}}/spark-sqls/{{statement_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --statement_id
    required    string    path    **参数解释**：statement id。
    **约束限制**：不涉及。
    **取值范围**：长度为1~36个字符，支持大小写英文字母、数字、下划线。
    **默认取值**：不涉及。
  --workspace_id
    required    string    path    **参数解释**：工作空间的ID。
    **约束限制**：不涉及。
    **取值范围**：长度为1~36个字符，支持大小写英文字母、数字、连字符。
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud AIDataLake ShowSparkSql --cli-profile=profileName --statement_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "catalog_context": {
    "catalog_name": "hive_catalog",
    "database_name": "default"
  },
  "client_token": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
  "create_time": 1698776400000,
  "create_user": {
    "user_id": "user123",
    "user_name": "admin"
  },
  "end_time": 1698776700000,
  "endpoint_name": "spark-endpoint-01",
  "labels": [
    {
      "key": "env",
      "value": "production"
    }
  ],
  "log_url": "obs://zdf-test/aidatalake/workspace_a1b2c3d4/spark/endpoint_e5f6g7h8/jobs/logs/2026_04_27/sql-engine-6c98db52/spark.log",
  "metric_statistics": {
    "bad_records": 0,
    "cpu_time": 3000,
    "input_bytes": 1048576,
    "input_records": 1000,
    "output_bytes": 524288,
    "output_records": 500
  },
  "parameters": [
    {
      "key": "id_param",
      "value": "12345",
      "value_type": "INTEGER"
    }
  ],
  "result": {
    "execution_profile_path": "obs://zdf-test/aidatalake/workspace_a1b2c3d4/spark/endpoint_e5f6g7h8/jobs/sql_profile/6c98db52-cac2-4ff1-9a91-b7793e95557d/",
    "result_format": "csv",
    "result_path": "obs://zdf-test/aidatalake/workspace_a1b2c3d4/spark/endpoint_e5f6g7h8/jobs/sql_result/6c98db52-cac2-4ff1-9a91-b7793e95557d/result.csv"
  },
  "spark_config": {
    "spark.executor.cores": "2",
    "spark.executor.memory": "4g"
  },
  "start_time": 1698776450000,
  "state": "SUCCEED",
  "statement": "SELECT * FROM table_name LIMIT 100",
  "statement_id": "6c98db52-cac2-4ff1-9a91-b7793e95557d",
  "statement_type": "DQL",
  "timeout": {
    "queued_timeout": 180,
    "running_timeout": 720
  }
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
