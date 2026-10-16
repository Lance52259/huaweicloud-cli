# ShowScriptRecordDetail

Queries script execution record details.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/script-execution-records/{{record_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --record_id
    required    string    path    Script execution record ID.
```

## Examples

```bash
hcloud Workspace ShowScriptRecordDetail --cli-profile=profileName --project_id=value --record_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Script execution record ID.
  script_id
    string    Script ID.
  script_name
    string    Script name.
  script_task_id
    string    Script execution task ID.
  resource_id
    string    Resource ID for script execution, for example, desktop ID.
  resource_name
    string    Resource name for script execution, for example, desktop name.
  resource_type
    string    Resource type, for example, **DESKTOP**.
  start_time
    string    Start time of script execution.
  end_time
    string    End time of script execution.
  status
    string    Script execution status.
  execute_order
    integer    Execution batch (**0**: default value; **1**: gray; **2**: non-gray).
  result_code
    string    Error code.
  reason
    string    Cause.
  output
    string    Script execution output.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "end_time": "2024-12-25T07:10:36.054Z",
  "execute_order": 0,
  "id": "sawafaw12414214awfa",
  "output": "string",
  "reason": "string",
  "resource_id": "string",
  "resource_name": "string",
  "resource_type": "string",
  "result_code": "string",
  "script_id": "string",
  "script_name": "string",
  "script_task_id": "string",
  "start_time": "2024-12-25T07:10:36.054Z",
  "status": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
