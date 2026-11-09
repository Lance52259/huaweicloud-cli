# ShowProjectMemberSetting

This API is used to obtain project member settings.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/projects/{{project_id}}/member-setting`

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
```

## Examples

```bash
hcloud CodeArtsRepo ShowProjectMemberSetting/v4 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  product_id
    string    **Definition**:
    Project ID
    **Value range**:
    1–1,000 characters.
  sync_enabled
    boolean    **Definition**:
    Synchronization switch
  sync_all_role_enabled
    boolean    **Definition**:
    Switch for synchronizing all roles
  role_sync.[N].id
    integer    **Definition**
    Role record ID.
  role_sync.[N].role_id
    string    **Definition**
    Role ID.
    **Range**
    1–1,000 characters.
  role_sync.[N].role_sync_enabled
    boolean    **Definition**
    Role synchronization switch.
  role_sync.[N].role_name
    string    **Definition**
    Role name.
    **Range**
    1–1,000 characters.
  role_sync.[N].role_type
    string    **Definition**
    Role type.
    **Range**
    1–1,000 characters.
  role_sync.[N].role_chinese_name
    string    **Definition**
    Role name in Chinese.
    **Range**
    1–1,000 characters.
  role_sync.[N].created_at
    string    **Definition**
    Creation time.
    **Range**
    1–1,000 characters.
  role_sync.[N].updated_at
    string    **Definition**
    Update time.
    **Range**
    1–1,000 characters.
```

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
