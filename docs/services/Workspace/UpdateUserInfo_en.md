# UpdateUserInfo

Modifies desktop user information.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/users/{{user_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --user_id
    required    string    path    User ID.
  --account_expires
    optional    string    body    Account expiration time. **0** indicates that the account never expires.
  --active_type
    optional    string    body    Activation type, which defaults to activation by users.
    - **USER_ACTIVATE**: activated by users
    - **ADMIN_ACTIVATE**: activated by the administrator
  --description
    optional    string    body    User description.
  --disabled
    optional    boolean    body    Whether the account is disabled. The options are **true** (yes) and **false** (no).
  --enable_change_password
    optional    boolean    body    Whether the password can be changed. The options are **true** (yes) and **false** (no).
  --next_login_change_password
    optional    boolean    body    Whether the password needs to be reset upon the next login. The options are **true** (yes) and **false** (no).
  --password_never_expired
    optional    boolean    body    Whether the password never expires. The options are **true** (never expires) and **false** (will expire).
  --user_email
    optional    string    body    User mailbox.
  --user_info_map
    optional    string    body    User information mapping, including the service level, operation mode and type.
  --user_phone
    optional    string    body    Mobile number.
```

## Examples

1. Run `hcloud Workspace UpdateUserInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace UpdateUserInfo --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "account_expires": "value",
    "active_type": "value",
    "description": "value",
    "disabled": true,
    "enable_change_password": true,
    "next_login_change_password": true,
    "password_never_expired": true,
    "user_email": "value",
    "user_info_map": "value",
    "user_phone": "value"
  },
  "path": {
    "project_id": "value",
    "user_id": "value"
  }
}
```

```bash
hcloud Workspace UpdateUserInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    User ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "8a2c3f9579d240820179d51e6caf0001"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
