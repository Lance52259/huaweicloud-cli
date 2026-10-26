# ListUsers

Queries desktop users.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/users`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --active_type
    optional    string    query    Activation type, which defaults to activation by users.
    - **USER_ACTIVATE**: activated by users
    - **ADMIN_ACTIVATE**: activated by the administrator
  --description
    optional    string    query    User description query (fuzzy match).
  --disabled
    optional    boolean    query    Whether the user is disabled.
  --domain
    optional    string    query    Domain.
  --enterprise_project_id
    optional    string    query    Enterprise project ID.
  --group_name
    optional    string    query    Desktop user group name (exact match).
  --is_query_total_desktops
    optional    boolean    query    Whether to query the number of desktops bound to a user. The options are **true** (default) and **false**.
  --limit
    optional    string    query    Limits the quantity of returned users in pagination query. If this parameter is not specified, all users who meet the query criteria are returned.
  --offset
    optional    string    query    Start number of records in pagination query.
  --platform_type
    optional    string    query    User type.
    * **AD**: AD domain user
    * **LOCAL**: local LiteAS user
    * **UOS**: UOS domain user
  --share_space_desktops
    optional    boolean    query    Whether the user has been bound to a collaborative desktop. The options are **true** (yes) and **false** (no).
  --share_space_subscription
    optional    boolean    query    Whether the user has subscribed to collaboration. The options are **true** (yes) and **false** (no).
  --user_name
    optional    string    query    Desktop username. The value contains 1 to 20 characters and cannot contain special characters or start with a digit.
  --user_names
    optional    array<string>    query    Desktop user names.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ListUsers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListUsers --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "active_type": "value",
    "description": "value",
    "disabled": true,
    "domain": "value",
    "enterprise_project_id": "value",
    "group_name": "value",
    "is_query_total_desktops": true,
    "limit": "value",
    "offset": "value",
    "platform_type": "value",
    "share_space_desktops": true,
    "share_space_subscription": true,
    "user_name": "value",
    "user_names": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ListUsers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Total number of users.
  users.[N].id
    string    User ID.
  users.[N].sid
    string    User ID.
  users.[N].user_name
    string    Desktop username.
  users.[N].user_email
    string    User mailbox.
  users.[N].total_desktops
    integer    Total number of cloud desktops bound to a user.
  users.[N].user_phone
    string    Mobile number.
  users.[N].active_type
    string    Activation type, which defaults to activation by users.
    - **USER_ACTIVATE**: activated by users
    - **ADMIN_ACTIVATE**: activated by the administrator
  users.[N].is_pre_user
    boolean    Whether the user is pre-created.
  users.[N].account_expires
    string    Account expiration time. **0** indicates that the account never expires.
  users.[N].password_never_expired
    boolean    Whether the password never expires. The options are **true** (never expires) and **false** (will expire).
  users.[N].account_expired
    boolean    Whether the account has expired. The options are **true** (yes) and **false** (no).
  users.[N].enable_change_password
    boolean    Whether the password can be changed. The options are **true** (yes) and **false** (no).
  users.[N].next_login_change_password
    boolean    Whether the password needs to be reset upon the next login. The options are **true** (yes) and **false** (no).
  users.[N].description
    string    User description.
  users.[N].locked
    boolean    Whether the account is locked. The options are **true** (yes) and **false** (no).
  users.[N].disabled
    boolean    Whether the account is disabled. The options are **true** (yes) and **false** (no).
  users.[N].share_space_subscription
    boolean    Whether the user has subscribed to collaboration. The options are **true** (yes) and **false** (no).
  users.[N].share_space_desktops
    integer    Number of collaborative desktops bound to the user.
  users.[N].group_names.[N]
    array<string>    Groups that users join.
  users.[N].enterprise_project_id
    string    Enterprise project ID.
  users.[N].user_info_map
    string    User information mapping, including the service level, operation mode and type.
  users.[N].domain
    string    Domain.
  users.[N].certificate_status
    boolean    Whether the current user has a user certificate.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "total_count": 2,
  "users": [
    {
      "account_expires": "0",
      "disabled": false,
      "enable_change_password": true,
      "id": "8a2c3f9579d240820179d51e6caf0001",
      "locked": false,
      "next_login_change_password": true,
      "total_desktops": 0,
      "user_email": "test@huawei.com",
      "user_name": "api-test"
    },
    {
      "account_expires": "0",
      "disabled": false,
      "enable_change_password": true,
      "id": "8a2c3f9579d240820179d51e6caf0002",
      "locked": false,
      "next_login_change_password": true,
      "total_desktops": 0,
      "user_email": "test@huawei.com",
      "user_name": "api-test2"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
