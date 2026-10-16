# DeleteStarRocksDatabaseUser

This API is used to delete a database account of a StarRocks instance.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `DELETE /v3/{{project_id}}/instances/{{instance_id}}/starrocks/users`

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
    required    string    query    Username of the database account.
```

## Examples

```bash
hcloud GaussDB DeleteStarRocksDatabaseUser --cli-profile=profileName --project_id=value --instance_id=value --user_name=value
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
