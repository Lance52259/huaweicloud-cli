# ExportBinlog

export binlog parsing result to OBS bucket

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/connections/{{connection_id}}/binlog-parse/export`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connection_id
    required    string    path    Connection ID
  --bucket_name
    required    string    body    OBS bucket name
  --task_id
    required    integer    body    Binlog parsingTask ID
  --info.column_list.[N].column_name
    optional    string    body    column name
  --info.column_list.[N].column_value
    optional    string    body    column value
  --info.db_names.[N]
    optional    array<string>    body    database name list
  --info.end_time
    optional    integer    body    End time
  --info.file_names.[N]
    optional    array<string>    body    file name list
  --info.parse_double_insert
    optional    boolean    body    whether to export UPDATE statement as two INSERT statements
  --info.start_time
    optional    integer    body    Start time
  --info.tb_names.[N]
    optional    array<string>    body    table name list
  --info.type_list.[N]
    optional    array<string>    body    SQL type list (insert, update, delete, ddl)
```

## Examples

1. Run `hcloud DAS ExportBinlog --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ExportBinlog --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "bucket_name": "value",
    "info": {
      "column_list": [
        {
          "column_name": "value",
          "column_value": "value"
        }
      ],
      "db_names": [
        {}
      ],
      "end_time": 1,
      "file_names": [
        {}
      ],
      "parse_double_insert": true,
      "start_time": 1,
      "tb_names": [
        {}
      ],
      "type_list": [
        {}
      ]
    },
    "task_id": 1
  },
  "path": {
    "connection_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS ExportBinlog --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
