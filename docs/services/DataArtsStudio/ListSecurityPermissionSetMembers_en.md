# ListSecurityPermissionSetMembers

Querying the Member List of a Permission Set

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v1/{{project_id}}/security/permission-sets/{{permission_set_id}}/members`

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
  --limit
    optional    integer    query    limit
  --member_name
    optional    string    query    member name
  --member_type
    optional    string    query    member type,USER,USER_GROUP,WORKSPACE_ROLE
  --offset
    optional    integer    query    offset
  --order_by
    optional    string    query    Sorting parameters, CREATE_TIME, MEMBER_NAME
  --order_by_asc
    optional    boolean    query    Indicates whether to sort in ascending order
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ListSecurityPermissionSetMembers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ListSecurityPermissionSetMembers --skeleton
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
    "limit": 1,
    "member_name": "value",
    "member_type": "value",
    "offset": 1,
    "order_by": "value",
    "order_by_asc": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ListSecurityPermissionSetMembers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    total size
  permission_set_members.[N].id
    string    id
  permission_set_members.[N].permission_set_id
    string    permission set id
  permission_set_members.[N].project_id
    string    project id
  permission_set_members.[N].instance_id
    string    instance id
  permission_set_members.[N].member_type
    string    member type, USER, USER_GROUP, WORKSPACE_ROLE, CLUSTER_ROLE
  permission_set_members.[N].member_id
    string    member id
  permission_set_members.[N].member_name
    string    member name
  permission_set_members.[N].member_status
    string    member status, NORMAL, UNFINISHED
  permission_set_members.[N].workspace
    string    workspace(Required only for workspace roles)
  permission_set_members.[N].cluster_type
    string    cluster type(Required only for cluster roles), MRS, DWS, DLI
  permission_set_members.[N].cluster_id
    string    cluster id(Required only for cluster roles)
  permission_set_members.[N].cluster_name
    string    cluster name(Required only for cluster roles)
  permission_set_members.[N].create_time
    integer    create time
  permission_set_members.[N].create_user
    string    create user
  permission_set_members.[N].deadline
    integer    deadline
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "permission_set_members": [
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
