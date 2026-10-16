# ResetPassword

Resets the password of a DCS instance.

- Service: DCS (DCS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/instances/{{instance_id}}/password/reset`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    instance ID.
  --new_password
    optional    string    body    new password to be reset
  --no_password_access
    optional    boolean    body    indicates whether to reset the DCS instance to password-free access.
```

## Examples

```bash
hcloud DCS ResetPassword --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  retry_times_left
    string    number of remaining password authentication
  lock_time
    string    lock time
  lock_time_left
    string    remaining lock time
  code
    string    **Parameter description**：
    Password resetting result ID.
    **Value Range**：
    - 1: The password is successfully reset.
    - 3: The instance is locked.
  message
    string    **Parameter description**：
    Password resetting result.
    **Value Range**：
    - success
    - instance is locked
  ext_message
    string    **Parameter description**：
    Password reset error information. If the password is successfully reset, the value is null.
    **Value Range**：
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "lock_time": "0",
  "lock_time_left": "0",
  "retry_times_left": "5"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
