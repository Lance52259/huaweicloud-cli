# ShowClientIpInfo

This API is used to obtain the IP addresses of the clients who have mounted the file system.

- Service: SFSTurbo (SFSTurbo)
- API Version: v1
- Request: `POST 03 /v1/{{project_id}}/sfs-turbo/shares/{{share_id}}/action`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --share_id
    required    string    path    The file system ID.
  --get_client_ips.ips
    optional    string    body    The IP addresses of the clients who have mounted the file system.
```

## Examples

```bash
hcloud SFSTurbo ShowClientIpInfo --cli-profile=profileName --project_id=value --share_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    The file system ID.
  ips.[N]
    array<string>    The IP addresses of the clients who have mounted the file system.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```
### Error response example (HTTP 400)

```json
{
  "errCode": "SFS.TURBO.0001",
  "errMsg": "parameter error"
}
```
### Error response example (HTTP 500)

```json
{
  "errCode": "SFS.TURBO.0005",
  "errMsg": "Internal server error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
