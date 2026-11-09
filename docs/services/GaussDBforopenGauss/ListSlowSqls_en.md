# ListSlowSqls

This API is used to query slow SQL statements based on node information.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/slow-sql-list`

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
    required    integer    body    **Definition**
    End date.
    **Constraints**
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
    The value cannot be left blank.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --start_time
    required    integer    body    **Definition**
    Start date.
    **Constraints**
    The value is a 13-digit UNIX timestamp, in milliseconds. The time zone is UTC.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --threshold
    required    integer    body    **Definition**:
    Slow SQL threshold, in seconds.
    **Constraints**:
    N/A
    **Range**:
    1–99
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
    ID of a slow SQL statement. You can filter slow SQL statements by SQL ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ListSlowSqls --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ListSlowSqls --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "end_time": 1699241325310,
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
    "sql_id": "",
    "start_time": 1699195882188,
    "threshold": 1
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
hcloud GaussDBforopenGauss ListSlowSqls --cli-profile=profileName --cli-jsonInput=request.json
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
  slow_sql_infos.[N].db_name
    string    **Definition**:
    Database name.
    **Range**:
    N/A
  slow_sql_infos.[N].schema_name
    string    **Definition**:
    Schema name.
    **Range**:
    N/A
  slow_sql_infos.[N].sql
    string    **Definition**:
    Complete SQL statement after variable replacement. If sql_text does not contain variable values, sql returns an empty string.
    **Range**:
    N/A
  slow_sql_infos.[N].sql_id
    string    **Definition**:
    SQL ID.
    **Range**:
    N/A
  slow_sql_infos.[N].user_name
    string    **Definition**:
    Username.
    **Range**:
    N/A
  slow_sql_infos.[N].sql_text
    string    **Definition**:
    SQL template.
    **Range**:
    N/A
  slow_sql_infos.[N].query_plan
    string    **Definition**:
    Execution plan.
    **Range**:
    N/A
  slow_sql_infos.[N].calls
    integer    **Definition**:
    Number of executions.
    **Range**:
    N/A
  slow_sql_infos.[N].avg_exec_time
    string    **Definition**:
    Average execution duration of slow SQL statements, in seconds.
    **Range**:
    N/A
  slow_sql_infos.[N].avg_cpu_time
    string    **Definition**:
    CPU time, in seconds.
    **Range**:
    N/A
  slow_sql_infos.[N].avg_io_time
    string    **Definition**:
    I/O time, in seconds.
    **Range**:
    N/A
  slow_sql_infos.[N].avg_returned_rows
    integer    **Definition**:
    Returned rows.
    **Range**:
    N/A
  slow_sql_infos.[N].avg_fetched_rows
    integer    **Definition**:
    Fetched rows.
    **Range**:
    N/A
  slow_sql_infos.[N].buffer_hit_ratio
    string    **Definition**:
    Buffer hit rate.
    **Range**:
    N/A
  slow_sql_infos.[N].sql_hit_ratio
    string    **Definition**:
    SQL hit ratio.
    **Range**:
    N/A
  slow_sql_infos.[N].node_id
    string    **Definition**:
    Node ID.
    **Range**:
    N/A
  slow_sql_infos.[N].node_name
    string    **Definition**:
    Node name.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "slow_sql_infos": [
    {
      "avg_cpu_time": "3017359.00",
      "avg_exec_time": "3159677.00",
      "avg_fetched_rows": 332,
      "avg_io_time": "161530.00",
      "avg_returned_rows": 0,
      "buffer_hit_ratio": "1.00",
      "calls": 1,
      "node_id": "d1cdb79a8da24a3c910e6b58062c4668no14",
      "node_name": "gauss-4817-huangzexin_root_0",
      "query_plan": "",
      "sql_id": "2647352484",
      "sql_text": "alter table bmsql_stock add constraint bmsql_stock_pkeyprimary key (s_w_id, s_i_id)",
      "user_name": "tpcc_user"
    }
  ],
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
