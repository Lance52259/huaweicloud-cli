# ShowBackupDownloadLink

This API is used to obtain the link for downloading a backup file.

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/backup-files`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --backup_id
    required    string    query    Backup ID
```

## Examples

```bash
hcloud RDS ShowBackupDownloadLink --cli-profile=profileName --project_id=value --backup_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "bucket": "rdsbucket.bucketname",
  "files": [
    {
      "database_name": "rdsbucket",
      "download_link": "https://obs.domainname.com/rdsbucket.username.1/xxxxxx",
      "link_expired_time": "2018-08-016T10:15:14+0800",
      "name": "c0c9f155c7b7423a9d30f0175998b63bbr01.xxx",
      "size": 2803
    }
  ]
}
```
### Error response example (HTTP default)

```json
{
  "error_code": "DBS.200022",
  "error_msg": "The DB instance name already exists."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
