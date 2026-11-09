# SearchBinlogParse

View binlog parsing details

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/connections/{{connection_id}}/binlog-parse/search`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS SearchBinlogParse --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS SearchBinlogParse --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "column_list": [
      {
        "column_name": "user_id",
        "column_value": "12345"
      }
    ],
    "cur_page": 1,
    "db_name": "test_db",
    "end_time": 1641081599000,
    "per_page": 10,
    "start_time": 1640995200000,
    "table_name": "test_table",
    "task_id": 12345,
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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS SearchBinlogParse --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
