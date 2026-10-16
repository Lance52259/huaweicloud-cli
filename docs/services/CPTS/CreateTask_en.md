# CreateTask

This API is used to create a task.

- Service: CPTS (CPTS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/tasks`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --name
    required    string    body    name
  --project_id
    required    integer    body    project_id
  --bench_concurrent
    optional    integer    body    bench_concurrent
  --operate_mode
    optional    integer    body    operate_mode
  --temps.[N]
    optional    array<string>    body    temps
```

## Examples

1. Run `hcloud CPTS CreateTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPTS CreateTask --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "bench_concurrent": 1,
    "name": "value",
    "operate_mode": 1,
    "project_id": 1,
    "temps": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CPTS CreateTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "code": "SVCSTG.CPTS.0000000",
  "message": "success",
  "task_id": 184138
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
