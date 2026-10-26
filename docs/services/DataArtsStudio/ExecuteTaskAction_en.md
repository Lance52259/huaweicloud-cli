# ExecuteTaskAction

Start, schedule, or stop collection tasks

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v3/{{project_id}}/metadata/tasks/{{task_id}}/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    DataArts Studio workspace ID
  --task_id
    required    string    path    taskId
  --action
    required    string    query    Start, schedule, stop operation identification
```

## Examples

```bash
hcloud DataArtsStudio ExecuteTaskAction --cli-profile=profileName --project_id=value --workspace=value --task_id=value --action=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
