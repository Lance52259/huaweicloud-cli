# ChangeUserStatus

Performs user-related operations, including locking and unlocking a user, and resetting the password. You are advised to use the API **/v2/{project_id}/users/{user_id}/random-password** to reset the password. If no notification method is available, the API **/v2/{project_id}/users/{user_id}/random-password** must be used.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/users/{{user_id}}/actions`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --user_id
    required    string    path    User ID.
  --op_type
    required    string    body    Operation type. Options:
    - **LOCK**: locks a user
    - **UNLOCK**: unlocks a user
    - **RESET_PWD**: resets the user password
```

## Examples

```bash
hcloud Workspace ChangeUserStatus --cli-profile=profileName --project_id=value --user_id=value --op_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
