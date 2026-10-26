# ListSecurityPermissionSetPermissions

Querying the Permission List of a Permission Set

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v1/{{project_id}}/security/permission-sets/{{permission_set_id}}/permissions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    workspace message
  --permission_set_id
    required    string    path    permission set id
  --cluster_id
    optional    string    query    cluster id
  --cluster_name
    optional    string    query    cluster name
  --column_name
    optional    string    query    column name
  --database_name
    optional    string    query    database name
  --datasource_type
    optional    string    query    datasource type,HIVE
  --limit
    optional    integer    query    limit
  --offset
    optional    integer    query    offset
  --order_by
    optional    string    query    Sorting parameters, CLUSTER_NAME, DATABASE_NAME
  --order_by_asc
    optional    boolean    query    Indicates whether to sort in ascending order
  --permission_action
    optional    string    query    permission action,ALL,SELECT,UPDATE,CREATE,DROP,ALTER,INDEX,LOCK,READ,WRITE
  --permission_type
    optional    string    query    permission type,DENY,ALLOW
  --sync_status
    optional    string    query    sync status,UNKNOWN,NOT_SYNC,SYNCING,SYNC_SUCCESS,SYNC_FAIL
  --table_name
    optional    string    query    table name
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ListSecurityPermissionSetPermissions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ListSecurityPermissionSetPermissions --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "permission_set_id": "value",
    "project_id": "value"
  },
  "query": {
    "cluster_id": "value",
    "cluster_name": "value",
    "column_name": "value",
    "database_name": "value",
    "datasource_type": "value",
    "limit": 1,
    "offset": 1,
    "order_by": "value",
    "order_by_asc": true,
    "permission_action": "value",
    "permission_type": "value",
    "sync_status": "value",
    "table_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ListSecurityPermissionSetPermissions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    total size
  permissions.[N].id
    string    id
  permissions.[N].permission_set_id
    string    permission set id
  permissions.[N].project_id
    string    project id
  permissions.[N].instance_id
    string    instance id
  permissions.[N].permission_type
    string    permission type, DENY, ALLOW
  permissions.[N].permission_action
    string    permission action
  permissions.[N].permission_actions.[N]
    array<string>    permission action,ALL,SELECT,UPDATE,CREATE,DROP,ALTER,INDEX,LOCK,READ,WRITE
  permissions.[N].permission_action_code
    integer    permission action code
  permissions.[N].cluster_id
    string    cluster id
  permissions.[N].cluster_name
    string    cluster name
  permissions.[N].datasource_type
    string    datasource type, HIVE
  permissions.[N].database_name
    string    database name
  permissions.[N].schema_name
    string    schema name
  permissions.[N].namespace
    string    namespace
  permissions.[N].table_name
    string    table name
  permissions.[N].column_name
    string    column name
  permissions.[N].row_level_security
    string    row level security
  permissions.[N].sync_status
    string    sync status,UNKNOWN,NOT_SYNC,SYNCING,SYNC_SUCCESS,SYNC_FAIL
  permissions.[N].sync_msg
    string    sync message
  permissions.[N].url
    string    URL
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "permissions": [
    {
      "cluster_id": "4367f185-79d4-41ae-afd5-54d55176aa68",
      "cluster_name": "mrs_3x_autotest_do_not_del",
      "column_name": "*",
      "database_name": "default",
      "datasource_type": "HIVE",
      "id": "511fe36e2cc0e33a094a8bdaa4b73e55",
      "instance_id": "dd97167b873d4a79b2aad54d4370a3bc",
      "namespace": null,
      "permission_action": "SELECT",
      "permission_action_code": 2,
      "permission_actions": [
        "SELECT"
      ],
      "permission_set_id": "fea96c90024711b8bf8d6886407b814b",
      "permission_type": "ALLOW",
      "project_id": "0833a5737480d53b2f25c010dc1a7b88",
      "row_level_security": null,
      "schema_name": null,
      "sync_msg": null,
      "sync_status": "NOT_SYNC",
      "table_name": "*",
      "url": null
    }
  ],
  "total": 1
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
