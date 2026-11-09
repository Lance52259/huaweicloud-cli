# UpdateHostGroupPermissions

This API is used to modify the permission matrix of a host cluster by ID.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `PUT /v2/host-groups/{{group_id}}/permissions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --group_id
    required    string    path    Host cluster ID
  --permission_name
    required    string    body    Permission name. can_view, can_edit, can_delete, can_add_host, can_manage, and can_copy.
  --permission_value
    required    boolean    body    true: Authorized. false: Not authorized.
  --project_id
    required    string    body    Project ID
  --role_id
    required    string    body    Role ID
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsDeploy UpdateHostGroupPermissions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsDeploy UpdateHostGroupPermissions --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "permission_name": "can_view",
    "permission_value": false,
    "project_id": "9dfd52fcde9940948318f4cf3eba7e33",
    "role_id": "ca50eb2c62ac4290bd71a52e9b6fddae"
  },
  "path": {
    "group_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsDeploy UpdateHostGroupPermissions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  region
    string    Region information
  role_id
    string    Role ID
  devuc_role_id_list.[N]
    array<string>    Role ID list
  name
    string    Role name
  group_id
    string    Host cluster ID
  can_view
    boolean    Whether you have the view permission
  can_edit
    boolean    Whether you have the edit permission
  can_delete
    boolean    Whether you have the delete permission
  can_add_host
    boolean    Whether you have the permission to add hosts
  can_manage
    boolean    Whether you can manage permissions
  can_copy
    boolean    Whether you have the permission to clone permissions
  create_time
    string    Creation time
  update_time
    string    Modification time
  role_type
    string    Role type. project-customized: Custom roles. template-project-customized: System-defined roles. template-customized-inst: System roles. cluster-creator: Cluster creator. project_admin: Project creator.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "can_add_host": true,
  "can_copy": true,
  "can_delete": true,
  "can_edit": true,
  "can_manage": true,
  "can_view": true,
  "create_time": null,
  "devuc_role_id_list": null,
  "group_id": "2a8c2da888c04a5eaff10d0787c90ea4",
  "name": null,
  "region": "region",
  "role_id": "0",
  "role_type": "cluster-creator",
  "update_time": null
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
