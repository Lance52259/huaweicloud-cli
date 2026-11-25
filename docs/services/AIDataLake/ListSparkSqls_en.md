# ListSparkSqls

Query Spark under the workspaceSql job list, This API is synchronous. Supports filtering by job status, creation time, SQL fragments, etc. Returns job list data directly after successful call. Can be obtained through[Show SparkSql Job Details](ShowSparkSql.xml) API to view job details.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `GET /v2/workspaces/{{workspace_id}}/spark-sqls`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --workspace_id
    required    string    path    **Parameter Description**: Workspace ID.
    **Constraints**: N/A.
    **Value Range**: Length is 1-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
  --create_time_after
    optional    integer    query    **Parameter Description**: Used for querying creation Jobs after this time point.
    **Constraints**: N/A.
    **Value Range**: Uses unix timestamp format, in milliseconds, minimum value is 1764061598000.
    **Default Value**: N/A.
  --create_time_before
    optional    integer    query    **Parameter Description**: Used for querying creation Jobs before this time point.
    **Constraints**: N/A.
    **Value Range**: Uses unix timestamp format, in milliseconds, minimum value is 1764061598000.
    **Default Value**: N/A.
  --create_user_id
    optional    string    query    **Parameter Description**: Job creator ID, used to filter jobs by creator.
    **Constraints**: N/A.
    **Value Range**: Length is 1-256 characters.
    **Default Value**: N/A.
  --create_user_name
    optional    string    query    **Parameter Description**: Job creator name, used for exact filtering of jobs by creator.
    **Constraints**: N/A.
    **Value Range**: Length is 1-256 characters.
    **Default Value**: N/A.
  --endpoint_name
    optional    string    query    **Parameter Description**: Endpoint name, used to specify the SparkSql execution environment for the query.
    **Constraints**: N/A.
    **Value Range**: Can only consist of lowercase English letters, numbers and hyphens, must start with a lowercase English letter and end with a lowercase English letter or number, with length of 1-63 characters.
    **Default Value**: N/A.
  --labels
    optional    string    query    **Parameter Description**: Job tags, used to filter jobs by tags. Format is “key=value”, where “=” needs to be URL-encoded as “%3D”。
    **Constraints**: N/A.
    **Value Range**: Length is1~1024characters.
    **Default Value**: N/A.
  --limit
    optional    integer    query    **Parameter Description**: Query record count, used to specify the number of jobs returned.
    **Constraints**: N/A.
    **Value Range**: 1~100。
    **Default Value**: 10。
  --marker
    optional    string    query    **Parameter Description**: Job ID cursor position, used for pagination.
    **Constraints**: N/A.
    **Value Range**: Uses UUID format, length is 36 characters.
    **Default Value**: First query can be omitted or empty string, subsequent queries pass the next_marker value.
  --page_reverse
    optional    boolean    query    **Parameter Description**: Whether to reverse pagination query. Default is false, meaning forward pagination.
    When set to true, queries the previous page data, needs to be used with the marker parameter.
  --statement
    optional    string    query    **Parameter Description**: SQL fragment, used for fuzzy query of jobs containing the specified SQL fragment.
    **Constraints**: N/A.
    **Value Range**: Length is 1-128 characters.
    **Default Value**: N/A.
  --statement_id
    optional    string    query    **Parameter Description**: SparkSql Job ID, used to query the specified job.
    **Constraints**: N/A.
    **Value Range**: Can only consist of English letters (case-insensitive), numbers, underscores and hyphens, with length is 1-64 characters.
    **Default Value**: N/A.
  --statement_types
    optional    array    query    **Parameter Description**: Job type list, used to filter by job type.
    **Constraints**: The number of array elements cannot exceed 4.
  --states
    optional    array    query    **Parameter Description**: SparkSql Job status list, used to filter jobs by status.
    **Constraints**: The number of array elements cannot exceed 10.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AIDataLake ListSparkSqls --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AIDataLake ListSparkSqls --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "workspace_id": "value"
  },
  "query": {
    "create_time_after": 1,
    "create_time_before": 1,
    "create_user_id": "value",
    "create_user_name": "value",
    "endpoint_name": "value",
    "labels": "value",
    "limit": 1,
    "marker": "value",
    "page_reverse": true,
    "statement": "value",
    "statement_id": "value",
    "statement_types": [
      "value1"
    ],
    "states": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AIDataLake ListSparkSqls --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  page_info.next_marker
    string    **Parameter Description**: Next page cursor, used to identify the starting position of the next page data. Empty means no more data.
    **Value Range**: Uses UUID format, length is 36 characters, e.g.: 6c98db52-cac2-4ff1-9a91-b7793e95557d.
  page_info.previous_marker
    string    **Parameter Description**: Previous page cursor, used to identify the starting position of the previous page data. Empty means the current page is the first page.
    **Value Range**: Uses UUID format, length is 36 characters.
  page_info.current_count
    integer    **Parameter Description**: Current page data count, used to identify the number of data returned on the current page.
    **Value Range**: Integer greater than or equal to 0, maximum 100.
  statements.[N].statement_id
    string    **Parameter Description**: ID of the SparkSql job, used to uniquely identify a SparkSql job execution.
    **Value Range**: Uses UUID format, length is 36 characters, e.g.: 80ceaaff-3cfc-4162-a56f-70031ea4fa91.
  statements.[N].client_token
    string    **Parameter Description**: SparkSql Job transaction ID, used to prevent duplicate submissions.
    **Value Range**: Uses UUID format, length is 36 characters, e.g.: xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx.
  statements.[N].endpoint_name
    string    **Parameter Description**: Endpoint name, used to specify the SparkSql execution environment.
    **Value Range**: Can only consist of lowercase English letters, numbers and hyphens, must start with a lowercase English letter and end with a lowercase English letter or number, with length of 1-63 characters.
  statements.[N].catalog_context.catalog_name
    string    **Parameter Description**: Catalog name, used to specify the data catalog used by the job.
    **Value Range**: Length does not exceed 128 characters.
  statements.[N].catalog_context.database_name
    string    **Parameter Description**: Default database name, used to specify the database used by the job.
    **Value Range**: Length does not exceed 128 characters.
  statements.[N].statement
    string    **Parameter Description**: User SQL statement, used to execute data queries, data operations, and other tasks.
    **Value Range**: Length does not exceed 500000 characters.
  statements.[N].parameters.[N].key
    string    **Parameter Description**: Placeholder key, used to identify parameter positions in SQL statements. e.g.: in SQL statements${key}。
    **Constraints**: N/A.
    **Value Range**: Length is 1-128 characters.
    **Default Value**: N/A.
  statements.[N].parameters.[N].value
    string    **Parameter Description**: Placeholder value, used to replace placeholders in SQL statements. Based on value_type, the value format differs.
    - STRING: String, e.g.: “xxx”.
    - DECIMAL: Fixed-point number, e.g.: “12.1”.
    - INTEGER: Integer, e.g.: “13”.
    - DATE: Date timestamp, e.g.: “1779188276372”.
    - TIMESTAMP: Timestamp, e.g.: “1779188276372”.
    **Value Range**: Length is 1-512 characters.
    **Default Value**: N/A.
  statements.[N].parameters.[N].value_type
    string    **Parameter Description**: Placeholder type, used to identify the data type of the placeholder value.
    **Constraints**: N/A.
    **Value Range**: 
      - STRING: String type.
      - DECIMAL: Fixed-point number type.
      - INTEGER: Integer type.
      - DATE: Date type.
      - TIMESTAMP: Timestamp type.
    **Default Value**: STRING。
  statements.[N].state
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
  statements.[N].statement_type
    string    **Parameter Description**: SQL job type, used to identify the type of job.
    **Value Range**: 
    - DDL: Jobs that create, modify, or delete metadata, DESC/SHOW statements.
    - DCL: Jobs for permission granting and revocation.
    - DQL: Query statements SELECT.
    - DML: Jobs that append, delete, or update new data in tables.
  statements.[N].error.message
    string    **Parameter Description**: SparkSql error description, used to explain the specific cause of the error.
    **Value Range**: Length is 1-1024 characters, e.g.: table does not exist.
  statements.[N].error.sql_state
    string    **Parameter Description**: SparkSql error code, used to identify the error type.
    **Value Range**: Uses standard SQL error code format, e.g.: 42P01.
  statements.[N].error.error_class
    string    **Parameter Description**: SparkSql error type, used to identify the error classification.
    **Value Range**: Length is 1-128 characters, e.g.: SCHEMA_ALREADY_EXISTS。
  statements.[N].error.line
    integer    **Parameter Description**: Error line number, used to locate the error position in the SQL statement.
    **Value Range**: Integer greater than 0, e.g.: 2.
  statements.[N].error.start_position
    integer    **Parameter Description**: Error start position, used to locate the starting character position of the error in the SQL statement.
    **Value Range**: Integer greater than 0, e.g.: 2.
  statements.[N].result.result_format
    string    **Parameter Description**: Query SQL result format, used to specify the storage format of results.
    **Value Range**: csv、arrow。
  statements.[N].result.result_path
    string    **Parameter Description**: OBS path for query SQL results, used to store SQL query result data.
    **Value Range**: Uses OBS path format, e.g.: obs://bucket/aidatalake/workspace_xxx/spark/endpoint_xxx/jobs/sql_result/{statement_id}/result.csv。
  statements.[N].result.result_records
    integer    **Parameter Description**: Query result row count, indicating the number of data rows returned by the SQL query.
  statements.[N].result.result_bytes
    integer    **Parameter Description**: Query result byte count, indicating the data size returned by the SQL query.
  statements.[N].result.execution_profile_path
    string    **Parameter Description**: Job execution plan storage path, used to store job execution plan information.
    **Value Range**: Uses OBS path format, e.g.: obs://bucket/aidatalake/workspace_xxx/spark/endpoint_xxx/jobs/sql_profile/{statement_id}/。
  statements.[N].metric_statistics.bad_records
    integer    **Parameter Description**: Dirty data row count, used to identify error data rows found during processing.
    **Value Range**: Integer greater than or equal to 0.
  statements.[N].metric_statistics.input_bytes
    integer    **Parameter Description**: Read data bytes, used to identify the data volume read by the job.
    **Value Range**: Integer greater than or equal to 0, in bytes.
  statements.[N].metric_statistics.input_records
    integer    **Parameter Description**: Read data row count, used to identify the data records read by the job.
    **Value Range**: Integer greater than or equal to 0.
  statements.[N].metric_statistics.output_bytes
    integer    **Parameter Description**: Output data bytes, used to identify the data volume output by the job.
    **Value Range**: Integer greater than or equal to 0, in bytes.
  statements.[N].metric_statistics.output_records
    integer    **Parameter Description**: Output data row count, used to identify the data records output by the job.
    **Value Range**: Integer greater than or equal to 0.
  statements.[N].metric_statistics.cpu_time
    integer    **Parameter Description**: Compute CPU seconds, used to identify compute resources consumed by the job.
    **Value Range**: Integer greater than or equal to 0, in seconds.
  statements.[N].log_url
    string    **Parameter Description**: Log OBS archive path, used to store job execution logs.
    **Value Range**: Uses OBS path format, e.g.: obs://bucket/aidatalake/workspace_xxx/spark/endpoint_xxx/jobs/logs/2026_04_27/sql-engine-{statement_id}/spark.log。
  statements.[N].create_time
    integer    **Parameter Description**: Job creation time, using unix timestamp format.
    **Value Range**: In milliseconds.
  statements.[N].start_time
    integer    **Parameter Description**: Job start time, using unix timestamp format.
    **Value Range**: In milliseconds.
  statements.[N].end_time
    integer    **Parameter Description**: Job end time, using unix timestamp format.
    **Value Range**: In milliseconds.
  statements.[N].create_user.user_id
    string    **Parameter Description**: User ID for job creation, used to identify the job creator.
    **Value Range**: Length is 1-256 characters.
  statements.[N].create_user.user_name
    string    **Parameter Description**: User name for job creation, used to identify the job creator.
    **Value Range**: Length is 1-256 characters.
  statements.[N].spark_config.{*}
    string    Custom Spark configuration of the job. Keys are Spark configuration names (for example, spark.executor.memory), and both keys and values are strings of up to 10240 characters.
  statements.[N].labels.[N].key
    string    **Parameter Description**: Tag key, used to identify the type or category of the tag.
    **Value Range**: Length is 1-128 characters.
  statements.[N].labels.[N].value
    string    **Parameter Description**: Tag value, used to identify the specific content or attribute of the tag.
    **Value Range**: Length is 1-128 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 2,
    "next_marker": "a1b2c3d4-e5f6-7890-abcd-ef1234567890"
  },
  "statements": [
    {
      "catalog_context": {
        "catalog_name": "hive_catalog",
        "database_name": "default"
      },
      "client_token": "019f2601-c9b5-7d94-80f1-b9d3185433fe",
      "create_time": 1698776400000,
      "create_user": {
        "user_id": "user123",
        "user_name": "admin"
      },
      "endpoint_name": "spark-endpoint-01",
      "log_url": "obs://zdf-test/aidatalake/workspace_a1b2c3d4/spark/endpoint_e5f6g7h8/jobs/logs/2026_06_01/sql-engine-6c98db52/spark.log",
      "start_time": 1698776500000,
      "state": "RUNNING",
      "statement": "SELECT * FROM table_name LIMIT 100",
      "statement_id": "6c98db52-cac2-4ff1-9a91-b7793e95557d",
      "statement_type": "DQL"
    },
    {
      "catalog_context": {
        "catalog_name": "hive_catalog",
        "database_name": "db01"
      },
      "client_token": "01928d08-b96b-71fb-95ce-cce0789db8de",
      "create_time": 1782898538890,
      "create_user": {
        "user_id": "user456",
        "user_name": "admin"
      },
      "endpoint_name": "spark-sql-01",
      "log_url": "obs://zdf-test/aidatalake/workspace_a1b2c3d4/spark/endpoint_e5f6g7h8/jobs/logs/2026_06_01/sql-engine-01928d08/spark.log",
      "start_time": 1782898615461,
      "state": "RUNNING",
      "statement": "select * from inventory limit 10",
      "statement_id": "01928d08-b98a-73ce-91df-a7a0dc984207",
      "statement_type": "DQL"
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
