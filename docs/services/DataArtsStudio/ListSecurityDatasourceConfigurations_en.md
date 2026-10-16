# ListSecurityDatasourceConfigurations

This API is used to query the permissions available for a data source.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v1/{{project_id}}/security/permission-sets/datasource/configurations`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    workspace message
```

## Examples

```bash
hcloud DataArtsStudio ListSecurityDatasourceConfigurations --cli-profile=profileName --project_id=value --workspace=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  configurations.[N].datasource_type
    string    Data source type
  configurations.[N].permission_types.[N]
    array<string>    Permission type.
      * `ALLOW` - Allows access to resources.
  configurations.[N].permission_actions.[N]
    array<string>    Permission operation types supported for the Hive data source.
      * `ALL` - permission for all operations
      * `SELECT` - query permission
      * `UPDATE` - update permission
      * `CREATE` - creation permission
      * `DROP` - permission for drop operations
      * `ALTER` - permission for alteration operations
      * `INDEX` - permission for indexing operations
      * `READ` - read permission
      * `WRITE` - write permission
    Permission operation types supported for the DLI data source.
      * `SELECT` - query permission
      * `DROP` - permission for drop operations
      * `ALTER` - permission for alteration operations
      * `INSERT` - permission for inserting data
      * `CREATE_TABLE` - permission for creating tables
    Permission operation types supported for the GaussDB(DWS) data source.
      * `ALL` - permission for all operations
      * `SELECT` - query permission
      * `UPDATE` - update permission
      * `DROP` - permission for drop operations
      * `ALTER` - permission for alteration operations
      * `INSERT` - permission for inserting data
      * `CREATE_TABLE` - permission for creating tables
      * `DELETE` - permission for deleting data
      * `CREATE_SCHEMA` - permission for creating schemas
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "configurations": [
    {
      "datasource_type": "HIVE",
      "permission_actions": [
        "ALL",
        "SELECT",
        "UPDATE"
      ],
      "permission_types": [
        "ALLOW"
      ]
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
