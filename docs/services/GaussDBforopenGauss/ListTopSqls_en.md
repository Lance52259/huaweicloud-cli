# ListTopSqls

This API is used to query top SQL statements by instance ID.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/top-sql-list`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    
    **Default Value**:
    en-us
  --instance_id
    required    string    path    **Definition**:
    Instance ID, this parameter is the unique identifier for the instance created by the user.
    **Constraints**:
    N/A
    **Range**:
    Can only consist of English letters and numbers, with a length of 36 characters.
    **Default Value**:
    N/A
  --end_time
    required    integer    body    **Definition**:
    End time.
    **Constraints**:
    The value is a 13-digit UNIX timestamp, in milliseconds. The time zone is UTC.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --instance_id
    required    string    body    **Definition**:
    Instance ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --node_ids.[N]
    required    array<string>    body    **Definition**:
    IDs of selected instance nodes.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --start_time
    required    integer    body    **Definition**:
    Start time.
    **Constraints**:
    The value is a 13-digit UNIX timestamp, in milliseconds. The time zone is UTC.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --db_name
    optional    string    body    **Definition**:
    Name of the database where a top SQL statement is executed.
    **Constraints**:
    This parameter is displayed only when the DB engine version is 8.200 or later.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --end_time_utc
    optional    string    body    **Definition**:
    End time.
    **Constraints**:
    UTC time.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --multi_queries.[N].condition
    optional    string    body    **Definition**:
    Combined condition.
    **Constraints**:
    N/A
    **Range**:
    The value can only be and, or, AND or OR.
    **Default Value**:
    N/A
  --multi_queries.[N].is_fuzzy
    optional    boolean    body    **Definition**:
    Set of multiple search criteria.
    **Constraints**:
    The value can only be true for fuzzy query.
    **Range**:
    - true：fuzzy search
    - false：exact match
    
    **Default Value**:
    true
  --multi_queries.[N].name
    optional    string    body    **Definition**：
    Name of the field to be queried.
    **Constraints**：
    Only the character string query is supported.
    **Range**：
    1 to 128 characters, including letters (case-sensitive), digits, and underscores (_)
    **Default Value**：
    N/A
  --multi_queries.[N].values.[N]
    optional    array<string>    body    **Definition**:
    Set of multiple search criteria. The value is a list of 1 to 5 characters.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --sql_id
    optional    string    body    **Definition**:
    ID of a normalized top SQL statement.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --sql_text
    optional    string    body    **Definition**:
    Text of top SQL statements.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --start_time_utc
    optional    string    body    **Definition**:
    Start time.
    **Constraints**:
    UTC time.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --support_system
    optional    boolean    body    **Definition**:
    Whether to display system users.
    **Constraints**:
    N/A
    **Range**:
    - true：System users are displayed.
    - false：System users are not displayed.
    
    **Default Value**:
    N/A
  --user_name
    optional    string    body    **Definition**:
    Name of the user who executed a top SQL statement.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ListTopSqls --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ListTopSqls --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "db_name": "postgres",
    "end_time": 1699241325310,
    "end_time_utc": "2025-09-01T01:47:55+0000",
    "instance_id": "4a0d8bce30f84a73adebb1dea294ab9cin14",
    "multi_queries": [
      {
        "condition": "AND",
        "is_fuzzy": true,
        "name": "query",
        "values": [
          {}
        ]
      }
    ],
    "node_ids": [
      {}
    ],
    "sql_id": "2252773343",
    "sql_text": "select pg_sleep(5)",
    "start_time": 1699195882188,
    "start_time_utc": "2025-09-01T01:47:55+0000",
    "support_system": false,
    "user_name": "rdsAdmin"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss ListTopSqls --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    **Definition**:
    Total number of top SQL statements.
    **Range**:
    N/A
  top_sql_infos.[N].sql_id
    string    **Definition**:
    ID of a normalized top SQL statement.
    **Range**:
    N/A
  top_sql_infos.[N].user_name
    string    **Definition**:
    Name of the user who executed a top SQL statement.
    **Range**:
    N/A
  top_sql_infos.[N].sql_text
    string    **Definition**:
    Text of top SQL statements.
    **Range**:
    N/A
  top_sql_infos.[N].calls_percent
    string    **Definition**:
    Call frequency ratio of top SQL statements.
    **Range**:
    0-100。
  top_sql_infos.[N].cpu_percent
    string    **Definition**:
    CPU overhead ratio of top SQL statements.
    **Range**:
    0-100。
  top_sql_infos.[N].io_percent
    string    **Definition**:
    I/O overhead ratio of top SQL statements.
    **Range**:
    0-100。
  top_sql_infos.[N].calls
    string    **Definition**
    Number of calls of top SQL statements.
    **Range**
    ≥0
  top_sql_infos.[N].returned_rows
    string    **Definition**
    Number of tuples returned by top SQL statements.
    **Range**
    ≥0
  top_sql_infos.[N].tuple_read
    string    **Definition**
    Number of tuples read by top SQL statements.
    **Range**
    ≥0
  top_sql_infos.[N].avg_elapse_time
    string    **Definition**
    Average execution time of top SQL statements. Unit: ms
    **Range**
    ≥0
  top_sql_infos.[N].total_elapse_time
    string    **Definition**
    Total execution time of top SQL statements. Unit: ms
    **Range**
    ≥0
  top_sql_infos.[N].cpu_time
    string    **Definition**:
    CPU overhead of top SQL statements. Unit: ms
    **Range**:
    N/A
  top_sql_infos.[N].io_time
    string    **Definition**:
    I/O overhead of top SQL statements. Unit: ms
    **Range**:
    N/A
  top_sql_infos.[N].min_elapse_time
    string    **Definition**:
    Minimum execution time of top SQL statements. Unit: ms
    **Range**:
    N/A
  top_sql_infos.[N].max_elapse_time
    string    **Definition**:
    Maximum execution time of top SQL statements. Unit: ms
    **Range**:
    N/A
  top_sql_infos.[N].sql_hit_ratio
    string    **Definition**
    Hit ratio of top SQL statements.
    **Range**
    ≥0
  top_sql_infos.[N].node_id
    string    **Definition**:
    ID of the node where top SQL statements are executed.
    **Range**:
    N/A
  top_sql_infos.[N].db_name
    string    **Definition**:
    Name of the database where top SQL statements are executed. (This parameter is displayed only when the DB engine version is 8.200 or later.)
    **Range**:
    N/A
  top_sql_infos.[N].node_name
    string    **Definition**:
    Name of the node where top SQL statements are executed.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "top_sql_infos": [
    {
      "avg_elapse_time": "21799",
      "calls": "1",
      "calls_percent": "0.00",
      "cpu_percent": "0.01",
      "cpu_time": "21869",
      "io_percent": "0.02",
      "io_time": "42",
      "max_elapse_time": "21799",
      "min_elapse_time": "21799",
      "node_id": "0b46316a1c4d44fb8627042c82af6b29no14",
      "node_name": "gauss-3c75-lc_root_0",
      "returned_rows": "0",
      "sql_id": "2252773343",
      "sql_text": "select pg_sleep(5);",
      "total_elapse_time": "21799",
      "tuple_read": "318",
      "user_name": "rdsAdmin"
    }
  ],
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
