# ShowBackupDownloadLink

This API is used to obtain the link for downloading a backup file.

- Service: DDS (DDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/backups/download-file`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Specifies the language.
  --backup_id
    required    string    query    Specifies the backup ID.
  --instance_id
    required    string    query    Specifies the instance ID, which can be obtained by calling the API for querying instances and details. If you do not have an instance, you can call the API used for creating an instance.
```

## Examples

```bash
hcloud DDS ShowBackupDownloadLink --cli-profile=profileName --project_id=value --backup_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  files.[N].name
    string    Indicates the file name.
  files.[N].size
    integer    Indicates the file size in KB.
  files.[N].download_link
    string    Indicates the link for downloading the backup file.
  files.[N].link_expired_time
    string    Indicates the link expiration time. The format is "yyyy-mm-ddThh:mm:ssZ". T is the separator between the calendar and the hourly notation of time. Z indicates the time zone offset. For example, the time zone offset of UTC is shown as +0000.
  files.[N].group_id
    string    Specifies the ID of the group。
  files.[N].group_name
    string    Specifies the name of the group。
  bucket
    string    Indicates the name of the bucket where the file is located.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "files": [
    {
      "bucket": "rdsbucket.bucketname",
      "download_link": "https://obs.domainname.com/rdsbucket.username.1/xxxxxx",
      "group_id": "0a33e9802e634713ad6323881388e29dgr02",
      "group_name": "shard_2",
      "link_expired_time": "2018-08-016T10:15:14+0000",
      "name": "c0c9f155c7b7423a9d30f0175998b63bbr02.xxx",
      "size": 2803
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
