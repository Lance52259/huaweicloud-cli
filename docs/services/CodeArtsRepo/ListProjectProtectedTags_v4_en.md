# ListProjectProtectedTags

This API is used to obtain protected tag details of a specified project.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/projects/{{project_id}}/protected-tags`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud CodeArtsRepo ListProjectProtectedTags/v4 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].id
    integer    **Definition**:
    Unique ID of the protected branch
  [N].source
    string    **Definition**:
    Source
    **Value range**:
    1–1,000 characters.
  [N].project_id
    string    **Definition**:
    Project ID
    **Value range**:
    1–1,000 characters.
  [N].updated_at
    string    **Definition**:
    Update time
    **Value range**:
    1–1,000 characters.
  [N].name
    string    **Definition**:
    Protected branch name
    **Value range**:
    1–1,000 characters.
  [N].actions.[N].action
    string    **Definition**:
    Action
    **Value range**:
    1–1,000 characters.
  [N].actions.[N].enable
    boolean    **Definition**:
    Enabled or not
  [N].actions.[N].levels
    string    **Definition**:
    Permission point
    **Value range**:
    1–1,000 characters.
  [N].actions.[N].level_names
    string    **Definition**:
    Permission name
    **Value range**:
    1–1,000 characters.
  [N].actions.[N].users.[N]
    array<object>    User information
  [N].actions.[N].user_teams.[N].id
    integer    **Definition:**
    User group ID.
    **Value range:**
    1–2147483647
  [N].actions.[N].user_teams.[N].name
    string    **Definition:**
    User group name.
    **Value range:**
    N/A.
  [N].actions.[N].roles.[N].id
    integer    **Definition**:
    Unique role ID
  [N].actions.[N].roles.[N].name
    string    **Definition**:
    Role name
    **Value range**:
    1–1,000 characters.
  [N].actions.[N].roles.[N].related_role_id
    string    **Definition**:
    Role ID
    **Value range**:
    1–1,000 characters.
  [N].actions.[N].roles.[N].chinese_name
    string    **Definition**:
    Role name (CN)
    **Value range**:
    1–1,000 characters.
  [N].actions.[N].addition_switchers.[N].name
    string    **Definition**:
    Name of the forced operation
    **Value range**:
    1–1,000 characters.
  [N].actions.[N].addition_switchers.[N].enable
    boolean    **Definition**:
    Whether to force open this operation.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "actions": [
      {
        "action": "create",
        "enable": false,
        "roles": [
          {
            "chinese_name": "Developer",
            "id": 1111,
            "name": "Developer",
            "related_role_id": "dfcd80a52b5e46cab86a8e1fa7ecd25a"
          }
        ],
        "user_teams": [
          {
            "id": 1111,
            "name": "team1"
          }
        ],
        "users": [
          {
            "avatar_path": null,
            "avatar_url": null,
            "email": null,
            "error_message": null,
            "id": 1111,
            "name": "user1",
            "name_cn": null,
            "nick_name": "",
            "state": "active",
            "tenant_name": "devcloud_test",
            "username": "user1",
            "web_url": null
          }
        ]
      }
    ],
    "id": 85,
    "name": "123",
    "project_id": "bf8e0877a109417ba0f184208b44fedc",
    "source": null,
    "updated_at": "2025-09-23T00:00:00Z"
  },
  {
    "actions": [
      {
        "action": "create",
        "enable": false,
        "roles": [
          {
            "chinese_name": "Developer",
            "id": 1111,
            "name": "Developer",
            "related_role_id": "dfcd80a52b5e46cab86a8e1fa7ecd25a"
          }
        ],
        "user_teams": [
          {
            "id": 1111,
            "name": "team1"
          }
        ],
        "users": [
          {
            "avatar_path": null,
            "avatar_url": null,
            "custom_attributes": null,
            "email": null,
            "error_message": null,
            "id": 1111,
            "name": "user1",
            "name_cn": null,
            "nick_name": "",
            "state": "active",
            "tenant_name": "devcloud_test",
            "username": "user1",
            "web_url": null
          }
        ]
      }
    ],
    "id": 85,
    "name": "123",
    "project_id": "bf8e0877a109417ba0f184208b44fedc",
    "source": null,
    "updated_at": "2025-09-23T00:00:00Z"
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
### Error response example (HTTP 403)

```json
{
  "error_code": "CH.004403",
  "error_msg": "Insufficient permissions. Apply for the required permissions and try again."
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "CH.004404",
  "error_msg": "Project Not Found. Project Not Found"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
