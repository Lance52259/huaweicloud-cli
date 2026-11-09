# ShowExecutionPlan

Get execution plan

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/connections/{{connection_id}}/get-plan`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connection_id
    required    string    path    Connection ID
  --curpage
    required    integer    body    Page number
  --database_name
    required    string    body    Database name
  --perpage
    required    integer    body    Number of records per page
  --sql_script
    required    string    body    SQL script
  --ignore_limit
    optional    boolean    body    Whether to ignore the restrictions
  --node_id
    optional    string    body    Instance Node ID, unique identifier of the instance node
  --node_type
    optional    string    body    Node type
  --schema_name
    optional    string    body    schema name
  --use_default_search_path
    optional    boolean    body    Whether to use the default search path
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ShowExecutionPlan --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ShowExecutionPlan --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "curpage": 1,
    "database_name": "test_db",
    "ignore_limit": false,
    "node_id": "node-123",
    "node_type": "master",
    "perpage": 10,
    "schema_name": "public",
    "sql_script": "SELECT * FROM users",
    "use_default_search_path": true
  },
  "path": {
    "connection_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ShowExecutionPlan --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  column_values.[N]
    array<object>    column values
  metadata.[N].auto_increment
    boolean    is auto increment
  metadata.[N].data_type
    string    Data type
  metadata.[N].db_name
    string    Database name
  metadata.[N].label
    string    label
  metadata.[N].name
    string    name
  metadata.[N].real_name
    string    real name
  metadata.[N].size
    integer    size
  metadata.[N].table_name
    string    Table name
  metadata.[N].schema_name
    string    schema name
  metadata.[N].readonly
    boolean    is readonly
  metadata.[N].is_binary
    boolean    is binary
  metadata.[N].int_data_type
    integer    Data type
  result_type
    string    Result set type
  rows
    integer    Row count
  time_delay
    integer    Execution time
  can_edit
    boolean    Whether result set is editable
  can_export
    boolean    Whether result set is exportable
  edit_db_name
    string    Edit database name
  edit_table
    string    Edit Table name
  edit_primary_keys.[N]
    array<string>    Primary key Information
  cannot_edit_reason
    integer    Reason for unable to edit
  extend_datas.[N]
    array<object>    Extra Information
  data_sum
    integer    Total data size
  big_table
    boolean    Whether large table
  warning.[N]
    array<string>    Execution command warning Information
  sql
    string    SQL statement to execute
  explain_sql
    boolean    Whether execution plan statement
  page_state
    string    Page Status
  exceed_data
    boolean    Whether the query result exceeds the specified size
  execute_status
    string    Execution status
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
