# ListProductPermissionResourcesGrantedUsers

This API is used to obtain the member list in a project.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/projects/{{project_id}}/members`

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
  --query
    optional    string    query    **Definition**
    Member search string.
```

## Examples

```bash
hcloud CodeArtsRepo ListProductPermissionResourcesGrantedUsers/v4 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].id
    integer    **Definition**
    User ID.
  [N].name
    string    **Definition**
    Username.
    **Range**
    1–1,000 characters.
  [N].name_cn
    string    **Definition**
    Username in Chinese.
    **Range**
    1–1,000 characters.
  [N].username
    string    **Definition**
    IAM ID of the user.
    **Range**
    1–1,000 characters.
  [N].nick_name
    string    **Definition**
    User alias.
    **Range**
    1–1,000 characters.
  [N].tenant_name
    string    **Definition**
    Tenant name.
    **Range**
    1–1,000 characters.
  [N].email
    string    **Definition**
    Email address of the user.
    **Range**
    1–1,000 characters.
  [N].iam_id
    string    **Definition**
    IAM ID of the user.
    **Range**
    1–1,000 characters.
  [N].service_license_status
    integer    **Definition**
    License status.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "email": "a618e34bd5704be3ae3395dfede06041@example.com",
    "iam_id": "a618e34bd5704be3ae3395dfede06041",
    "id": 7574,
    "name": "devcloud_codehub_l00314597_01",
    "name_cn": null,
    "nick_name": "Tenant administrator",
    "service_license_status": 1,
    "tenant_name": "devcloud_codehub_l00314597_01",
    "username": "a618e34bd5704be3ae3395dfede06041"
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
