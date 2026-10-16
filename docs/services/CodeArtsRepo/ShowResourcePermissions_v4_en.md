# ShowResourcePermissions

This API is used to obtain the permission matrix of a specified permission resource in the code group.
Note:
(a) Permission resource: an object that requires authentication in CodeArts Repo. Permission resources at the code group level: code group, repository, code, member, tag, MR and CR, and label. <Action + Permission resource > is a permission point. For example, create a repository, download code, and add a member. Permission point is the basic unit of CodeArts Repo authentication.
(b) Permission matrix: records the association between a role and permission points, that is, both the permissions a role has and those it lacks.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/groups/{{group_id}}/permissions-resources/{{resource_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud CodeArtsRepo ShowResourcePermissions/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ShowResourcePermissions/v4 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud CodeArtsRepo ShowResourcePermissions/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
