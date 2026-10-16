# CreateRestoreTables

This API is used to restore tables to a specified point in time.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/backups/restore/tables`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type. The default value is **en-us**.
    **Range**
    - en-us
    - zh-cn
  --instance_id
    required    string    path    Instance ID, which is compliant with the UUID format.
  --restore_tables.[N].database
    required    string    body    Database name.
  --restore_tables.[N].tables.[N].new_name
    required    string    body    Table name after the restoration.
  --restore_tables.[N].tables.[N].old_name
    required    string    body    Table name before the restoration.
  --restore_time
    required    string    body    Backup time, in timestamp format.
  --last_table_info
    optional    string    body    Whether data is restored to the most recent table. Default value: **false**
    - **true**: most recent table
    - **false**: time-specific table
```

## Examples

1. Run `hcloud GaussDB CreateRestoreTables --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB CreateRestoreTables --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "last_table_info": "value",
    "restore_tables": [
      {
        "database": "value",
        "tables": [
          {
            "new_name": "value",
            "old_name": "value"
          }
        ]
      }
    ],
    "restore_time": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB CreateRestoreTables --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Task ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "9c77973c-9332-4fbe-bb4d-b76760dbc9b2"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
