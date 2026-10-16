# UpdateTaskStatus

This API is used to update the status of a task.

- Service: CPTS (CPTS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/test-suites/{{test_suite_id}}/tasks/{{task_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --task_id
    required    integer    path    Task ID.
  --test_suite_id
    required    integer    path    Test project ID.
  --cluster_id
    required    integer    body    cluster_id
  --cluster_type
    required    string    body    cluster_type
  --network_info.network_type
    required    string    body    network_type
  --status
    required    integer    body    status
  --without_package
    required    integer    body    without_package
  --enterprise_project_id
    optional    string    body    Enterprise project ID.
```

## Examples

1. Run `hcloud CPTS UpdateTaskStatus --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPTS UpdateTaskStatus --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "cluster_id": 1,
    "cluster_type": "value",
    "enterprise_project_id": "value",
    "network_info": {
      "network_type": "value"
    },
    "status": 1,
    "without_package": 1
  },
  "path": {
    "project_id": "value",
    "task_id": 1,
    "test_suite_id": 1
  }
}
```

```bash
hcloud CPTS UpdateTaskStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "SVCSTG.CPTS.0000000",
  "extend": null,
  "message": "success",
  "result": {
    "task_run_id": 32517
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
