# SearchBinlogParse

View binlog parsing details

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/connections/{{connection_id}}/binlog-parse/search`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connection_id
    required    string    path    Connection ID
  --cur_page
    required    integer    body    Page number
  --per_page
    required    integer    body    Number of records per page
  --task_id
    required    integer    body    Parsing task ID
  --column_list.[N].column_name
    optional    string    body    column name
  --column_list.[N].column_value
    optional    string    body    column value
  --db_name
    optional    string    body    Database name
  --end_time
    optional    integer    body    End time (Unix timestamp), in milliseconds
  --start_time
    optional    integer    body    Start time (Unix timestamp), in milliseconds
  --table_name
    optional    string    body    Table name
  --type_list.[N]
    optional    array<string>    body    SQL type list
```

## Examples

1. Run `hcloud DAS SearchBinlogParse --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS SearchBinlogParse --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "column_list": [
      {
        "column_name": "value",
        "column_value": "value"
      }
    ],
    "cur_page": 1,
    "db_name": "value",
    "end_time": 1,
    "per_page": 1,
    "start_time": 1,
    "table_name": "value",
    "task_id": 1,
    "type_list": [
      {}
    ]
  },
  "path": {
    "connection_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS SearchBinlogParse --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total count
  event_list.[N].event_id
    integer    Event ID
  event_list.[N].file_name
    string    File name
  event_list.[N].position
    integer    Parsing Location
  event_list.[N].timestamp
    integer    Event occurrence time, in milliseconds
  event_list.[N].db_name
    string    Changed database name
  event_list.[N].table_name
    string    Changed table name
  event_list.[N].sql_type
    string    Changed SQL type
  event_list.[N].sql_statement
    string    Changed SQL statement
  event_list.[N].column_names.[N]
    array<string>    List of changed column names
  event_list.[N].primary_keys.[N]
    array<string>    List of changed primary keys
  event_list.[N].affect_rows
    integer    Number of rows affected by the change
  event_list.[N].row_pairs.[N].before_row
    object    Row data before change
  event_list.[N].row_pairs.[N].after_row
    object    Row data after change
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
