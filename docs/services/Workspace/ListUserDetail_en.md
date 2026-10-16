# ListUserDetail

Queries details about a specified desktop user.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/users/{{user_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --user_id
    required    string    path    User ID.
```

## Examples

```bash
hcloud Workspace ListUserDetail --cli-profile=profileName --project_id=value --user_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  user_detail.description
    string    User description.
  user_detail.id
    string    User ID.
  user_detail.user_name
    string    Desktop username.
  user_detail.user_email
    string    User mailbox.
  user_detail.user_phone
    string    Mobile number.
  user_detail.active_type
    string    Activation type, which defaults to activation by users.
    - **USER_ACTIVATE**: activated by users
    - **ADMIN_ACTIVATE**: activated by the administrator
  user_detail.object_sid
    string    User SID.
  user_detail.sam_account_name
    string    Login name (earlier Windows versions).
  user_detail.user_principal_name
    string    Username used for login.
  user_detail.full_name
    string    Full name.
  user_detail.distinguished_name
    string    Unique location of a user in the domain tree.
  user_detail.account_type
    integer    Account type (**0**: user; **1**: user group).
  user_detail.when_created
    string    UTC time, in millisecond. The format is yyyy-MM-ddTHH:mm:ss.SSSZ.
  user_detail.account_expires
    integer    UTC time (in millisecond) corresponding to the last day of the account validity period.
  user_detail.is_pre_user
    boolean    Whether the user is pre-created. The options are **true** (yes) and **false** (no).
  user_detail.user_expired
    boolean    Whether the account has expired. The options are **true** (yes) and **false** (no).
  user_detail.locked
    boolean    Whether the account is locked. The options are **true** (yes) and **false** (no).
  user_detail.enable_change_password
    boolean    Whether the password can be changed. The options are **true** (yes) and **false** (no).
  user_detail.password_never_expired
    boolean    Whether the password never expires. The options are **true** (never expires) and **false** (will expire).
  user_detail.next_login_change_password
    boolean    Whether the password needs to be reset upon the next login. The options are **true** (yes) and **false** (no).
  user_detail.disabled
    boolean    Whether the account is disabled. The options are **true** (yes) and **false** (no).
  user_detail.group_names.[N]
    array<string>    Groups that users join.
  user_detail.share_space_subscription
    boolean    Whether the user has subscribed to collaboration. The options are **true** (yes) and **false** (no).
  user_detail.share_space_desktops
    integer    Number of collaborative desktops bound to the user.
  user_detail.total_desktops
    integer    Total number of cloud desktops bound to a user.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "user_detail": {
    "account_expires": 0,
    "account_type": 0,
    "description": "API test user.",
    "disabled": false,
    "distinguished_name": "api-test",
    "enable_change_password": true,
    "full_name": "api-test",
    "group_names": [
      "DomainUsers"
    ],
    "id": "8a2c3f9579d240820179d51e6caf0001",
    "locked": false,
    "next_login_change_password": true,
    "object_sid": "8a2c3f9579d240820179d51e6caf0001",
    "password_never_expired": false,
    "sam_account_name": "api-test",
    "total_desktops": 0,
    "user_email": "test@huawei.com",
    "user_expired": false,
    "user_name": "api-test",
    "when_created": "2021-06-03T19:43:31.000Z"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
