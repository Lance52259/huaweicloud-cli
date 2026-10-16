# ShowNewTaskStatus

Querying Anti-DDoS Tasks

- Service: AntiDDoS (AntiDDoS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/query-task-status`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --task_id
    required    string    query    Task ID (nonnegative integer) character string
```

## Examples

```bash
hcloud AntiDDoS ShowNewTaskStatus/v2 --cli-profile=profileName --project_id=value --task_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  task_status
    string    Status of a task:
    - success
    - failed
    - waiting
    - running
    - preprocess
    - ready
  task_msg
    string    Additional information about a task
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_msg": "",
  "task_status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
