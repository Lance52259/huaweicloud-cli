# RestoreTable

This API is used to restore a table.

- Service: DWS (DWS)
- API Version: v2
- Request: `POST /v1/{{project_id}}/snapshots/{{snapshot_id}}/table-restore`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --snapshot_id
    required    string    path    Snapshot ID
  --case_sensitive
    required    boolean    body    Indicates whether the name is case sensitive.
  --database
    required    string    body    Database name
  --restore_table_list.[N].schema_name
    required    string    body    Schema name
  --restore_table_list.[N].table_name
    required    string    body    Table name
  --target_table_list.[N].schema_name
    required    string    body    Schema name
  --target_table_list.[N].table_name
    required    string    body    Table name
```

## Examples

1. Run `hcloud DWS RestoreTable --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DWS RestoreTable --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "case_sensitive": true,
    "database": "value",
    "restore_table_list": [
      {
        "schema_name": "value",
        "table_name": "value"
      }
    ],
    "target_table_list": [
      {
        "schema_name": "value",
        "table_name": "value"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "snapshot_id": "value"
  }
}
```

```bash
hcloud DWS RestoreTable --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Job ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "2c9081c0894918c301894e503ef21b68"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
