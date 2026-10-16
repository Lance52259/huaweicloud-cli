# UpdatePassword

This API is used to change the password of a DCS instance.

- Service: DCS (DCS)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/instances/{{instance_id}}/password`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --new_password
    optional    string    body    New password.
  --old_password
    optional    string    body    Old password.
```

## Examples

```bash
hcloud DCS UpdatePassword --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  lock_time
    string    Lock duration. If the password authentication fails and the account is locked, the value of this parameter is not **null**.
  result
    string    Password change result:
     - **success**: Password is changed successfully.
     - **passwordFailed**: Password authentication failed.
     - -**locked**: The account has been locked.
     - **failed**: Password change failed.
  lock_time_left
    string    Remaining time before the account is unlocked. When the account is locked, the value of this parameter is not **null**.
  retry_times_left
    string    Number of remaining password attempts. If the password authentication fails, a response is returned and is not **null**.
  message
    string    Modification result description.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "lock_time": "0",
  "lock_time_left": "0",
  "message": "Modify DCSInstance password success.",
  "result": "success",
  "retry_times_left": "5"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
