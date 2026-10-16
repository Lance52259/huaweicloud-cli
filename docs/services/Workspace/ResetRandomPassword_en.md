# ResetRandomPassword

Resets the password for a user.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/users/{{user_id}}/random-password`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --user_id
    required    string    path    User ID.
  --notification_type
    optional    string    query    User notification method. The options are **email** and **phone**, which are separated by commas (,). When activation by users is used, the notification method must be contained so that the user can receive password notifications.
```

## Examples

```bash
hcloud Workspace ResetRandomPassword --cli-profile=profileName --project_id=value --user_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  password
    string    Password.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "password": "xxcsafxxA%"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
