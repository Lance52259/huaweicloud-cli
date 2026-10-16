# ShowKeystorePermission

Querying File Permissions

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `GET /v2/keystore/permission/{{keystore_id}}/query`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --keystore_id
    required    string    path    KeyStore ID.
  --page
    required    string    query    Page number, indicating that the query starts from this page. The value of page is no less than 1.
  --page_size
    required    integer    query    **Details:**: 
    Number of records displayed on each page.
    **Constraints:**: 
    N/A
    **Value Range:**: 
    Only numbers that are 100 or less can be used.
```

## Examples

```bash
hcloud CodeArtsBuild ShowKeystorePermission --cli-profile=profileName --keystore_id=value --page=value --page_size=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    Status.
  error
    string    Error.
  result.total
    integer    Total number of items.
  result.permission_list.[N].id
    string    Permission ID.
  result.permission_list.[N].setting
    boolean    Permission for editing.
  result.permission_list.[N].delete
    boolean    Whether granted the delete permission.
  result.permission_list.[N].keystore_id
    string    File key ID.
  result.permission_list.[N].modify
    boolean    Whether granted the modification permission.
  result.permission_list.[N].usage
    boolean    Whether granted the use permission.
  result.permission_list.[N].user_name
    string    Username.
  result.permission_list.[N].is_creator
    boolean    Whether the current user is a creator.
  result.permission_list.[N].can_absent
    boolean    Can be edited or not.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error": null,
  "result": {
    "permission_list": [
      {
        "can_absent": false,
        "delete": true,
        "id": "2b0d4c2a799011efb818fa163ed0d7fd",
        "is_creator": true,
        "keystore_id": "787dd84682aa4e78947af56277422259",
        "modify": true,
        "setting": true,
        "usage": true,
        "user_name": "testUser"
      },
      {
        "can_absent": true,
        "delete": true,
        "id": "7eee02907a1d11efb818fa163ed0d7fd",
        "is_creator": false,
        "keystore_id": "787dd84682aa4e78947af56277422259",
        "modify": false,
        "setting": false,
        "usage": false,
        "user_name": "chengziyan"
      }
    ],
    "total": 2
  },
  "status": "success"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
