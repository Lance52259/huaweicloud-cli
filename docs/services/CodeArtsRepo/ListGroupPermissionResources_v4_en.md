# ListGroupPermissionResources

This API is used to obtain the list of repository group permission resource points.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/groups/permissions/resources`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
