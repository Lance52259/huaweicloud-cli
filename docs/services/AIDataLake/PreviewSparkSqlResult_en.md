# PreviewSparkSqlResult

Preview SparkSql job query results, This API is synchronous. Only applicable to successfully executed DQL type jobs, can view the data content returned by the job, returns query result data directly after successful call. Can be obtained through[Show SparkSql Job Details](ShowSparkSql.xml) API to view job details.


- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `POST /v2/workspaces/{{workspace_id}}/spark-sqls/{{statement_id}}/preview`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --statement_id
    required    string    path    **Parameter Description**: statement id。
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
hcloud AIDataLake PreviewSparkSqlResult --cli-profile=profileName --statement_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result_format
    string    **Parameter Description**: Query SQL result format, used to specify the storage format of results.
    **Value Range**: csv，arrow。
  result_path
    string    **Parameter Description**: OBS path for query SQL results, used to store SQL query result data.
    **Value Range**: Uses OBS path format, e.g.: obs://bucket/aidatalake/workspace_xxx/spark/endpoint_xxx/jobs/sql_result/{statement_id}/result.csv。
  schema.[N].column_name
    string    **Parameter Description**: Column name, used to identify the column name in result data.
    **Value Range**: Length is 1-128 characters, e.g.: col1.
  schema.[N].column_type
    string    **Parameter Description**: Column type, used to identify the column data type in result data.
    **Value Range**: Supported data types, e.g.: STRING, INT, etc.
  rows.[N].[N]
    array<string>    -
```

## Output Examples

### Successful response example (HTTP 200)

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
