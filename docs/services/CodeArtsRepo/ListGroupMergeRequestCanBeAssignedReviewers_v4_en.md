# ListGroupMergeRequestCanBeAssignedReviewers

This API is used to obtain repository group reviewers.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/groups/{{group_id}}/merge-requests/reviewers`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --group_id
    required    integer    path    **Definition**
    Repository group ID, which is the numeric ID next to Group ID on the repository group homepage.
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Number of returned records.
  --offset
    optional    integer    query    **Definition**
    Offset, which starts from 0.
```

## Examples

```bash
hcloud CodeArtsRepo ListGroupMergeRequestCanBeAssignedReviewers/v4 --cli-profile=profileName --group_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    integer    **Definition**
    User ID.
  name
    string    **Definition**
    Username.
  username
    string    **Definition**
    Username.
  state
    string    **Definition**:
    User status
    **Value range**:
    - active: available account
    - blocked: locked user
    - error: The user is not found
  service_license_status
    integer    Service-level permission status. 0: disabled; 1: enabled
  avatar_url
    string    User profile picture URL
  avatar_path
    string    User profile picture path
  email
    string    User email
  name_cn
    string    Username (CN)
  web_url
    string    User homepage
  nick_name
    string    User alias
  tenant_name
    string    Tenant name
  error_message
    string    **Definition**
    When some query APIs detect that the user permission in the transfer parameter is insufficient or the user does not exist, the user is returned but the field is not empty for information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "avatar_path": "",
    "avatar_url": "",
    "email": "",
    "error_message": "",
    "id": 9124,
    "name": "dev_test",
    "name_cn": "dev_test",
    "nick_name": "dev",
    "service_license_status": null,
    "state": "active",
    "tenant_name": "test_tenant",
    "username": "c369c68f1ff84679b5a8ed904d8bff1c",
    "web_url": ""
  },
  {
    "avatar_path": "",
    "avatar_url": "",
    "email": "",
    "error_message": "",
    "id": 9125,
    "name": "dev_test1",
    "name_cn": "dev_test1",
    "nick_name": "dev1",
    "service_license_status": null,
    "state": "active",
    "tenant_name": "test_tenant1",
    "username": "c369c68f1ff84679b5a8ed904d8bff11",
    "web_url": ""
  }
]
```
### Error response example (HTTP 401)

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "Authentication information expired."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
