# CreateManualBackup

This API is used to create a manual backup.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `POST /v3/{{project_id}}/backups`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --instance_id
    required    string    body    Instance ID.
  --name
    required    string    body    Backup name. It can contain 4 to 64 characters and starts with a letter. It is case-sensitive and can only contain letters, digits, hyphens (-), and underscores (_).
  --description
    optional    string    body    Backup description. It contains up to 256 characters and cannot contain the following special characters: >!<"&'=
```

## Examples

1. Run `hcloud GaussDBforopenGauss CreateManualBackup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss CreateManualBackup --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "description": "value",
    "instance_id": "value",
    "name": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss CreateManualBackup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  backup.id
    string    Backup ID.
  backup.name
    string    Backup name.
  backup.description
    string    Backup description.
  backup.begin_time
    string    Backup start time in the "yyyy-mm-ddThh:mm:ssZ" format.
    
    **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as **+0800**.
  backup.status
    string    Backup status. Value:
    
    **BUILDING**: Backup in progress.
    **COMPLETED**: Backup completed.
    **FAILED**: Backup failed.
    **DELETING**: Backup being deleted.
  backup.type
    string    Backup type. Value:
    **manual**: manual full backup.
  backup.instance_id
    string    Instance ID.
  job_id
    string    Task ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "backup": {
    "begin_time": "2016-09-12T01:17:05",
    "databases": [
      {
        "name": "db1"
      }
    ],
    "description": "This is a description",
    "id": "2f4ddb93-b901-4b08-93d8-1d2e472f30fe",
    "instance_id": "d8e6ca5a624745bcb546a227aa3ae1cfin04",
    "name": "backupDemo",
    "status": "BUILDING",
    "type": "manual"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
