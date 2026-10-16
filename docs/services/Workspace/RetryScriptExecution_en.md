# RetryScriptExecution

Retries a (failed) script execution task.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/script-executions/retry`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --record_id
    optional    string    body    Script execution record ID.
  --task_id
    optional    string    body    Script execution task ID.
```

## Examples

```bash
hcloud Workspace RetryScriptExecution --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    string    Script execution task ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_id": "0000000059071dbc01591661d3990019"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
