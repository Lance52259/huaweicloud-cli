# ListProductPermissionResourcesGrantedUsers

This API is used to obtain the member list in a project.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/projects/{{project_id}}/members`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
