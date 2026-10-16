# ImportBackup

This API is used to synchronize on-premises VMware backups.

- Service: CBR (CBR)
- API Version: v1
- Request: `POST /v3/{{project_id}}/backups/sync`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --sync.[N].backup_id
    required    string    body    Backup ID
  --sync.[N].backup_name
    required    string    body    Backup name
  --sync.[N].bucket_name
    required    string    body    Bucket name
  --sync.[N].created_at
    required    integer    body    Backup time, in seconds. For example, **1548898428**.
  --sync.[N].image_path
    required    string    body    Path to the backup chain on the storage unit
  --sync.[N].resource_id
    required    string    body    ID of the object to be backed up
  --sync.[N].resource_name
    required    string    body    Backup object name
  --sync.[N].resource_type
    required    string    body    Resource type of the backup object
```

## Examples

1. Run `hcloud CBR ImportBackup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CBR ImportBackup --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "sync": [
      {
        "backup_id": "value",
        "backup_name": "value",
        "bucket_name": "value",
        "created_at": 1,
        "image_path": "value",
        "resource_id": "value",
        "resource_name": "value",
        "resource_type": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CBR ImportBackup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  sync.[N].backup_id
    string    Backup ID
  sync.[N].operation_log_id
    string    Import task ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "sync": [
    {
      "backup_id": "1f9e6b47-7655-4a19-b563-21b4ef023025",
      "operation_log_id": "154f0a9d-ba53-4e91-a3e2-a918710a9e0d"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
