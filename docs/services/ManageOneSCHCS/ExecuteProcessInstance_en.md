# ExecuteProcessInstance

Operation execution flow

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/vapp/v3.0/projects/{{project_id}}/stacks/{{stack_id}}/actions`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --stack_id
    required    string    path    Stack id that contains 1 to 36 characters.
  --action
    optional    string    body    Action of an operation process instance. The action type can be terminate or retry. Terminate indicates termination, and retry indicates retry.
  --execution_id
    optional    string    body    Execution id.
```

## Examples

```bash
hcloud ManageOneSCHCS ExecuteProcessInstance --cli-profile=profileName --project_id=value --stack_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "history_task_id": "a2cde6a2-3605-499e-aa0d-cc02464b5f17"
}
```

## Common Error Codes

No built-in error code data for this service.
