# ListSecurityRoleActions

This API is used to query the permissions of a role on a group of databases and tables.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v1/{{project_id}}/security/permission-sets/datasource/role/batch-actions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    workspace message
  --cluster_id
    required    string    body    Cluster ID
  --database_names.[N]
    required    array<string>    body    Database name
  --datasource_type
    required    string    body    Data source type, which is **Hive**.
  --parent_permission_set_id
    required    string    body    Parent permission set ID
  --column_names.[N]
    optional    array<string>    body    Names of data fields
  --schemas.[N]
    optional    array<string>    body    Names of schemas
  --table_names.[N]
    optional    array<string>    body    Names of tables
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ListSecurityRoleActions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ListSecurityRoleActions --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cluster_id": "string",
    "column_names": [
      {}
    ],
    "database_names": [
      {}
    ],
    "datasource_type": "HIVE",
    "parent_permission_set_id": "string",
    "schemas": [
      {}
    ],
    "table_names": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ListSecurityRoleActions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
