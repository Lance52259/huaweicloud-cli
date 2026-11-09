# UpdateSecurityPermissionSet

Update Permission Set

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/security/permission-sets/{{permission_set_id}}`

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
  --description
    optional    string    body    description
  --managed_cluster_id
    optional    string    body    cluster id for managed role（required only for the managed permission set）
  --managed_cluster_name
    optional    string    body    cluster name for managed role（required only for the managed permission set）
  --managed_role_name
    optional    string    body    managed role name （required only for the managed permission set）
  --manager_id
    optional    string    body    manager id
  --manager_name
    optional    string    body    manager name
  --manager_type
    optional    string    body    manager type, User/User Group, USER, USER_GROUP
  --name
    optional    string    body    name
  --parent_id
    optional    string    body    parent permission set id
  --type
    optional    string    body    permission set type, COMMON, MRS_MANAGED
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio UpdateSecurityPermissionSet --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio UpdateSecurityPermissionSet --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "string",
    "managed_cluster_id": "string",
    "managed_cluster_name": "string",
    "managed_role_name": "string",
    "manager_id": "string",
    "manager_name": "string",
    "manager_type": "USER",
    "name": "string",
    "parent_id": "string",
    "type": "COMMON"
  },
  "path": {
    "permission_set_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio UpdateSecurityPermissionSet --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    id
  parent_id
    string    parent permission set id
  name
    string    name
  description
    string    description
  type
    string    permission set type, COMMON, MRS_MANAGED
  managed_cluster_id
    string    cluster id for managed role（required only for the managed permission set）
  managed_cluster_name
    string    cluster name for managed role（required only for the managed permission set）
  project_id
    string    project id
  domain_id
    string    domain id
  instance_id
    string    instance id
  manager_id
    string    manager id
  manager_name
    string    manager name
  manager_type
    string    manager type
  datasource_type
    string    datasource type
  sync_status
    string    sync status,UNKNOWN,NOT_SYNC,SYNCING,SYNC_SUCCESS,SYNC_FAIL
  sync_msg
    string    sync message
  sync_time
    integer    sync time
  create_time
    integer    create time
  create_user
    string    create user
  update_time
    integer    update time
  update_user
    string    update user
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": 1698202688247,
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
  "update_time": 1698202688247,
  "update_user": "ei_dayu_y00321344_01"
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
