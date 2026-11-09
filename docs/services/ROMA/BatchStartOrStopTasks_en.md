# BatchStartOrStopTasks

This API is used to start or stop tasks in batches.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `POST /v2/{{project_id}}/fdi/instances/{{instance_id}}/batch-operation/tasks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --action_id
    required    string    body    Operation type.
     - start
     - stop
  --list.[N].task_id
    optional    string    body    Task ID. This parameter can be left empty.
```

## Examples

```bash
hcloud ROMA BatchStartOrStopTasks --cli-profile=profileName --project_id=value --instance_id=value --action_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  failure.[N].error_code
    string    Error code.
  failure.[N].error_msg
    string    Error details.
  failure.[N].task_id
    string    Task ID.
  failure.[N].task_name
    string    Task name.
  failure_count
    integer    Failure count.
  success.[N].error_code
    string    Error code.
  success.[N].error_msg
    string    Error details.
  success.[N].task_id
    string    Task ID.
  success.[N].task_name
    string    Task name.
  success_count
    integer    Success count.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```
### Error response example (HTTP 400)

```json
{
  "error_code": "FDI.3150",
  "error_msg": "The task list is empty."
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "FDI.3083",
  "error_msg": "One or more scheduled tasks are not configured with scheduled plans."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
