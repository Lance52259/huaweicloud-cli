# ListBackupDownloadPolicy

Query Backup Download Policy

- Service: DDS (DDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/backups/download-policy`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud DDS ListBackupDownloadPolicy --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Backup download policy ID.
  action
    string    Backup download switch. 'open' indicates turning on the backup download switch, allowing external network downloads. 'close' indicates turning off the backup download switch, disallowing external network downloads.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "action": "open",
  "id": "43e4feaab48f11e89039fa163ebaa7e4br02"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
