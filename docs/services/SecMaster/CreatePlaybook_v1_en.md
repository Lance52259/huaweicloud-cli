# CreatePlaybook

This API is used to create a playbook.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/playbooks`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    Workspace ID.
  --name
    required    string    body    Playbook name.
  --workspace_id
    required    string    body    Workspace ID.
  --description
    optional    string    body    Description.
```

## Examples

1. Run `hcloud SecMaster CreatePlaybook/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster CreatePlaybook/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "description": "value",
    "name": "value",
    "workspace_id": "value"
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SecMaster CreatePlaybook/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    Error code.
  message
    string    Error message.
  data.id
    string    Playbook ID.
  data.name
    string    Playbook name.
  data.description
    string    Description.
  data.create_time
    string    Time the playbook was created.
  data.update_time
    string    Time the playbook was updated.
  data.project_id
    string    Project ID.
  data.version_id
    string    Playbook version ID.
  data.enabled
    boolean    Whether to enable this feature.
  data.workspace_id
    string    Workspace ID.
  data.approve_role
    string    Reviewer role.
  data.user_role
    string    User role.
  data.edit_role
    string    Role of the editor.
  data.owner_id
    string    Owner ID.
  data.version
    string    Version No.
  data.dataclass_name
    string    Data class name.
  data.dataclass_id
    string    Data class ID.
  data.unaudited_version_id
    string    ID of the playbook version to be reviewed.
  data.reject_version_id
    string    ID of the rejected playbook version.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": 0,
  "data": {
    "approve_role": "approve",
    "create_time": "2021-01-30T23:00:00Z+0800",
    "dataclass_id": "string",
    "dataclass_name": "string",
    "description": "This is a description.",
    "edit_role": "editor",
    "enabled": true,
    "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "name": "name",
    "owner_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "reject_version_id": "string",
    "unaudited_version_id": "string",
    "update_time": "2021-01-30T23:00:00Z+0800",
    "user_role": "string",
    "version": "v1.1.1",
    "version_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "workspace_id": "string"
  },
  "message": "success"
}
```
### Error response example (HTTP 400)

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
