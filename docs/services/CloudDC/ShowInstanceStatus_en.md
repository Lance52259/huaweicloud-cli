# ShowInstanceStatus

This API is used to query the instance status.

- Service: CloudDC (CloudDC)
- API Version: v1
- Request: `GET /v1/{{project_id}}/instances/{{id}}/status`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    required    string    path    imetal instance id
```

## Examples

```bash
hcloud CloudDC ShowInstanceStatus --cli-profile=profileName --project_id=value --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  state
    string    ```mermaid
    stateDiagram-v2
        [*] --> pending: CreateInstance
        pending --> running: CreateInstance Succeed
        pending --> shutting_down: DeleteInstance
        running --> stopped: PowerOff/PowerReboot
        stopped --> running: PowerOn/Provision Succeed
        stopped --> stopped: ChangePassword
        pending --> error: CreateInstance Failed
        stopped --> error: Provision Failed
        error --> running: Retry Provision Succeed
        stopped --> shutting_down: DeleteInstance
        error --> shutting_down: Retry DeleteInstance
        shutting_down --> error: DeleteInstance Failed
        shutting_down --> terminated: DeleteInstance Succeed
    ```
  operation_state
    string    -
  error.error_code
    string    Error code.
  error.error_msg
    string    Error description.
  error.error_type
    string    Error type.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error": {
    "error_code": "iMetal.00004000",
    "error_msg": "error message",
    "error_type": "create_instance_error"
  },
  "operation_state": "install-processing",
  "state": "pending"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
