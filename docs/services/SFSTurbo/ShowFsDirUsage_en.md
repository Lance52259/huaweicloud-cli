# ShowFsDirUsage

This API is used to query the usage of a file system directory (including usages of subdirectories). The obtained data may not be the latest as there is a 5-minute delay between the frontend and backend.

- Service: SFSTurbo (SFSTurbo)
- API Version: v1
- Request: `GET /v1/{{project_id}}/sfs-turbo/shares/{{share_id}}/fs/dir-usage`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --share_id
    required    string    path    File system ID
  --path
    required    string    query    Valid full path of a directory in the file system
```

## Examples

```bash
hcloud SFSTurbo ShowFsDirUsage --cli-profile=profileName --project_id=value --share_id=value --path=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  dir_usage.used_capacity
    integer    Used capacity, in byte
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "dir_usage": {
    "used_capacity": 1024000
  }
}
```
### Error response example (HTTP 400)

```json
{
  "errCode": "SFS.TURBO.0102",
  "errMsg": "Path is not directory"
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
