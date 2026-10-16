# ListEnvironmentPermissions

This API is used to query environment permissions.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `GET /v2/applications/{{application_id}}/environments/{{environment_id}}/permissions`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --application_id
    required    string    path    Application ID
  --environment_id
    required    string    path    Environment ID
```

## Examples

```bash
hcloud CodeArtsDeploy ListEnvironmentPermissions --cli-profile=profileName --application_id=value --environment_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  [N].id
    integer    Permission ID
  [N].role_id
    string    Role ID
  [N].devuc_role_id_list.[N]
    array<string>    Role ID list
  [N].role_type
    string    Role type. environment-creator: Environment creator. project: Project administrator. template-customized-inst: System roles. template-project-customized and project-customized: Custom roles.
  [N].name
    string    Role name
  [N].region
    string    Region information
  [N].environment_id
    string    Environment ID
  [N].can_view
    boolean    Whether you have the view permission
  [N].can_edit
    boolean    Whether you have the edit permission
  [N].can_delete
    boolean    Whether you have the delete permission
  [N].can_deploy
    boolean    Whether you have the deploy permission
  [N].can_manage
    boolean    Whether you can manage permissions
  [N].create_time
    string    Creation time
  [N].update_time
    string    Modification time
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "can_delete": true,
    "can_deploy": true,
    "can_edit": true,
    "can_manage": true,
    "can_view": true,
    "create_time": "2024-06-21 17:23:55.0",
    "devuc_role_id_list": null,
    "environment_id": "be3e9690d6f64b23b54e79cd02c4b156",
    "id": 99213234,
    "name": "Environment creator",
    "region": "region",
    "role_id": "0",
    "role_type": "environment-creator",
    "update_time": "2024-06-21 17:23:55.0"
  },
  {
    "can_delete": true,
    "can_deploy": true,
    "can_edit": true,
    "can_manage": true,
    "can_view": true,
    "create_time": "2024-06-21 17:23:55.0",
    "devuc_role_id_list": null,
    "environment_id": "be3e9690d6f64b23b54e79cd02c4b156",
    "id": 99213235,
    "name": "Project admin",
    "region": "region",
    "role_id": "a2e65d2647574f8491cac659a0249d24",
    "role_type": "project",
    "update_time": "2024-06-21 17:23:55.0"
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
