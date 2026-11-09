# UpdateUserInfo

Modifies desktop user information.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/users/{{user_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace UpdateUserInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace UpdateUserInfo --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "account_expires": "string",
    "active_type": "USER_ACTIVATE",
    "description": "string",
    "disabled": true,
    "enable_change_password": true,
    "next_login_change_password": true,
    "password_never_expired": true,
    "user_email": "string",
    "user_info_map": "string",
    "user_phone": "string"
  },
  "path": {
    "project_id": "value",
    "user_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace UpdateUserInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
