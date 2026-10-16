# ShowHpcCacheTask

This API is used to query details about an import or export task.

- Service: SFSTurbo (SFSTurbo)
- API Version: v1
- Request: `GET /v1/{{project_id}}/sfs-turbo/{{share_id}}/hpc-cache/task/{{task_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --share_id
    required    string    path    File system ID
  --task_id
    required    string    path    Task ID
```

## Examples

```bash
hcloud SFSTurbo ShowHpcCacheTask --cli-profile=profileName --project_id=value --share_id=value --task_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    string    Task ID
  type
    string    Task type
  status
    string    Task status
  src_target
    string    Name of the interworking directory
  src_prefix
    string    Source path prefix specified in an import or export task
  dest_target
    string    Keep it the same as **src_target**.
  dest_prefix
    string    Keep it the same as **src_prefix**.
  start_time
    string    Task start time
  end_time
    string    Task end time
  message
    string    Task execution results
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "dest_prefix": "input/datasets/",
  "dest_target": "sfs-link-directory",
  "end_time": "",
  "message": "",
  "src_prefix": "input/datasets/",
  "src_target": "sfs-link-directory",
  "start_time": "2023-09-02T15:04:05",
  "status": "DOING",
  "task_id": "7bd2a9b6-xxxx-4605-xxxx-512d636001b0",
  "type": "import_metadata"
}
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
