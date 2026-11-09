# UpdatePlaybook

This API is used to modify a playbook.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/playbooks/{{playbook_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --playbook_id
    required    string    path    Playbook ID.
  --workspace_id
    required    string    path    Workspace ID.
  --active_version_id
    optional    string    body    ID of the enabled playbook version.
  --description
    optional    string    body    Description.
  --enabled
    optional    boolean    body    Whether to enable this feature.
  --name
    optional    string    body    Playbook name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster UpdatePlaybook/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster UpdatePlaybook/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "active_version_id": "active_version_id",
    "description": "This is a description.",
    "enabled": true,
    "name": "Name."
  },
  "path": {
    "playbook_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster UpdatePlaybook/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
