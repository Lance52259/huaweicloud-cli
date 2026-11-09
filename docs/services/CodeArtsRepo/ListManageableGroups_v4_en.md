# ListManageableGroups

This API is used to obtain the list of repository groups that the current user has management permissions for in a project.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/{{project_id}}/manageable-groups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    **Definition**
    Number of returned records.
  --offset
    optional    integer    query    **Definition**
    Offset, which starts from 0.
  --scope
    optional    string    query    **Definition**
    Create resource types.
    **Constraints**
    - group: indicates a repository group.
    - repository: indicates a repository.
```

## Examples

```bash
hcloud CodeArtsRepo ListManageableGroups/v4 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].full_name
    string    **Definition**
    Repository group full name.
  [N].id
    integer    **Definition**
    Repository group ID.
  [N].name
    string    **Definition**
    Repository group name.
    **Range**
    A maximum of 256 characters.
  [N].full_path
    string    **Definition**
    Full path.
    **Range**
    A maximum of 1,000 characters.
  [N].path
    string    **Definition**
    Path.
    **Range**
    A maximum of 1,000 characters.
  [N].visibility
    string    **Definition**
    Visibility.
    **Range**
    **private** or **public**.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "full_name": " TG2 / dmz1",
    "id": 2111688350,
    "name": "dmz1"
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
  "error_msg": "Group Not Found. Group Not Found"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
