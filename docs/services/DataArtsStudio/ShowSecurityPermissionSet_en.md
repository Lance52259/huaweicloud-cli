# ShowSecurityPermissionSet

Querying Permission Sets

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v1/{{project_id}}/security/permission-sets/{{permission_set_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    workspace message
  --permission_set_id
    required    string    path    permission set id
```

## Examples

```bash
hcloud DataArtsStudio ShowSecurityPermissionSet --cli-profile=profileName --project_id=value --workspace=value --permission_set_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
