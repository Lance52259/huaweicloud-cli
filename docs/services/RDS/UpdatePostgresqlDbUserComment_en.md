# UpdatePostgresqlDbUserComment

This API is used to modify the remarks of a database account.

- Service: RDS (RDS)
- API Version: v3
- Request: `PUT 02 /v3/{{project_id}}/instances/{{instance_id}}/db-users/{{user_name}}/comment`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --user_name
    required    string    path    Database username.
  --comment
    optional    string    body    Remarks of the database account.
```

## Examples

```bash
hcloud RDS UpdatePostgresqlDbUserComment --cli-profile=profileName --project_id=value --instance_id=value --user_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 202)

```json
{
  "resp": "successful"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
