# RestoreOldInstance

This API is used to restore a backup to the original DB instance or an existing DB instance.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/restore`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --source_instance_id
    required    string    body    Source instance ID.
  --target_instance_id
    required    string    body    Target instance ID.
  --type
    required    string    body    Restoration mode. Value:
    - **backup**: restoration from backups. In this mode, **backup_id** is mandatory when **type** is optional.
    - **timestamp**: point-in-time restoration. In this mode, **restore_time** is mandatory when **type** is mandatory.
  --backup_id
    optional    string    body    ID of the backup to be restored. This parameter must be specified when the backup file is used for restoration.
  --restore_time
    optional    integer    body    Time point of data restoration in the UNIX timestamp format. The unit is millisecond and the time zone is UTC.
```

## Examples

1. Run `hcloud GaussDB RestoreOldInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB RestoreOldInstance --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "backup_id": "value",
    "restore_time": 1,
    "source_instance_id": "value",
    "target_instance_id": "value",
    "type": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB RestoreOldInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Indicates the workflow ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "dff1d289-4d03-4942-8b9f-463ea07c000d"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
