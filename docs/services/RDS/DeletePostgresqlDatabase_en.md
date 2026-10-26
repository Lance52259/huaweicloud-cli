# DeletePostgresqlDatabase

This API is used to delete a database.

- Service: RDS (RDS)
- API Version: v3
- Request: `DELETE 02 /v3/{{project_id}}/instances/{{instance_id}}/database/{{db_name}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --db_name
    required    string    path    Name of the database to be deleted
  --instance_id
    required    string    path    Instance ID
```

## Examples

```bash
hcloud RDS DeletePostgresqlDatabase --cli-profile=profileName --project_id=value --db_name=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resp": "successful"
}
```
### Error response example (HTTP default)

```json
{
  "error_code": "DBS.200022",
  "error_msg": "The DB instance name already exists."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
