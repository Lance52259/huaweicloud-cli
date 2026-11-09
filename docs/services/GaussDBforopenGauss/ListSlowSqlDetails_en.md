# ListSlowSqlDetails

This API is used to query details of a SQL statement based on the normalized SQL ID.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/slow-sql-detail`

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
    End date.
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
    Node ID.
    **Constraints**:
    N/A
  --sql_id
    required    string    body    **Definition**:
    ID of the slow SQL statement.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --start_time
    required    integer    body    **Definition**:
    Start date.
    **Constraints**:
    The value is a 13-digit UNIX timestamp, in milliseconds. The time zone is UTC.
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
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ListSlowSqlDetails --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ListSlowSqlDetails --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "end_time": "1619452000",
    "instance_id": "this is a demo",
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
    "sql_id": 1231241,
    "start_time": "1619452000"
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
hcloud GaussDBforopenGauss ListSlowSqlDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    **Definition**:
    Total number of slow SQL statements.
    **Range**:
    N/A
  slow_sql_details.[N].db_name
    string    **Definition**:
    Database name.
    **Range**:
    N/A
  slow_sql_details.[N].schema_name
    string    **Definition**:
    Schema name.
    **Range**:
    N/A
  slow_sql_details.[N].sql
    string    **Definition**:
    Complete SQL statement after variable replacement. If sql_text does not contain variable values, sql returns an empty string.
    **Range**:
    N/A
  slow_sql_details.[N].sql_id
    string    **Definition**:
    SQL ID.
    **Range**:
    N/A
  slow_sql_details.[N].user_name
    string    **Definition**:
    Username.
    **Range**:
    N/A
  slow_sql_details.[N].client_ip
    string    **Definition**:
    IP address of the client.
    **Range**:
    N/A
  slow_sql_details.[N].client_port
    string    **Definition**:
    Port of the client.
    **Range**:
    N/A
  slow_sql_details.[N].node_id
    string    **Definition**:
    Node ID.
    **Range**:
    N/A
  slow_sql_details.[N].node_name
    string    **Definition**:
    Node name.
    **Range**:
    N/A
  slow_sql_details.[N].sql_text
    string    **Definition**:
    SQL template.
    **Range**:
    N/A
  slow_sql_details.[N].query_plan
    string    **Definition**:
    Execution plan.
    **Range**:
    N/A
  slow_sql_details.[N].start_time
    string    **Definition**:
    Start time in the format of yyyy-mm-ddThh:mm:ss+0000 (UTC time).
    **Range**:
    N/A
  slow_sql_details.[N].finish_time
    string    **Definition**:
    End time in the format of yyyy-mm-ddThh:mm:ss+0000 (UTC time).
    **Range**:
    N/A
  slow_sql_details.[N].returned_rows
    integer    **Definition**:
    Returned rows.
    **Range**:
    N/A
  slow_sql_details.[N].fetched_rows
    integer    **Definition**:
    Fetched rows.
    **Range**:
    N/A
  slow_sql_details.[N].fetched_pages
    integer    **Definition**:
    Fetched pages.
    **Range**:
    N/A
  slow_sql_details.[N].hit_pages
    integer    **Definition**:
    Hit pages.
    **Range**:
    N/A
  slow_sql_details.[N].total_time
    string    **Definition**:
    Total time, in microseconds.
    **Range**:
    N/A
  slow_sql_details.[N].cpu_time
    string    **Definition**:
    CPU time, in microseconds.
    **Range**:
    N/A
  slow_sql_details.[N].plan_time
    string    **Definition**:
    Plan time, in microseconds.
    **Range**:
    N/A
  slow_sql_details.[N].io_time
    string    **Definition**:
    I/O time, in microseconds.
    **Range**:
    N/A
  slow_sql_details.[N].lock_count
    integer    **Definition**:
    Number of locks.
    **Range**:
    N/A
  slow_sql_details.[N].lock_time
    string    **Definition**:
    Lock time, in microseconds.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "slow_sql_details": [
    {
      "client_ip": "192.168.0.1",
      "client_port": "5432",
      "cpu_time": "500000",
      "fetched_pages": 50,
      "fetched_rows": 5000,
      "finish_time": "2024-03-26T11:23:51+0000",
      "hit_pages": 25,
      "io_time": "400000",
      "lock_count": 1,
      "lock_time": "1000",
      "node_id": "88391813e1cb4e93899b210e880fdb1bno20",
      "node_name": "Node1",
      "plan_time": "100000",
      "query_plan": "Seq Scan on large_table ...",
      "returned_rows": 1000,
      "sql_id": "12345",
      "sql_text": "SELECT * FROM large_table WHERE column1 = 'value';",
      "start_time": "2024-03-26T11:23:47+0000",
      "total_time": "1000000",
      "user_name": "john_doe"
    }
  ],
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
