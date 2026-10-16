# BatchCreateUsers

Creates users in batches.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/users/batch-create`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --users.[N].user_name
    required    string    body    Username.
  --users.[N].account_expires
    optional    string    body    Account expiration time. **0** indicates that the account never expires. The time format is yyyy-MM-ddTHH:mm:ssZ or yyyy-MM-ddTHH:mm:ss.SSSZ.
  --users.[N].active_type
    optional    string    body    Activation type, which defaults to activation by users.
    * **USER_ACTIVATE**: activated by the user. After the account is created, the user activates the account. You need to enter the username, email address, or mobile number. After the account is created, the system sends the login information (access address, enterprise ID, username, and password) to the email address or mobile number.
    * **ADMIN_ACTIVATE**: activated by the administrator. If an AD domain is connected, only the username needs to be configured. The username must be the same as that created on the AD server. If no AD domain is connected, the username and password must be configured. Keep the password secure.
  --users.[N].alias_name
    optional    string    body    Alias.
  --users.[N].description
    optional    string    body    User description, which contains 0 to 255 characters.
  --users.[N].domain
    optional    string    body    Domain to which the user belongs. If this parameter is empty, the primary domain is used by default.
  --users.[N].enable_change_password
    optional    boolean    body    Whether a user is allowed to change the password. The default value is **true**.
  --users.[N].enterprise_project_id
    optional    string    body    Enterprise project ID.
  --users.[N].group_ids.[N]
    optional    array<string>    body    Dedicated IDs of the user group.
  --users.[N].next_login_change_password
    optional    boolean    body    Whether the password must be changed upon the next login. The default value is **true**. This parameter is valid only when **active_type** is set to **ADMIN_ACTIVATE**.
  --users.[N].password
    optional    string    body    Initial user password, which is required for the administrator activation mode.
  --users.[N].user_email
    optional    string    body    User mailbox.
  --users.[N].user_info_map
    optional    string    body    User information mapping, including the service level, operation mode and type.
  --users.[N].user_phone
    optional    string    body    Mobile number of the user.
```

## Examples

1. Run `hcloud Workspace BatchCreateUsers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace BatchCreateUsers --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "users": [
      {
        "account_expires": "value",
        "active_type": "value",
        "alias_name": "value",
        "description": "value",
        "domain": "value",
        "enable_change_password": true,
        "enterprise_project_id": "value",
        "group_ids": [
          {}
        ],
        "next_login_change_password": true,
        "password": "value",
        "user_email": "value",
        "user_info_map": "value",
        "user_name": "value",
        "user_phone": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace BatchCreateUsers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
