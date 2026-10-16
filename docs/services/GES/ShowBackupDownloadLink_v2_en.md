# ShowBackupDownloadLink

This API is used to obtain a download link for backup files. Within the validity period of 3,600 seconds, you can directly download the backup file through the URL.

- Service: GES (GES)
- API Version: v2
- Request: `GET /v2/{{project_id}}/graphs/{{graph_id}}/backup-files`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --graph_id
    required    string    path    Graph ID
  --backup_id
    required    string    query    Backup ID. For how to obtain the backup ID.
```

## Examples

```bash
hcloud GES ShowBackupDownloadLink/v2 --cli-profile=profileName --project_id=value --graph_id=value --backup_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  bucket
    string    Name of the bucket where the file is.
  files.[N].name
    string    File name.
  files.[N].size
    integer    File size, in KB.
  files.[N].download_link
    string    File download link.
  files.[N].link_expired_time
    string    Link expiration time, in yyyy-mm-ddThh:mm:ssZ format.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "bucket": "rdsbucket.bucketname",
  "files": [
    {
      "download_link": "https://obs.domainname.com/rdsbucket.username.1/xxxxxx",
      "link_expired_time": "2018-08-016T10:15:14+0800",
      "name": "43e4feaab48f11e89039fa163ebaa7e4br01.xxx",
      "size": 2803
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "GES.7006",
  "error_msg": "The underlying graph engine has internal error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
