# ShowResourcePermissions

This API is used to obtain the permission matrix of a specified permission resource in the code group.
Note:
(a) Permission resource: an object that requires authentication in CodeArts Repo. Permission resources at the code group level: code group, repository, code, member, tag, MR and CR, and label. <Action + Permission resource > is a permission point. For example, create a repository, download code, and add a member. Permission point is the basic unit of CodeArts Repo authentication.
(b) Permission matrix: records the association between a role and permission points, that is, both the permissions a role has and those it lacks.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/groups/{{group_id}}/permissions-resources/{{resource_id}}`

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
  --resource_id
    required    integer    path    **Definition**
    Resource ID, which is the ID in the data obtained from the API for obtaining the repository group permission resource point list.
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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo ShowResourcePermissions/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ShowResourcePermissions/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "group_id": 1,
    "resource_id": 1
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ShowResourcePermissions/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].order
    integer    **Definition**
    Order ID.
  [N].role_id
    string    **Definition**
    Role ID.
    **Range**
    1–1,000 characters.
  [N].role_name
    string    **Definition**
    Role name.
    **Range**
    1–1,000 characters.
  [N].role_name_cn
    string    **Definition**
    Role name in Chinese.
    **Range**
    1–1,000 characters.
  [N].resource_permissions.{*}.permission_id
    integer    **Definition**
    Record ID.
  [N].resource_permissions.{*}.action
    string    **Definition**
    Operation.
    **Range**
    1–1,000 characters.
  [N].resource_permissions.{*}.display_name
    string    **Definition**
    Operation name.
    **Range**
    1–1,000 characters.
  [N].resource_permissions.{*}.display_name_cn
    string    **Definition**
    Operation name in Chinese.
    **Range**
    1–1,000 characters.
  [N].resource_permissions.{*}.enabled
    boolean    **Definition**
    Whether a role can perform operations on the permission point.
    **Range**
    Select **true** or **false**.
  [N].resource_permissions.{*}.editable
    boolean    **Definition**
    Whether the role can edit the permission point.
    **Range**
    Select **true** or **false**.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "order": 1,
    "resource_permissions": {
      "create": {
        "action": "create",
        "display_name": "create",
        "display_name_cn": "Create",
        "editable": true,
        "enabled": true,
        "permission_id": 1
      },
      "delete": {
        "action": "delete",
        "display_name": "delete",
        "display_name_cn": "Delete",
        "editable": true,
        "enabled": true,
        "permission_id": 3
      },
      "fork": {
        "action": "fork",
        "display_name": "fork",
        "display_name_cn": "fork",
        "editable": true,
        "enabled": true,
        "permission_id": 2
      },
      "setting": {
        "action": "setting",
        "display_name": "setting",
        "display_name_cn": "Setting",
        "editable": true,
        "enabled": true,
        "permission_id": 30
      }
    },
    "role_id": "d4b6fd9af7e34b168de2fef683058f13",
    "role_name": "Project manager",
    "role_name_cn": "Project manager"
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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
