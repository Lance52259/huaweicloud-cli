# CreateSqlserverDatabase

This API is used to create a database in a specified DB instance.

- Service: RDS (RDS)
- API Version: v3
- Request: `POST 03 /v3/{{project_id}}/instances/{{instance_id}}/database`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --instance_id
    required    string    path    Instance ID
  --name
    required    string    body    Database name
     The database name can contain 1 to 64 characters, including letters, digits, hyphens (-), and underscores (_). It cannot start or end with an RDS for SQL Server system database name.
     
     RDS for SQL Server system databases include master, msdb, model, tempdb, resource, and rdsadmin.
```

## Examples

```bash
hcloud RDS CreateSqlserverDatabase --cli-profile=profileName --project_id=value --instance_id=value --name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
