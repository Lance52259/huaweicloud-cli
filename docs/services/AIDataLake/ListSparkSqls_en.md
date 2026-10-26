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
  --statement_types.[N]
    optional    array<string>    query    **Parameter Description**: Job type list, used to filter by job type.
    **Constraints**: The number of array elements cannot exceed 4.
  --states.[N]
    optional    array<string>    query    **Parameter Description**: SparkSql Job status list, used to filter jobs by status.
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
    "statement_types.[N]": [
      "value1"
    ],
    "states.[N]": [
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
