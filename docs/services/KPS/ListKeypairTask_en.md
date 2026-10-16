# ListKeypairTask

Queries the execution status of the current task based on the task ID returned by the SSH key pair API.

- Service: KPS (KPS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/tasks/{{task_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --task_id
    required    string    path    The task ID.
```

## Examples

```bash
hcloud KPS ListKeypairTask --cli-profile=profileName --project_id=value --task_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  server_id
    string    Tenant VM ID
  task_id
    string    ID returned when a task is successfully delivered
  task_status
    string    Key pair processing state. It can be:
              - READY_RESET: Preparing for resetting the key pair.
             - RUNNING_RESET: Resetting the key pair.
             - FAILED_RESET: Reset failed.
             - SUCCESS_RESET: Reset succeeded.
             - READY_REPLACE: Preparing for replacing the key pair.
              - RUNNING_REPLACE: Replacing the key pair.
              - FAILED_RESET: Replacement failed.
              - SUCCESS_RESET: Replacement succeeded.
             - READY_UNBIND: Preparing for unbinding the key pair.
             - RUNNING_UNBIND: Unbinding the key pair.
             - FAILED_UNBIND: Unbinding failed.
             - SUCCESS_UNBIND: Unbinding succeeded.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "server_id": "c9aa197b-a6b6-4c33-b3a6-fa0b4ec50006",
  "task_id": "aee8d2fe-5484-4753-9177-5a38dc15546c",
  "task_status": "RUNNING_RESET"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "KPS.XXX",
  "error_msg": "XXX"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
