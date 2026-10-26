# ListSecurityPermissionSets

Querying the Permission Set List

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v1/{{project_id}}/security/permission-sets`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    workspace message
  --datasource_type
    optional    string    query    datasource type,HIVE
  --limit
    optional    integer    query    limit
  --manager_id
    optional    string    query    manager id
  --manager_name
    optional    string    query    manager name
  --manager_type
    optional    string    query    manager type,USER,USER_GROUP
  --name
    optional    string    query    name
  --offset
    optional    integer    query    offset
  --order_by
    optional    string    query    Sorting parameters, NAME,CREATE_TIME,UPDATE_TIME
  --order_by_asc
    optional    boolean    query    Indicates whether to sort in ascending order
  --parent_id
    optional    string    query    parent permission set id
  --sync_status
    optional    string    query    sync status,UNKNOWN,NOT_SYNC,SYNCING,SYNC_SUCCESS,SYNC_FAIL
  --type_filter
    optional    string    query    permission set type filtering,TOP_PERMISSION_SET,SUB_PERMISSION_SET,ALL_PERMISSION_SET
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ListSecurityPermissionSets --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ListSecurityPermissionSets --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "datasource_type": "value",
    "limit": 1,
    "manager_id": "value",
    "manager_name": "value",
    "manager_type": "value",
    "name": "value",
    "offset": 1,
    "order_by": "value",
    "order_by_asc": true,
    "parent_id": "value",
    "sync_status": "value",
    "type_filter": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ListSecurityPermissionSets --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    total size
  permission_sets.[N].id
    string    id
  permission_sets.[N].parent_id
    string    parent permission set id
  permission_sets.[N].name
    string    name
  permission_sets.[N].description
    string    description
  permission_sets.[N].type
    string    permission set type, COMMON, MRS_MANAGED
  permission_sets.[N].managed_cluster_id
    string    cluster id for managed role（required only for the managed permission set）
  permission_sets.[N].managed_cluster_name
    string    cluster name for managed role（required only for the managed permission set）
  permission_sets.[N].project_id
    string    project id
  permission_sets.[N].domain_id
    string    domain id
  permission_sets.[N].instance_id
    string    instance id
  permission_sets.[N].manager_id
    string    manager id
  permission_sets.[N].manager_name
    string    manager name
  permission_sets.[N].manager_type
    string    manager type
  permission_sets.[N].datasource_type
    string    datasource type
  permission_sets.[N].sync_status
    string    sync status,UNKNOWN,NOT_SYNC,SYNCING,SYNC_SUCCESS,SYNC_FAIL
  permission_sets.[N].sync_msg
    string    sync message
  permission_sets.[N].sync_time
    integer    sync time
  permission_sets.[N].create_time
    integer    create time
  permission_sets.[N].create_user
    string    create user
  permission_sets.[N].update_time
    integer    update time
  permission_sets.[N].update_user
    string    update user
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "permission_sets": [
    {
      "create_time": 1698202688000,
      "create_user": "ei_dayu_y00321344_01",
      "data_connections": null,
      "datasource_type": null,
      "description": "test permission set",
      "domain_id": "0833a5736980d53b0f22c0102ffcbfc0",
      "id": "fea96c90024711b8bf8d6886407b814b",
      "instance_id": "dd97167b873d4a79b2aad54d4370a3bc",
      "managed_cluster_id": null,
      "managed_cluster_name": null,
      "manager_id": "b43927a45a514e93ba70524b28923500",
      "manager_name": "common_user",
      "manager_type": "USER",
      "name": "test_permission_set",
      "parent_id": "0",
      "project_id": "0833a5737480d53b2f25c010dc1a7b88",
      "sync_msg": null,
      "sync_status": "NOT_SYNC",
      "sync_time": null,
      "type": "COMMON",
      "update_time": 1698202688000,
      "update_user": "ei_dayu_y00321344_01"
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
