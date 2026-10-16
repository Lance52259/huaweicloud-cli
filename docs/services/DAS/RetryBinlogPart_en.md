# RetryBinlogPart

retry binlog parsing task part

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/connections/{{connection_id}}/binlog-parse/retry-part`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connection_id
    required    string    path    Connection ID
  --task_id
    required    integer    body    Binlog parsingTask ID
  --column_list.[N].character_set_name
    optional    string    body    character set name
  --column_list.[N].column_name
    optional    string    body    column name
  --column_list.[N].data_type
    optional    string    body    data type
  --column_list.[N].primary_key
    optional    boolean    body    whether is primary key
  --db_name
    optional    string    body    Database name
  --error_id.[N]
    optional    array<string>    body    binlog parsing error ID
  --table_name
    optional    string    body    database table name
```

## Examples

1. Run `hcloud DAS RetryBinlogPart --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS RetryBinlogPart --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "column_list": [
      {
        "character_set_name": "value",
        "column_name": "value",
        "data_type": "value",
        "primary_key": true
      }
    ],
    "db_name": "value",
    "error_id": [
      {}
    ],
    "table_name": "value",
    "task_id": 1
  },
  "path": {
    "connection_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS RetryBinlogPart --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  success
    boolean    whether operation is successful
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "success": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
