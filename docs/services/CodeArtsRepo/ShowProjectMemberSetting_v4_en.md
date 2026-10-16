# ShowProjectMemberSetting

This API is used to obtain project member settings.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/projects/{{project_id}}/member-setting`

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
```

## Examples

```bash
hcloud CodeArtsRepo ShowProjectMemberSetting/v4 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "product_id": "66d26441a9a24158af9db7603f1e0937",
  "role_sync": [
    {
      "created_at": 1745289920273,
      "id": 11588179,
      "role_chinese_name": "Project manager",
      "role_id": "d4b6fd9af7e34b168de2fef683058f13",
      "role_name": "Project manager",
      "role_sync_enabled": true,
      "role_type": "template-customized-inst",
      "updated_at": 1745289920273
    },
    {
      "created_at": 1745289920268,
      "id": 11588178,
      "role_chinese_name": "Product manager",
      "role_id": "f7b9f99aa0d94dc595aef01d2ed661a9",
      "role_name": "Product manager",
      "role_sync_enabled": false,
      "role_type": "template-customized-inst",
      "updated_at": 1745289920268
    }
  ],
  "sync_enabled": true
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
### Error response example (HTTP 404)

```json
{
  "error_code": "CH.004404",
  "error_msg": "Group Not Found. Group Not Found"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
