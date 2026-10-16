# CopyJob

This API allows you to clone the configuration of existing synchronization tasks.

- Service: DRS (DRS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/jobs/clone`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --job_id
    required    string    body    ID of the task to be cloned.
  --name
    required    string    body    Name of a clone task. - The name must contain 4 to 50 characters and start with a letter. It can contain only letters, digits, hyphens (-), and underscores (_). The task name must be unique.
  --task_version
    optional    string    body    Task version number. The value is 2.0 for new UX tasks. By default, this parameter is left empty, indicating that an old task is cloned.
```

## Examples

1. Run `hcloud DRS CopyJob/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS CopyJob/v5 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "job_id": "value",
    "name": "value",
    "task_version": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DRS CopyJob/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 202) fields:

```text
  id
    string    Task ID.
  name
    string    Task name.
  status
    string    Task status.
  create_time
    string    Task creation time.
  is_clone_job
    string    Whether a task is a clone task.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "create_time": "2022-11-07T16:15:18Z",
  "id": "c7debc9c-8e09-4a5d-8dd6-cc44f78jb20r",
  "is_clone_job": true,
  "name": "DRS-1234",
  "status": "CREATING"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DRS.10000001",
  "error_msg": "Failed."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
