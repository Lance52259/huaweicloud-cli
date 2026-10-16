# UpdateStarRocksDatabaseUserPermission

This API is used to change permissions of a database account for a StarRocks instance.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/starrocks/users/permission`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type. Default value: **en-us**.
    Value:
    - **en-us**
    - **zh-cn**
  --instance_id
    required    string    path    StarRocks instance ID, which is compliant with the UUID format.
  --user_name
    required    string    body    Username of the database account.
  --databases.[N]
    optional    array<string>    body    Database list.
  --ddl
    optional    integer    body    Whether DDL permissions are granted.
    Value:
    - **0**: DDL permissions are not granted.
    - **1**: DDL permissions are granted.
  --dml
    optional    integer    body    DML permissions.
    Value:
    - **0**: read/write permission
    - **1**: read-only permission
    - **2**: read-only and configuration permissions
    - **3**: read/write and configuration permissions
```

## Examples

1. Run `hcloud GaussDB UpdateStarRocksDatabaseUserPermission --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB UpdateStarRocksDatabaseUserPermission --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "databases": [
      {}
    ],
    "ddl": 1,
    "dml": 1,
    "user_name": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB UpdateStarRocksDatabaseUserPermission --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result
    string    Request result.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": "SUCCESS"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.280292",
  "error_msg": "Invalid database username."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.280292",
  "error_msg": "Invalid database username."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
