# SetHpcCacheBackend

This API is used to configure an HPC Cache target.

- Service: SFSTurbo (SFSTurbo)
- API Version: v1
- Request: `POST 04 /v1/{{project_id}}/sfs-turbo/shares/{{share_id}}/action`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --share_id
    required    string    path    File system ID
  --update_hpc_cache.action
    required    string    body    Configuration action, for example, **initialize_overlay**
  --update_hpc_cache.data.ck_time
    required    integer    body    Backend verification time. The unit is second. It determines how frequently cached data will be compared with backend data. If there are data changes, the latest backend data will be updated to the cache. If you specify **0**, cached data will be verified in real time.
  --update_hpc_cache.data.gc_time
    required    integer    body    Cold data eviction duration. The unit is hour. It determines how long cached data will be kept. If cached data is not accessed over the specified period of time, it will be automatically deleted from the cache. If you specify **0**, cached data will not be automatically deleted.
  --update_hpc_cache.data.nas.[N].name
    optional    string    body    NAS target name
  --update_hpc_cache.data.nas.[N].type
    optional    string    body    NAS target protocol
  --update_hpc_cache.data.nas.[N].url
    optional    string    body    NAS target URL
```

## Examples

1. Run `hcloud SFSTurbo SetHpcCacheBackend --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SFSTurbo SetHpcCacheBackend --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "update_hpc_cache": {
      "action": "value",
      "data": {
        "ck_time": 1,
        "gc_time": 1,
        "nas": [
          {
            "name": "value",
            "type": "value",
            "url": "value"
          }
        ]
      }
    }
  },
  "path": {
    "project_id": "value",
    "share_id": "value"
  }
}
```

```bash
hcloud SFSTurbo SetHpcCacheBackend --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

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
