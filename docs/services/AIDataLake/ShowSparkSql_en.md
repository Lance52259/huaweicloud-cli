# ShowSparkSql

View SparkSql job details, This API is synchronous. Includes job status, SQL content, execution parameters, etc. Returns job details directly after successful call. Can be obtained through[Execute SparkSql Job](RunSparkSql.xml) API to create jobs, through[List SparkSql Jobs](ListSparkSqls.xml) API to query job list.


- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `GET /v2/workspaces/{{workspace_id}}/spark-sqls/{{statement_id}}`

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
hcloud AIDataLake ShowSparkSql --cli-profile=profileName --statement_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  endpoint_name
    string    **Parameter Description**: Endpoint name, used to specify the SparkSql execution environment.
    **Value Range**: Can only consist of lowercase English letters, numbers and hyphens, must start with a lowercase English letter and end with a lowercase English letter or number, with length of 1-63 characters.
  client_token
    string    **Parameter Description**: SparkSql Job transaction ID, used to prevent duplicate submissions.
    **Value Range**: Uses UUID format, length is 36 characters, e.g.: xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx.
  catalog_context.catalog_name
    string    **Parameter Description**: Catalog name, used to specify the data catalog used by the job.
    **Value Range**: Length does not exceed 128 characters.
  catalog_context.database_name
    string    **Parameter Description**: Default database name, used to specify the database used by the job.
    **Value Range**: Length does not exceed 128 characters.
  statement
    string    **Parameter Description**: User SQL statement, used to execute data queries, data operations, and other tasks.
    **Value Range**: Length does not exceed 500000 characters.
  parameters.[N].key
    string    **Parameter Description**: Placeholder key, used to identify parameter positions in SQL statements. e.g.: in SQL statements${key}。
    **Constraints**: N/A.
    **Value Range**: Length is 1-128 characters.
    **Default Value**: N/A.
  parameters.[N].value
    string    **Parameter Description**: Placeholder value, used to replace placeholders in SQL statements. Based on value_type, the value format differs.
    - STRING: String, e.g.: “xxx”.
    - DECIMAL: Fixed-point number, e.g.: “12.1”.
    - INTEGER: Integer, e.g.: “13”.
    - DATE: Date timestamp, e.g.: “1779188276372”.
    - TIMESTAMP: Timestamp, e.g.: “1779188276372”.
    **Value Range**: Length is 1-512 characters.
    **Default Value**: N/A.
  parameters.[N].value_type
    string    **Parameter Description**: Placeholder type, used to identify the data type of the placeholder value.
    **Constraints**: N/A.
    **Value Range**: 
      - STRING: String type.
      - DECIMAL: Fixed-point number type.
      - INTEGER: Integer type.
      - DATE: Date type.
      - TIMESTAMP: Timestamp type.
    **Default Value**: STRING。
  statement_type
    string    **Parameter Description**: SQL job type, used to identify the type of job.
    **Value Range**: 
    - DDL: Jobs that create, modify, or delete metadata, DESC/SHOW statements.
    - DCL: Jobs for permission granting and revocation.
    - DQL: Query statements SELECT.
    - DML: Jobs that append, delete, or update new data in tables.
  statement_id
    string    **Parameter Description**: ID of the SparkSql job, used to uniquely identify a SparkSql job execution.
    **Value Range**: Uses UUID format, length is 36 characters, e.g.: 80ceaaff-3cfc-4162-a56f-70031ea4fa91.
  state
    string    **Parameter Description**: SparkSql Job status, used to identify the execution status of the job.
    **Value Range**: 
    - QUEUED：Queued.
    - RUNNING: Running.
    - CANCELING: Cancelling.
    - CANCELED: Cancelled.
    - FAILED: Execution failed.
    - QUEUED_TIMEOUT: Queue timeout.
    - RUNNING_TIMEOUT: Execution timeout.
    - SUCCEED: Execution succeeded.
  error.message
    string    **Parameter Description**: SparkSql error description, used to explain the specific cause of the error.
    **Value Range**: Length is 1-1024 characters, e.g.: table does not exist.
  error.sql_state
    string    **Parameter Description**: SparkSql error code, used to identify the error type.
    **Value Range**: Uses standard SQL error code format, e.g.: 42P01.
  error.error_class
    string    **Parameter Description**: SparkSql error type, used to identify the error classification.
    **Value Range**: Length is 1-128 characters, e.g.: SCHEMA_ALREADY_EXISTS。
  error.line
    integer    **Parameter Description**: Error line number, used to locate the error position in the SQL statement.
    **Value Range**: Integer greater than 0, e.g.: 2.
  error.start_position
    integer    **Parameter Description**: Error start position, used to locate the starting character position of the error in the SQL statement.
    **Value Range**: Integer greater than 0, e.g.: 2.
  spark_config.{*}
    string    **Parameter Description**: User-defined Spark parameter configuration, used to configure Spark parameters during job execution.
  image.release_version
    string    **Parameter Description**: SparkSql cluster version information (AIDalake.xxx (Sparkx.xx.x,JRExx.x))。
    **Value Range**: Length is 1-512 characters.
  image.image_version_type
    string    **Parameter Description**: SparkSql cluster image version type.
    **Value Range**: 
    - STABLE: Stable.
    - RECOMMEND: Recommended.
    - BETA: Beta.
  result.result_format
    string    **Parameter Description**: Query SQL result format, used to specify the storage format of results.
    **Value Range**: csv、arrow。
  result.result_path
    string    **Parameter Description**: OBS path for query SQL results, used to store SQL query result data.
    **Value Range**: Uses OBS path format, e.g.: obs://bucket/aidatalake/workspace_xxx/spark/endpoint_xxx/jobs/sql_result/{statement_id}/result.csv。
  result.result_records
    integer    **Parameter Description**: Query result row count, indicating the number of data rows returned by the SQL query.
  result.result_bytes
    integer    **Parameter Description**: Query result byte count, indicating the data size returned by the SQL query.
  result.execution_profile_path
    string    **Parameter Description**: Job execution plan storage path, used to store job execution plan information.
    **Value Range**: Uses OBS path format, e.g.: obs://bucket/aidatalake/workspace_xxx/spark/endpoint_xxx/jobs/sql_profile/{statement_id}/。
  metric_statistics.bad_records
    integer    **Parameter Description**: Dirty data row count, used to identify error data rows found during processing.
    **Value Range**: Integer greater than or equal to 0.
  metric_statistics.input_bytes
    integer    **Parameter Description**: Read data bytes, used to identify the data volume read by the job.
    **Value Range**: Integer greater than or equal to 0, in bytes.
  metric_statistics.input_records
    integer    **Parameter Description**: Read data row count, used to identify the data records read by the job.
    **Value Range**: Integer greater than or equal to 0.
  metric_statistics.output_bytes
    integer    **Parameter Description**: Output data bytes, used to identify the data volume output by the job.
    **Value Range**: Integer greater than or equal to 0, in bytes.
  metric_statistics.output_records
    integer    **Parameter Description**: Output data row count, used to identify the data records output by the job.
    **Value Range**: Integer greater than or equal to 0.
  metric_statistics.cpu_time
    integer    **Parameter Description**: Compute CPU seconds, used to identify compute resources consumed by the job.
    **Value Range**: Integer greater than or equal to 0, in seconds.
  timeout.queued_timeout
    integer    **Parameter Description**: Job queue timeout, in minutes. If the job has not started running after this time, the job will be marked as queue timeout and failed.
    **Value Range**: 10-180 minutes.
  timeout.running_timeout
    integer    **Parameter Description**: Job execution timeout, in minutes. If the job has not finished after this time, the job will be cancelled and marked as execution timeout.
    **Value Range**: 10-720 minutes.
  log_url
    string    **Parameter Description**: Log OBS archive path, used to store job execution log information. Including: result (SQL execution results), metric_statistics (SQL execution metric statistics), timeout (SQL timeout), error (error message）。
    **Value Range**: Uses OBS path format, e.g.: obs://bucket/aidatalake/workspace_xxx/spark/endpoint_xxx/jobs/logs/2026_04_27/{job_id}/spark.log。
  create_time
    integer    **Parameter Description**: Job creation time, used to identify job creation time timestamp.
    **Value Range**: Integer greater than or equal to 0, in milliseconds.
  start_time
    integer    **Parameter Description**: Job start time, used to identify the timestamp when the job started executing.
    **Value Range**: Integer greater than or equal to 0, in milliseconds.
  end_time
    integer    **Parameter Description**: Job end time, used to identify the timestamp when the job completed execution.
    **Value Range**: Integer greater than or equal to 0, in milliseconds.
  create_user.user_id
    string    **Parameter Description**: User ID for job creation, used to identify the job creator.
    **Value Range**: Length is 1-256 characters.
  create_user.user_name
    string    **Parameter Description**: User name for job creation, used to identify the job creator.
    **Value Range**: Length is 1-256 characters.
  labels.[N].key
    string    **Parameter Description**: Tag key, used to identify the type or category of the tag.
    **Value Range**: Length is 1-128 characters.
  labels.[N].value
    string    **Parameter Description**: Tag value, used to identify the specific content or attribute of the tag.
    **Value Range**: Length is 1-128 characters.
  shared_spark_ui.url
    string    **Parameter Description**: Shared link credential.
    **Constraints**: N/A.
    **Value Range**: Shared URL format, length is 1-1024 characters.
    **Default Value**: N/A.
  shared_spark_ui.expired_at
    integer    **Parameter Description**: Expiration timestamp; the shared link is unavailable after this time, in milliseconds.
    **Constraints**: Millisecond timestamp.
    **Value Range**: N/A.
    **Default Value**: N/A.
```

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
  "shared_spark_ui": {
    "expired_at": 1698780000000,
    "url": "https://xxx.region.myhuaweicloud.com/v2/workspaces/{workspace_id}/spark-sqls/{statement_id}/shared-spark-ui?token=xxx"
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
