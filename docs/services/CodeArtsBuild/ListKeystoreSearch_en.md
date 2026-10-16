# ListKeystoreSearch

Querying Files of the Tenant

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `GET /v2/keystore/list`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --page
    optional    integer    query    Page number, indicating that the query starts from this page. The value of page is no less than 1.
  --page_size
    optional    integer    query    Number of items displayed on each page. The value of page_size is no more than 100.
  --search
    optional    string    query    The file name as the search query.
```

## Examples

```bash
hcloud CodeArtsBuild ListKeystoreSearch --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result.total
    number    Total number of items.
  result.keystore_list.[N].id
    string    File ID.
  result.keystore_list.[N].permission.keystore_id
    string    Keystore ID.
  result.keystore_list.[N].permission.setting
    boolean    Whether granted the configuration permission.
  result.keystore_list.[N].permission.delete
    boolean    Whether granted the delete permission.
  result.keystore_list.[N].permission.modify
    boolean    Whether granted the modification permission.
  result.keystore_list.[N].permission.usage
    boolean    Whether granted the use permission.
  result.keystore_list.[N].create_time_stamp
    string    Creation timestamp.
  result.keystore_list.[N].update_time_stamp
    string    Modification timestamp.
  result.keystore_list.[N].domain_id
    string    Tenant ID.
  result.keystore_list.[N].domain_name
    string    Tenant name.
  result.keystore_list.[N].keystore_name
    string    File name.
  result.keystore_list.[N].create_user_id
    string    File creator ID.
  result.keystore_list.[N].create_user_name
    string    File creator username.
  result.keystore_list.[N].update_user_id
    string    ID of the user who modifies the file.
  result.keystore_list.[N].update_user_name
    string    Username of the user who modifies the file.
  result.keystore_list.[N].share
    number    Whether to share the file. Once shared, all members of the tenant can use the file in CodeArts Build.
  result.keystore_list.[N].create_time
    string    Create time
  result.keystore_list.[N].update_time
    string    Update time.
  result.keystore_list.[N].description
    string    Description.
  error
    string    Returned error message.
  status
    string    Returned status information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error": null,
  "result": {
    "keystore_list": [
      {
        "create_time": "2024-9-23 17:42",
        "create_time_stamp": "1727084554",
        "create_user_id": "ae22fd035f354cfa8d82a3f1c8940446",
        "create_user_name": "testUser",
        "description": "",
        "domain_id": "60021bab32fd450aa2cb89226f425e06",
        "domain_name": "testUser",
        "id": "787dd84682aa4e78947af56277422259",
        "keystore_name": "settings1111.xml",
        "permission": {
          "can_absent": null,
          "delete": true,
          "id": null,
          "is_creator": null,
          "keystore_id": "787dd84682aa4e78947af56277422259",
          "last_update_time": null,
          "modify": true,
          "region": null,
          "setting": true,
          "usage": true,
          "user_name": null
        },
        "region": null,
        "share": 1,
        "update_time": "2024-9-23 17:42",
        "update_time_stamp": "1727084565",
        "update_user_id": "ae22fd035f354cfa8d82a3f1c8940446",
        "update_user_name": "testUser"
      }
    ],
    "total": 1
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
