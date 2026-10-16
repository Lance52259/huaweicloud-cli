# ShowInstanceStatus

This API is used to obtain the instance of CBH instances that have not been deleted.

- Service: CBH (CBH)
- API Version: v2
- Request: `GET /v2/{{project_id}}/cbs/instance/{{server_id}}/status`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_id
    required    string    path    CBH instance ID, in UUID format.
    
    For details about how to obtain the value, see " Viewing CBH Instance Details" in *Cloud Bastion Host User Guide*.
```

## Examples

```bash
hcloud CBH ShowInstanceStatus/v2 --cli-profile=profileName --project_id=value --server_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  name
    string    CBH instance name.
  status
    string    CBH instance status.
    - **POWERING_ON**: The instance is being started.
    - **POWERING_OFF**: The instance is being shut down.
    - **DELETE_WAITE**: This instance is waiting to be deleted.
    - **REBOOTING**: The instance is being restarting.
    - RESIZE: The instance is being changed.
    - **UPGRADING**: The instance is being upgraded.
    - **FROZEN**: The instance is frozen.
    - **ACTIVE**: The instance is running.
  server_id
    string    CBH instance ID, in UUID format.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "name": "cbh-test",
  "server_id": "e113077b-xxxx-xxxx-xxxx-be60289cd258",
  "status": "POWERING_ON"
}
```
### Error response example (HTTP 400)

```json
{
  "description": "Incorrect request parameters.",
  "error_code": 400
}
```
### Error response example (HTTP 401)

```json
{
  "description": "Failed to verify the token.",
  "error_code": 401
}
```
### Error response example (HTTP 403)

```json
{
  "description": "Permissions required.",
  "error_code": 403
}
```
### Error response example (HTTP 404)

```json
{
  "description": "Not CBH instances found.",
  "error_code": 404
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
