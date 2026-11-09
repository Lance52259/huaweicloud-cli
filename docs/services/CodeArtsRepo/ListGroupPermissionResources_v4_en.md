# ListGroupPermissionResources

This API is used to obtain the list of repository group permission resource points.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/groups/permissions/resources`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --scope
    optional    string    query    **Definition**
    Type of the resource created.
    **Constraints**
    - group: repository group.
    - project: project.
    - all: repository groups and projects
```

## Examples

```bash
hcloud CodeArtsRepo ListGroupPermissionResources/v4 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  use_project_permission
    boolean    **Definition**
    Whether to use the project permission.
  resources.[N].id
    integer    **Definition**
    Resource ID.
  resources.[N].name
    string    **Definition**
    Resource name.
    **Range**
    1–1,000 characters.
  resources.[N].name_cn
    string    **Definition**
    Resource name in Chinese.
    **Range**
    1–1,000 characters.
  resources.[N].resource_name_display
    string    **Definition**
    Name of the disabled resource.
    **Range**
    1–1,000 characters.
  resources.[N].resource_name_cn_display
    string    **Definition**
    Name of the disabled resource in Chinese.
    **Range**
    1–1,000 characters.
  resources.[N].path
    string    **Definition**
    Permission path.
    **Range**
    1–1,000 characters.
  resources.[N].scope
    string    **Definition**
    Resource type.
    **Range**
    1–1,000 characters.
  resources.[N].created_at
    string    **Definition**
    Creation time.
    **Range**
    1–1,000 characters.
  resources.[N].updated_at
    string    **Definition**
    Update time.
    **Range**
    1–1,000 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resources": [
    {
      "created_at": "2023-09-12T22:49:09+08:00",
      "id": 1,
      "name": "repository",
      "name_cn": "Repository",
      "path": "/codeartsrepo/repo/repository/*",
      "updated_at": "2023-09-12T22:49:09+08:00"
    },
    {
      "created_at": "2023-09-12T22:49:09+08:00",
      "id": 2,
      "name": "code",
      "name_cn": "Code",
      "path": "/codeartsrepo/repo/code/*",
      "updated_at": "2023-09-12T22:49:09+08:00"
    }
  ]
}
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
