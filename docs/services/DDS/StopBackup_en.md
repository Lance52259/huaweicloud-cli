# StopBackup

Stopping the backup function in case of emergency

- Service: DDS (DDS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/backups/{{backup_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --backup_id
    required    string    path    Specifies the backup ID.
  --action
    required    string    body    Operation. stop indicates that the operation is stopped.
```

## Examples

```bash
hcloud DDS StopBackup --cli-profile=profileName --project_id=value --backup_id=value --action=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 202) fields:

```text
  job_id
    string    ID of the workflow for stopping backup.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "ffee4524-6d4f-43ba-9d1d-4161251314f7"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
