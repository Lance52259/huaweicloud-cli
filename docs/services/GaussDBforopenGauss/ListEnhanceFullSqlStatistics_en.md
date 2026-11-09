# ListEnhanceFullSqlStatistics

This API is used to query full SQL statistics of a GaussDB instance. The statistics include the total number of SQL records under each unique SQL ID and the average value of related time metrics. Enhanced condition-based filtering is supported. For example, multiple conditions can be combined for SQL text query (using the query field), and the total_sql_time and sql_count fields can be used for filtering based on conditions such as greater than, less than, and range.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/list-full-sql-statistics`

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
  --begin_time
    required    string    body    **Definition**:
    Query start time.
    **Constraints**:
    The value must use the format yyyy-mm-ddThh:mm:ssZ and conform to the ISO 8601 UTC standard. T is the separator between the calendar and the hourly notation of time. Z indicates the time zone offset. The plus sign (+) in the time zone must be URL-encoded to %2B, and the minus sign (-) in the time zone does not need to be encoded.
    For example, in the Beijing time zone, the time zone offset is shown as +0800 and the value (2024-03-15T17:20:33+0800) of begin_time needs to be encoded as 2024-03-15T17:20:33%2B0800.
    **Range**:
    The time range from begin_time to end_time cannot exceed 30 days.
    **Default Value**:
    N/A
  --end_time
    required    string    body    **Definition**:
    Query end time.
    **Constraints**:
    The value must use the format yyyy-mm-ddThh:mm:ssZ and conform to the ISO 8601 UTC standard. T is the separator between the calendar and the hourly notation of time. Z indicates the time zone offset. The plus sign (+) in the time zone must be URL-encoded to %2B, and the minus sign (-) in the time zone does not need to be encoded.
    For example, in the Beijing time zone, the time zone offset is shown as +0800 and the value (2024-03-16T17:20:33+0800) of end_time needs to be encoded as 2024-03-16T17:20:33%2B0800.
    **Range**:
    The time range from begin_time to end_time cannot exceed 30 days.
    **Default Value**:
    N/A
  --application_name
    optional    string    body    **Definition**:
    Application name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --client_addr
    optional    string    body    **Definition**:
    Client address.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --client_port
    optional    string    body    **Definition**:
    Port of the client.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --compare_conditions.[N].enable_equal
    optional    boolean    body    **Definition**:
    Whether to include the Equal to condition. If this parameter value is set to true, the boundary values (for min and max) are included in the range condition.
    **Constraints**:
    N/A
    **Range**:
    - true: The range boundary values are included.
    - false: The range boundary values are not included.
    
    **Default Value**:
    N/A
  --compare_conditions.[N].max
    optional    integer    body    **Definition**:
    Value for evaluating the maximum threshold (less-than condition).
    **Constraints**:
    N/A
    **Range**:
    [0, 2^63-1]
    **Default Value**:
    N/A
  --compare_conditions.[N].min
    optional    integer    body    **Definition**:
    Value for evaluating the minimum threshold (greater-than condition).
    **Constraints**:
    N/A
    **Range**:
    [0, 2^63-1]
    **Default Value**:
    N/A
  --compare_conditions.[N].name
    optional    string    body    **Definition**:
    Query field name. Currently, only specified numeric fields are supported.
    **Constraints**:
    N/A
    **Range**:
    - db_time: valid DB time.
    - cpu_time: CPU time.
    - data_io_time: I/O time.
    - execution_time: execution time in the executor.
    
    **Default Value**:
    N/A
  --compare_conditions.[N].value
    optional    integer    body    **Definition**:
    Value for evaluating the equality threshold (equal-to condition). The value parameter has the highest priority. If value is not left blank, the settings for min and max are ignored. If value is left blank, the min and max filtering conditions are enabled.
    **Constraints**:
    N/A
    **Range**:
    [0, 2^63-1]
    **Default Value**:
    N/A
  --component_id
    optional    string    body    **Definition**:
    Component ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --db_name
    optional    string    body    **Definition**:
    Database name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --is_slow_sql
    optional    boolean    body    **Definition**:
    Whether the SQL statement is slow.
    **Constraints**:
    N/A
    **Range**:
    - true：The SQL statement is slow.
    - false：The SQL statement is not slow.
    
    **Default Value**:
    N/A
  --limit
    optional    integer    body    **Definition**:
    Number of records returned by a query. For example, if this parameter is set to 10, a maximum of 10 records can be displayed.
    **Constraints**:
    N/A
    **Range**:
    [1, 1000]
    **Default Value**:
    10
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
  --node_id
    optional    string    body    **Definition**:
    Node ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --offset
    optional    integer    body    **Definition**:
    Index offset. The query starts from the next piece of data indexed by this parameter. For example, if this parameter is set to 0 and limit is set to 10, only the 1st to 10th records are displayed.
    **Constraints**:
    N/A
    **Range**:
    [0, 9223372036854774807]
    **Default Value**:
    0: The query starts from the first data record.
  --order
    optional    string    body    **Definition**:
    Sorting mode, which can be ascending or descending.
    **Constraints**:
    N/A
    **Range**:
    - DESC：descending order.
    - ASC：ascending order.
    
    **Default Value**:
    DESC
  --order_by
    optional    string    body    **Definition**:
    Sorting field.
    **Constraints**:
    N/A
    **Range**:
    - sql_id
    - sql_count
    - avg_db_time
    - avg_cpu_time
    - avg_execution_time
    - avg_data_io_time
    - start_time_stamp
    
    **Default Value**:
    sql_count
  --query
    optional    string    body    **Definition**:
    SQL text.
    **Constraints**:
    N/A
    **Range**:
    The value can contain 1 to 4,096 characters.
    **Default Value**:
    N/A
  --schema_name
    optional    string    body    **Definition**:
    Schema name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --sql_exec_id
    optional    string    body    **Definition**:
    Unique SQL statement ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --sql_id
    optional    string    body    **Definition**:
    Normalized SQL ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --trace_id
    optional    string    body    **Definition**:
    Link ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --transaction_id
    optional    string    body    **Definition**:
    Transaction ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --username
    optional    string    body    **Definition**:
    Username.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ListEnhanceFullSqlStatistics --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ListEnhanceFullSqlStatistics --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "application_name": "abc",
    "begin_time": "2025-01-01T16:01:10+0800",
    "client_addr": "192.168.0.10",
    "client_port": "8000",
    "compare_conditions": [
      {
        "enable_equal": true,
        "max": 0,
        "min": 0,
        "name": "query",
        "value": 0
      }
    ],
    "component_id": "dn_abc",
    "db_name": "postgres",
    "end_time": "2025-01-20T16:01:10+0800",
    "is_slow_sql": false,
    "limit": 10,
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
    "node_id": "9e4e46a450f348e3945872186622cbc2no14",
    "offset": 0,
    "order": "DESC",
    "order_by": "sql_count",
    "query": "select name $1 from table",
    "schema_name": "$user.public",
    "sql_exec_id": "1945836514000776938",
    "sql_id": "3801186389",
    "trace_id": "d3eef567-4be6-424c-860f-75684457bf72",
    "transaction_id": "0",
    "username": "root"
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
hcloud GaussDBforopenGauss ListEnhanceFullSqlStatistics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    **Definition**:
    Total number of full SQL statistics.
    **Range**:
    N/A
  statistics.[N].template
    string    **Definition**:
    SQL template. When the kernel GUC parameter track_stmt_parameter is disabled, the normalized SQL template content is displayed; when this parameter is enabled, a randomly selected SQL record is displayed, with the parameter list truncated.
    **Range**:
    N/A
  statistics.[N].sql_id
    string    **Definition**:
    Normalized SQL ID.
    **Range**:
    N/A
  statistics.[N].sql_count
    integer    **Definition**:
    Total number of SQL statements.
    **Range**:
    N/A
  statistics.[N].total_sql_time
    integer    **Definition**:
    Total SQL elapsed time (μs).
    **Range**:
    N/A
  statistics.[N].avg_sql_time
    integer    **Definition**:
    Average SQL elapsed time (μs).
    **Range**:
    N/A
  statistics.[N].total_db_time
    integer    **Definition**:
    Total valid DB time (μs).
    **Range**:
    N/A
  statistics.[N].total_cpu_time
    integer    **Definition**:
    Total CPU time (μs).
    **Range**:
    N/A
  statistics.[N].avg_parse_time
    integer    **Definition**:
    Average interpreter time (μs).
    **Range**:
    N/A
  statistics.[N].avg_plan_time
    integer    **Definition**:
    Average execution plan time (μs).
    **Range**:
    N/A
  statistics.[N].total_data_io_time
    integer    **Definition**:
    Total I/O time (μs).
    **Range**:
    N/A
  statistics.[N].avg_n_returned_rows
    integer    **Definition**:
    Average rows returned.
    **Range**:
    N/A
  statistics.[N].avg_n_tuples_fetched
    integer    **Definition**:
    Average rows scanned.
    **Range**:
    N/A
  statistics.[N].avg_db_time
    integer    **Definition**:
    Average valid DB time (μs).
    **Range**:
    N/A
  statistics.[N].avg_cpu_time
    integer    **Definition**:
    Average CPU time (μs).
    **Range**:
    N/A
  statistics.[N].avg_data_io_time
    integer    **Definition**:
    Average I/O time (μs).
    **Range**:
    N/A
  statistics.[N].avg_execution_time
    integer    **Definition**:
    Average execution time in the SQL executor (μs).
    **Range**:
    N/A
  statistics.[N].avg_n_blocks_hit
    integer    **Definition**:
    Average number of buffer block hits.
    **Range**:
    N/A
  statistics.[N].start_time_stamp
    integer    **Definition**:
    Start timestamp.
    **Range**:
    N/A
  statistics.[N].end_time_stamp
    integer    **Definition**:
    End timestamp.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "statistics": [],
  "total_count": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
