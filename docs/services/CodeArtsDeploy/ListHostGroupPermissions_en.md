# ListHostGroupPermissions

This API is used to query the permission matrix of a host cluster by ID.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `GET /v2/host-groups/{{group_id}}/permissions`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --group_id
    required    string    path    Host cluster ID
```

## Examples

```bash
hcloud CodeArtsDeploy ListHostGroupPermissions --cli-profile=profileName --group_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  [N].region
    string    Region information
  [N].role_id
    string    Role ID
  [N].devuc_role_id_list.[N]
    array<string>    Role ID list
  [N].name
    string    Role name
  [N].group_id
    string    Host cluster ID
  [N].can_view
    boolean    Whether you have the view permission
  [N].can_edit
    boolean    Whether you have the edit permission
  [N].can_delete
    boolean    Whether you have the delete permission
  [N].can_add_host
    boolean    Whether you have the permission to add hosts
  [N].can_manage
    boolean    Whether you can manage permissions
  [N].can_copy
    boolean    Whether you have the permission to clone permissions
  [N].create_time
    string    Creation time
  [N].update_time
    string    Modification time
  [N].role_type
    string    Role type. project-customized: Custom roles. template-project-customized: System-defined roles. template-customized-inst: System roles. cluster-creator: Cluster creator. project_admin: Project creator.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "can_add_host": true,
    "can_copy": true,
    "can_delete": true,
    "can_edit": true,
    "can_manage": true,
    "can_view": true,
    "create_time": "2024-05-31 14:32:59.0",
    "devuc_role_id_list": null,
    "group_id": "2a8c2da888c04a5eaff10d0787c90ea4",
    "name": "Host cluster creator",
    "region": "region",
    "role_id": "0",
    "role_type": "cluster-creator",
    "update_time": "2024-05-31 14:32:59.0"
  },
  {
    "can_add_host": true,
    "can_copy": true,
    "can_delete": true,
    "can_edit": true,
    "can_manage": true,
    "can_view": true,
    "create_time": "2024-05-31 14:32:59.0",
    "devuc_role_id_list": null,
    "group_id": "2a8c2da888c04a5eaff10d0787c90ea4",
    "name": "Project admin",
    "region": "region",
    "role_id": "a2e65d2647574f8491cac659a0249d24",
    "role_type": "project",
    "update_time": "2024-05-31 14:32:59.0"
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
