# ShowWorkspace

This API is used to query details about a workspace, such as the workspace name and description.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    Workspace ID.
```

## Examples

```bash
hcloud SecMaster ShowWorkspace/v1 --cli-profile=profileName --project_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  workspace.id
    string    Workspace ID.
  workspace.create_time
    string    Creation time.
  workspace.update_time
    string    Update time.
  workspace.name
    string    Workspace name.
  workspace.description
    string    Workspace description.
  workspace.creator_id
    string    Creator ID.
  workspace.creator_name
    string    Creator name.
  workspace.modifier_id
    string    Modifier ID.
  workspace.modifier_name
    string    Modifier name.
  workspace.project_id
    string    Project ID.
  workspace.project_name
    string    Project name.
  workspace.domain_id
    string    Tenant ID.
  workspace.domain_name
    string    Tenant name.
  workspace.enterprise_project_id
    string    Enterprise project ID.
  workspace.enterprise_project_name
    string    Enterprise project name.
  workspace.is_view
    boolean    Whether the workspace is a workspace view.
  workspace.region_id
    string    Region ID.
  workspace.view_bind_id
    string    ID of the workspace associated with the view.
  workspace.view_bind_name
    string    Name of the workspace associated with the view.
  workspace.workspace_agency_list.[N].project_id
    string    ID of the project the workspace agency belongs to.
  workspace.workspace_agency_list.[N].id
    string    Workspace agency ID.
  workspace.workspace_agency_list.[N].name
    string    Workspace agency name.
  workspace.workspace_agency_list.[N].region_id
    string    ID of the region the workspace agency belongs to.
  workspace.workspace_agency_list.[N].workspace_attribution
    string    **THIS_ACCOUNT**: The workspace belongs to the current account; **CROSS_ACCOUNT**: The workspace is accessible across different accounts.
  workspace.workspace_agency_list.[N].agency_version
    string    Agency version.
  workspace.workspace_agency_list.[N].domain_id
    string    ID of the delegation account.
  workspace.workspace_agency_list.[N].domain_name
    string    Name of the delegation account.
  workspace.workspace_agency_list.[N].iam_agency_id
    string    IAM agency ID.
  workspace.workspace_agency_list.[N].iam_agency_name
    string    IAM agency name.
  workspace.workspace_agency_list.[N].resource_spec_code.[N]
    array<string>    Resource specification code.
  workspace.workspace_agency_list.[N].selected
    boolean    Whether the workspace is selected for an agency view.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "workspace": {
    "create_time": "2024-07-02T09:25:17Z+0800",
    "creator_id": "b4*****************************46a",
    "creator_name": "l0******",
    "description": "my workspace",
    "domain_id": "ac*****************************bf4",
    "domain_name": "scc****09",
    "enterprise_project_id": "",
    "enterprise_project_name": "",
    "id": "39*************bf",
    "is_view": false,
    "modifier_id": "",
    "modifier_name": "",
    "name": "workspaceName",
    "project_id": "15**************************da6",
    "project_name": "project_name",
    "region_id": "region_id",
    "update_time": "2024-07-02T09:25:17Z+0800",
    "view_bind_id": "",
    "view_bind_name": "",
    "workspace_agency_list": []
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "SecMaster.20011001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "SecMaster.20011001",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
