# RenewDataProfile

RenewDataProfile

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v3/{{project_id}}/asset/profile/columns`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    DataArts Studio workspace ID
  --auto_stop
    optional    boolean    body    is auto stop
  --cancel
    optional    boolean    body    is cancel
  --column_names.[N].column_name
    optional    string    body    column name
  --column_names.[N].description
    optional    string    body    column description
  --column_names.[N].is_partition_column
    optional    boolean    body    is partition column
  --column_names.[N].type
    optional    string    body    column type
  --database_name
    optional    string    body    database name
  --db_type
    optional    string    body    data source type
  --dw_id
    optional    string    body    connection id
  --fields_name.[N]
    optional    array<string>    body    fields name
  --job_id
    optional    string    body    job id
  --obsconfig.column_map
    optional    object    body    column map
  --obsconfig.comment
    optional    string    body    comment
  --obsconfig.data_type
    optional    string    body    data type
  --obsconfig.date_format
    optional    string    body    date format
  --obsconfig.delimiter
    optional    string    body    delimiter
  --obsconfig.escape
    optional    string    body    escape
  --obsconfig.header
    optional    boolean    body    header
  --obsconfig.join_table
    optional    string    body    join table
  --obsconfig.null_value
    optional    string    body    null value
  --obsconfig.parse_mode
    optional    string    body    parse mode
  --obsconfig.path
    optional    string    body    path
  --obsconfig.quote
    optional    string    body    quote
  --obsconfig.timestamp_format
    optional    string    body    timestamp format
  --queue
    optional    string    body    queue
  --sample
    optional    string    body    data sampling method
  --table_id
    optional    string    body    table id
  --table_name
    optional    string    body    table name
  --time_profile
    optional    boolean    body    time profile
  --unique
    optional    boolean    body    is unique
```

## Examples

1. Run `hcloud DataArtsStudio RenewDataProfile --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio RenewDataProfile --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "auto_stop": true,
    "cancel": true,
    "column_names": [
      {
        "column_name": "value",
        "description": "value",
        "is_partition_column": true,
        "type": "value"
      }
    ],
    "database_name": "value",
    "db_type": "value",
    "dw_id": "value",
    "fields_name": [
      {}
    ],
    "job_id": "value",
    "obsconfig": {
      "column_map": "value",
      "comment": "value",
      "data_type": "value",
      "date_format": "value",
      "delimiter": "value",
      "escape": "value",
      "header": true,
      "join_table": "value",
      "null_value": "value",
      "parse_mode": "value",
      "path": "value",
      "quote": "value",
      "timestamp_format": "value"
    },
    "queue": "value",
    "sample": "value",
    "table_id": "value",
    "table_name": "value",
    "time_profile": true,
    "unique": true
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio RenewDataProfile --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
