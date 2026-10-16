# RestoreBackup

This API is used to restore backup data.

- Service: CBR (CBR)
- API Version: v1
- Request: `POST /v3/{{project_id}}/backups/{{backup_id}}/restore`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --backup_id
    required    string    path    Backup ID
  --restore.details.destination_path
    optional    string    body    目的路径
  --restore.mappings.[N].backup_id
    optional    string    body    Disk backup ID
  --restore.mappings.[N].volume_id
    optional    string    body    ID of the disk to which data is restored
  --restore.power_on
    optional    boolean    body    Whether the server is powered on after restoration. By default it is powered on after restoration.
  --restore.resource_id
    optional    string    body    ID of the resource to be restored
  --restore.server_id
    optional    string    body    ID of the target VM to be restored. This parameter is mandatory for VM restoration.
  --restore.volume_id
    optional    string    body    ID of the target disk to be restored. This parameter is mandatory for disk restoration.
```

## Examples

1. Run `hcloud CBR RestoreBackup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CBR RestoreBackup --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "restore": {
      "details": {
        "destination_path": "value"
      },
      "mappings": [
        {
          "backup_id": "value",
          "volume_id": "value"
        }
      ],
      "power_on": true,
      "resource_id": "value",
      "server_id": "value",
      "volume_id": "value"
    }
  },
  "path": {
    "backup_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CBR RestoreBackup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
