# CreateKillTask

Create Kill Task

- Service: DAS (DAS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/auto-flow/add-kill-process-task`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --task_duration
    required    integer    body    task duration
  --task_type
    required    string    body    task type
  --time
    required    integer    body    session execution time
  --command
    optional    string    body    command type
  --db
    optional    string    body    Database name
  --host
    optional    string    body    database host
  --info
    optional    string    body    SQL information
  --user
    optional    string    body    database user
```

## Examples

1. Run `hcloud DAS CreateKillTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS CreateKillTask --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "command": "value",
    "db": "value",
    "host": "value",
    "info": "value",
    "task_duration": 1,
    "task_type": "value",
    "time": 1,
    "user": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS CreateKillTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  success
    boolean    whether operation is successful
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "success": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
