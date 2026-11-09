# CreateSecurityPermissionSetMember

Adding a Permission Set Member

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v1/{{project_id}}/security/permission-sets/{{permission_set_id}}/members`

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
  --auto_sync
    optional    boolean    body    Indicates whether to automatically trigger synchronization. The default value is false.
  --member_id
    optional    string    body    member id
  --member_name
    optional    string    body    member name
  --member_type
    optional    string    body    member type, USER, USER_GROUP, WORKSPACE_ROLE
  --workspace
    optional    string    body    workspace
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio CreateSecurityPermissionSetMember --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio CreateSecurityPermissionSetMember --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "auto_sync": true,
    "member_id": "string",
    "member_name": "string",
    "member_type": "USER",
    "workspace": "string"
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
hcloud DataArtsStudio CreateSecurityPermissionSetMember --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    id
  permission_set_id
    string    permission set id
  project_id
    string    project id
  instance_id
    string    instance id
  member_type
    string    member type, USER, USER_GROUP, WORKSPACE_ROLE, CLUSTER_ROLE
  member_id
    string    member id
  member_name
    string    member name
  member_status
    string    member status, NORMAL, UNFINISHED
  workspace
    string    workspace(Required only for workspace roles)
  cluster_type
    string    cluster type(Required only for cluster roles), MRS, DWS, DLI
  cluster_id
    string    cluster id(Required only for cluster roles)
  cluster_name
    string    cluster name(Required only for cluster roles)
  create_time
    integer    create time
  create_user
    string    create user
  deadline
    integer    deadline
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cluster_id": null,
  "cluster_name": null,
  "cluster_type": null,
  "create_time": 1698204793000,
  "create_user": "ei_dayu_y00321344_01",
  "deadline": null,
  "id": "d9ff4b06db43e3d4f81de1e60077a480",
  "instance_id": "dd97167b873d4a79b2aad54d4370a3bc",
  "member_id": "b43927a45a514e93ba70524b28923500",
  "member_name": "common_user",
  "member_status": "NORMAL",
  "member_type": "USER",
  "permission_set_id": "fea96c90024711b8bf8d6886407b814b",
  "project_id": "0833a5737480d53b2f25c010dc1a7b88",
  "workspace": null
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
