# CreateFsTask

This API is used to create an asynchronous task for a file system. Only tasks for querying directory usage can be created. Such tasks are also referred to as DU tasks. The value of **feature** in the API request path is **dir-usage**.

- Service: SFSTurbo (SFSTurbo)
- API Version: v1
- Request: `POST /v1/{{project_id}}/sfs-turbo/shares/{{share_id}}/fs/{{feature}}/tasks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --feature
    required    string    path    Task type. Only **dir-usage** is supported currently.
  --share_id
    required    string    path    File system ID
  --path
    required    string    body    Valid full path of a directory in the file system. The length of a single-level directory cannot exceed 255 characters, and that of a full path cannot exceed 4,096 characters.
```

## Examples

```bash
hcloud SFSTurbo CreateFsTask --cli-profile=profileName --project_id=value --feature=value --share_id=value --path=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  task_id
    string    Task ID
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "task_id": "d651ea2b-2b20-4c6d-8bbf-2adcec18dac9"
}
```
### Error response example (HTTP 400)

```json
{
  "errCode": "SFS.TURBO.0123",
  "errMsg": "feature invalid"
}
```
### Error response example (HTTP 500)

```json
{
  "errCode": "SFS.TURBO.0005",
  "errMsg": "internal server error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
