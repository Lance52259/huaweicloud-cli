# ShowSparkSql

View SparkSql job details, This API is synchronous. Includes job status, SQL content, execution parameters, etc. Returns job details directly after successful call. Can be obtained through[Execute SparkSql Job] (RunSparkSql.xml) API to create jobs, through[List SparkSql Jobs] (ListSparkSqls.xml) API to query job list.


- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `GET /v2/workspaces/{{workspace_id}}/spark-sqls/{{statement_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --statement_id
    required    string    path    **Parameter Description**: statement id.
    **Constraints**: N/A.
    **Value Range**: Length is 1-36 characters, supports uppercase and lowercase English letters, numbers, underscores.
    **Default Value**: N/A.
  --workspace_id
    required    string    path    **Parameter Description**: Workspace ID.
    **Constraints**: N/A.
    **Value Range**: Length is 1-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
```

## Examples

```bash
hcloud AIDataLake ShowSparkSql --cli-profile=profileName --statement_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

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
### Error response example (HTTP 400)

```json
{
  "error_code": "AIDataLake.01011001",
  "error_msg": "Invalid parameter statement",
  "solution_msg": "Please check the input parameters according to the documentation(statement for spark sql)."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "AIDataLake.01011003",
  "error_msg": "auth token not exists in header",
  "solution_msg": "Please check if auth token is included in the request header."
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "AIDataLake.01011005",
  "error_msg": "current account has no permission",
  "solution_msg": "Please connect administrators to add permission."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
