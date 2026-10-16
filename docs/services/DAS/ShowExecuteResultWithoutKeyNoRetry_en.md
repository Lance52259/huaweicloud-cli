# ShowExecuteResultWithoutKeyNoRetry

Query SQL execution result (POST)

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/connections/{{connection_id}}/get-execute-result-without-key`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connection_id
    required    string    path    Connection ID
  --execute_id
    required    string    body    SQLExecution ID
```

## Examples

```bash
hcloud DAS ShowExecuteResultWithoutKeyNoRetry --cli-profile=profileName --project_id=value --connection_id=value --execute_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
