# DownloadSlowlog

This API is used to obtain links for downloading slow query logs.

- Service: RDS (RDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/slowlog-download`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --instance_id
    required    string    path    Instance ID
  --file_name
    optional    string    body    - Name of the file to be downloaded. This parameter is mandatory for Microsoft SQL Server.
```

## Examples

```bash
hcloud RDS DownloadSlowlog --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "list": [
    {
      "create_at": 1589529991385,
      "file_link": "https://rdsbucket.xxxr.obs.cn-xianhz-1.myhuaweicloud.com:443/054bc9c1f680d55c1f36c006e5a9f67b_slowlog_download_20200515080614589?AWSAccessKeyId=1BQ38TBCQHAVQXBUMUTC\u0026Expires=1589530200\u0026response-cache-control=no-cache%2Cno-store\u0026Signature=Fgi4%2BLOJ9frAXyOkz5hRoW5O%2BUM%3D",
      "file_name": "054bc9c1f680d55c1f36c006e5a9f67b_slowlog_download_20200515080614589",
      "file_size": "0",
      "update_at": 1589529991385,
      "workflow_id": "44fb1d85-2fcc-4d63-ad3b-c3d1ecd7000e"
    }
  ],
  "status": "finish"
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
