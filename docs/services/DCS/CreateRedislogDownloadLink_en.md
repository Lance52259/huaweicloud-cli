# CreateRedislogDownloadLink

This API is used to obtain the link for downloading logs.

- Service: DCS (DCS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/instances/{{instance_id}}/redislog/{{id}}/links`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    required    string    path    Unique ID of a log, which is obtained from the API used to query run logs.
  --instance_id
    required    string    path    Instance ID.
```

## Examples

```bash
hcloud DCS CreateRedislogDownloadLink --cli-profile=profileName --project_id=value --id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Log ID.
  backup_id
    string    Backup ID
  link
    string    Log download link. The default validity period is 24 hours.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "backup_id": "3ea6ce21-048e-447a-83c3-3fb004b88439",
  "id": "3ea6ce21-048e-447a-83c3-3fb004b88439",
  "link": "https://bucketxxxxx.obs.cn-north-4.myhuaweicloud.com:443/xxxxx/redis_192.168.x.x_2021-04-16.log?AWSAccessKeyId=xxxxx"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
