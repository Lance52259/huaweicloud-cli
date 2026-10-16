# ListDatastores

This API is used to query the version information of a specified DB engine.

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/datastores/{{database_name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --database_name
    required    string    path    DB engine. Its value can be any of the following and is case-insensitive:
     **MySQL**
     **PostgreSQL**
     **SQLServer**
     **MariaDB**
```

## Examples

```bash
hcloud RDS ListDatastores --cli-profile=profileName --project_id=value --database_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "dataStores": [
    {
      "id": "87620726-6802-46c0-9028-a8785e1f1921",
      "name": "8.0.21"
    },
    {
      "id": "87620726-6802-46c0-9028-a8785e1f1922",
      "name": "5.7.33"
    },
    {
      "id": "e8a8b8cc-63f8-4fb5-8d4a-24c502317a62",
      "name": "5.6.51"
    }
  ]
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
