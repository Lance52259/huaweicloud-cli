# ListBackupFileLinks

This API is used to obtain the download links of backup files.

- Service: DCS (DCS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/instances/{{instance_id}}/backups/{{backup_id}}/links`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --backup_id
    required    string    path    Backup ID.
  --instance_id
    required    string    path    Instance ID.
  --expiration
    required    integer    body    Validity period (in seconds) of a URL. The value must be within 5 minutes and 24 hours.
```

## Examples

```bash
hcloud DCS ListBackupFileLinks --cli-profile=profileName --project_id=value --backup_id=value --instance_id=value --expiration=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  file_path
    string    Paths of files in the OBS bucket.
  bucket_name
    string    OBS bucket name.
  links.[N].file_name
    string    Backup file name.
  links.[N].link
    string    URL for downloading backup files.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "bucket_name": "bucket5da9cf3bfabc4cae9023695b934e5e2b",
  "file_path": "42489641-23c4-4855-bc89-befc85e2b7f7/ddfe5f66-a965-43ff-aec7-f3b489dc071b/",
  "links": [
    {
      "file_name": "redis_192.168.63.250_6379_10923-16383_20190820211816.rdb",
      "link": "https://bucket5da9cf3bfabc4cae9023695b934e5e2b.obs.cn-east-2.myhuaweicloud.com:443/42489641-23c4-4855-bc89-befc85e2b7f7/ddfe5f66-a965-43ff-aec7-f3b489dc071b/redis_192.168.63.250_6379_10923-16383_20190820211816.rdb?AWSAccessKeyId=VD8CEQNG8VMQODUAAM0D\u0026Expires=1566308915\u0026Signature=s3I%2BrLbo%2BFZw%2BUsjVere%2FOQdKEg%3D"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
