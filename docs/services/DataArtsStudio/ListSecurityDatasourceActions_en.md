# ListSecurityDatasourceActions

This API is used to query data operations.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v1/{{project_id}}/security/permission-sets/datasource/actions`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    workspace message
  --cluster_id
    required    string    query    Cluster ID. For details about how to obtain the cluster ID, see [Querying Information About a Data Connection](ShowDataconnection.xml).
    * This parameter is mandatory for Hive and GaussDB(DWS) and not required for DLI.
  --datasource_type
    required    string    query    Data source type.
    * Hive
    * GaussDB(DWS)
    * DLI
  --parent_permission_set_id
    required    string    query    Parent permission set ID. For details about how to obtain the ID, see [Querying the Permission Set List](ListSecurityPermissionSets.xml).
    Note:
    * If the value of this parameter is set to **0**, all database tables can be queried.
    * If the value is the ID of the parent permission set, the query is performed based on the permissions in the parent permission set.
  --column_name
    optional    string    query    Data field name
  --database_name
    optional    string    query    Database name.
    `Note: This parameter cannot be used together with **url**.`
  --schema_name
    optional    string    query    Schema name
  --table_name
    optional    string    query    Table name
  --url
    optional    string    query    URL name.
    `Note: This parameter cannot be used together with **database_name**.`
```

## Examples

1. Run `hcloud DataArtsStudio ListSecurityDatasourceActions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ListSecurityDatasourceActions --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_id": "value",
    "column_name": "value",
    "database_name": "value",
    "datasource_type": "value",
    "parent_permission_set_id": "value",
    "schema_name": "value",
    "table_name": "value",
    "url": "value"
  }
}
```

```bash
hcloud DataArtsStudio ListSecurityDatasourceActions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  permission_actions.[N]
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
  "permission_actions": [
    "ALL",
    "SELECT",
    "UPDATE",
    "CREATE",
    "DROP",
    "ALTER",
    "INDEX",
    "READ",
    "WRITE"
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
