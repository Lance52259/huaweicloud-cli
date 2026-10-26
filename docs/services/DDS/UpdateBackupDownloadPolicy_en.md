# UpdateBackupDownloadPolicy

Update Backup Download Policy

- Service: DDS (DDS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/backups/download-policy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --action
    required    string    body    Backup download switch. 'open' indicates turning on the backup download switch, allowing external network downloads. 'close' indicates turning off the backup download switch, disallowing external network downloads.
  --id
    required    string    body    Backup download policy ID.
```

## Examples

```bash
hcloud DDS UpdateBackupDownloadPolicy --cli-profile=profileName --project_id=value --action=value --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
