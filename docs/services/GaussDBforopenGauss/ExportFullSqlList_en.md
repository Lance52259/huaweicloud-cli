# ExportFullSqlList

This API is used to export full data of a single SQL statement. Enhanced condition-based filtering is supported. For example, multiple conditions can be combined for SQL text query (using the query field), and the db_time field can be used for filtering based on conditions such as greater than, less than, and range.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/list-full-sqls/export`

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
    The value must use the format yyyy-mm-ddThh:mm:ssZ and conform to the ISO 8601 UTC standard. T is the separator between the calendar and the hourly notation of time. Z indicates the time zone offset.
    The plus sign (+) in the time zone must be URL-encoded to %2B, and the minus sign (-) in the time zone does not need to be encoded.
    For example, in the Beijing time zone, the time zone offset is shown as +0800 and the value (2024-03-15T17:20:33+0800) of begin_time needs to be encoded as 2024-03-15T17:20:33%2B0800.
    **Range**:
    The time range from begin_time to end_time cannot exceed 30 days.
    **Default Value**:
    N/A
  --end_time
    required    string    body    **Definition**:
    Query end time.
    **Constraints**:
    The value must use the format yyyy-mm-ddThh:mm:ssZ and conform to the ISO 8601 UTC standard. T is the separator between the calendar and the hourly notation of time. Z indicates the time zone offset.
    The plus sign (+) in the time zone must be URL-encoded to %2B, and the minus sign (-) in the time zone does not need to be encoded.
    For example, in the Beijing time zone, the time zone offset is shown as +0800 and the value (2024-03-16T17:20:33+0800) of end_time needs to be encoded as 2024-03-16T17:20:33%2B0800.
    **Range**:
    The time range from begin_time to end_time cannot exceed 30 days.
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
    Maximum number of records returned by a query. For example, if this parameter is set to 10, a maximum of 10 records can be displayed.
    **Constraints**:
    For version 25.5.0.1 and later in Huawei Cloud environments, this parameter is deprecated and do not need to be set. A system parameter is used to control the maximum number of records that can be returned. The default value is 200.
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
    - begin_time：start time.
    
    **Default Value**:
    begin_time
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

Run `hcloud GaussDBforopenGauss ExportFullSqlList --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ExportFullSqlList --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "begin_time": "2025-01-01T16:01:10+0800",
    "client_addr": "192.168.0.10",
    "client_port": "8890",
    "compare_conditions": [
      {
        "enable_equal": true,
        "max": 0,
        "min": 0,
        "name": "query",
        "value": 0
      }
    ],
    "db_name": "postgres",
    "end_time": "2025-01-20T16:01:10+0800",
    "is_slow_sql": true,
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
    "node_id": "b470c6297bb24c258e3eccf8dcaaa3f0no14",
    "order": "DESC",
    "order_by": "begin_time",
    "query": "select * from gaussdb",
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
hcloud GaussDBforopenGauss ExportFullSqlList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    **Definition**:
    Total number of records.
    **Range**:
    N/A
  full_sqls.[N].id
    string    **Definition**:
    Unique key ID of a SQL statement record.
    **Range**:
    N/A
  full_sqls.[N].instance_id
    string    **Definition**:
    Instance ID.
    **Range**:
    N/A
  full_sqls.[N].node_id
    string    **Definition**:
    Node ID.
    **Range**:
    N/A
  full_sqls.[N].component_id
    string    **Definition**:
    Component ID.
    **Range**:
    N/A
  full_sqls.[N].db_name
    string    **Definition**:
    Database name.
    **Range**:
    N/A
  full_sqls.[N].schema_name
    string    **Definition**:
    Schema name.
    **Range**:
    N/A
  full_sqls.[N].username
    string    **Definition**:
    Username.
    **Range**:
    N/A
  full_sqls.[N].application_name
    string    **Definition**:
    Name of the application that sends a request.
    **Range**:
    N/A
  full_sqls.[N].client_addr
    string    **Definition**:
    IP address of the client that initiated the request.
    **Range**:
    N/A
  full_sqls.[N].client_port
    string    **Definition**:
    Port number of the client that initiated the request.
    **Range**:
    N/A
  full_sqls.[N].sql_id
    string    **Definition**:
    Normalized SQL ID, which corresponds to the kernel parameter
    **Range**:
    N/A
  full_sqls.[N].sql_exec_id
    string    **Definition**:
    Unique SQL ID, which corresponds to the kernel parameter debug_query_id.
    **Range**:
    N/A
  full_sqls.[N].transaction_id
    string    **Definition**:
    Transaction ID, which corresponds to the kernel parameter debug_query_id.
    **Range**:
    N/A
  full_sqls.[N].trace_id
    string    **Definition**:
    Link ID.
    **Range**:
    N/A
  full_sqls.[N].query
    string    **Definition**:
    Normalized SQL statement.
    **Range**:
    N/A
  full_sqls.[N].sql
    string    **Definition**:
    Original SQL text after parsing.
    **Range**:
    When track_stmt_parameter is enabled, variables in the collected SQL text are replaced with their actual values, so you can see the original SQL statement. However, for SQL text collected when track_stmt_parameter is disabled, the original values of the variables cannot be retrieved, and no content will be displayed here.
  full_sqls.[N].begin_time
    string    **Definition**:
    Start time in the yyyy-mm-ddThh:mm:ss.SSSSSZ format.
    **Range**:
    N/A
  full_sqls.[N].end_time
    string    **Definition**:
    End time in the yyyy-mm-ddThh:mm:ss.SSSSSZ format.
    **Range**:
    N/A
  full_sqls.[N].all_time
    integer    **Definition**:
    Total execution time (unit: μs).
    **Range**:
    N/A
  full_sqls.[N].db_time
    integer    **Definition**:
    Valid DB time (unit: μs).
    **Range**:
    N/A
  full_sqls.[N].cpu_time
    integer    **Definition**:
    CPU time (unit: μs).
    **Range**:
    N/A
  full_sqls.[N].data_io_time
    integer    **Definition**:
    I/O time (unit: μs).
    **Range**:
    N/A
  full_sqls.[N].execution_time
    integer    **Definition**:
    Execution time in the executor (unit: μs).
    **Range**:
    N/A
  full_sqls.[N].scan_lines
    integer    **Definition**:
    Scanned rows.
    **Range**:
    N/A
  full_sqls.[N].insert_rows
    integer    **Definition**:
    Number of rows inserted.
    **Range**:
    N/A
  full_sqls.[N].update_rows
    integer    **Definition**:
    Number of rows updated.
    **Range**:
    N/A
  full_sqls.[N].delete_rows
    integer    **Definition**:
    Number of rows deleted.
    **Range**:
    N/A
  full_sqls.[N].is_slow_sql
    boolean    **Definition**:
    Whether the SQL statement is slow.
    **Range**:
    N/A
  full_sqls.[N].start_timestamp
    integer    **Definition**:
    Start time of SQL statement execution. The value is a 13-digit standard timestamp, for example, 1754647168354.
    **Range**:
    N/A
  full_sqls.[N].finish_timestamp
    integer    **Definition**:
    End time of SQL statement execution. The value is a 13-digit standard timestamp, for example, 1754647168355.
    **Range**:
    N/A
  full_sqls.[N].hit_rate
    number    **Definition**:
    SQL hit ratio.
    This parameter is about to be brought offline. Do not use it.
    **Range**:
    N/A
  limit_count
    integer    **Definition**:
    Maximum number of records returned by a query. This parameter is used for frontend interaction control.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "full_sqls": [
    {
      "all_time": 100,
      "application_name": "gsql",
      "begin_time": "2022-05-09T16:01:10.000000+0800",
      "client_addr": "192.168.0.10",
      "client_port": "54321",
      "component_id": "component-abcde",
      "cpu_time": 100,
      "data_io_time": 100,
      "db_name": "postgres",
      "db_time": 100,
      "delete_rows": 10,
      "end_time": "2022-05-09T16:01:10.000000+0800",
      "execution_time": 100,
      "finish_timestamp": 1754647168355,
      "hit_rate": 0.95,
      "id": "291e7e91-f920-4269-94c7-f9d7237c5f05",
      "insert_rows": 100,
      "instance_id": "instance-12345",
      "is_slow_sql": true,
      "node_id": "node-67890",
      "query": "SELECT * FROM user WHERE id = ?",
      "scan_lines": 1000,
      "schema_name": "$user.public",
      "sql": "SELECT * FROM user WHERE id = 123",
      "sql_exec_id": "3929508612",
      "sql_id": "3929508612",
      "start_timestamp": 1754647168354,
      "trace_id": "d3eef567-4be6-424c-860f-75684457bf72",
      "transaction_id": "3929508612",
      "update_rows": 50,
      "username": "root"
    }
  ],
  "limit_count": 0,
  "total_count": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
