# DeleteGaussMySqlBackup

This API is used to delete a manual backup.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `DELETE /v3/{{project_id}}/backups/{{backup_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --backup_id
    required    string    path    Backup file ID.
    
    To obtain the value, see [Querying Full Backups] (https://support.huaweicloud.com/intl/en-us/api-taurusdb/ShowGaussMySqlBackupList.html).
```

## Examples

```bash
hcloud GaussDB DeleteGaussMySqlBackup --cli-profile=profileName --project_id=value --backup_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  backup_id
    string    Backup ID.
  backup_name
    string    Backup name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "backup_id": "b1182ccdda034f2b9535f3dca5c47e71br07",
  "backup_name": "backup-f3c1"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
