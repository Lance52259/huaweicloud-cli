# CreateWorkspace

Before using the baseline inspection, alert management, security analysis, and security orchestration in SecMaster, you need to create at least one workspace first. You can use workspaces to group your resources by application scenario. This will make security operations more efficient.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --name
    required    string    body    Workspace name.
  --project_name
    required    string    body    Project name.
  --region_id
    required    string    body    Region ID.
  --description
    optional    string    body    Workspace description.
  --enterprise_project_id
    optional    string    body    enterprise project id
  --enterprise_project_name
    optional    string    body    enterprise project name
  --is_view
    optional    boolean    body    Whether the workspace is a workspace view.
  --tags.[N].key
    optional    string    body    Tag key.
  --tags.[N].value
    optional    string    body    Tag value.
  --view_bind_id
    optional    string    body    ID of the workspace associated with the view.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster CreateWorkspace/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster CreateWorkspace/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "description of workspace",
    "enterprise_project_id": "enterprise_project_id",
    "enterprise_project_name": "enterprise_project_name",
    "is_view": true,
    "name": "workspaceName",
    "project_name": "cn-north-4",
    "region_id": "cn-north-4",
    "tags": [
      {
        "key": "tag_key",
        "value": "tag_value"
      }
    ],
    "view_bind_id": "362*******************cv651"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster CreateWorkspace/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Workspace ID.
  create_time
    string    Creation time.
  update_time
    string    Update time.
  name
    string    Workspace name.
  description
    string    Workspace description.
  creator_id
    string    Creator ID.
  creator_name
    string    Creator name.
  modifier_id
    string    Modifier ID.
  modifier_name
    string    Modifier name.
  project_id
    string    Project ID.
  project_name
    string    Project name.
  domain_id
    string    Tenant ID.
  domain_name
    string    Tenant name.
  enterprise_project_id
    string    Enterprise project ID.
  enterprise_project_name
    string    Enterprise project name.
  is_view
    boolean    Whether the workspace is a workspace view.
  region_id
    string    Region ID.
  view_bind_id
    string    ID of the workspace associated with the view.
  view_bind_name
    string    Name of the workspace associated with the view.
  workspace_agency_list.[N].project_id
    string    ID of the project the workspace agency belongs to.
  workspace_agency_list.[N].id
    string    Workspace agency ID.
  workspace_agency_list.[N].name
    string    Workspace agency name.
  workspace_agency_list.[N].region_id
    string    ID of the region the workspace agency belongs to.
  workspace_agency_list.[N].workspace_attribution
    string    **THIS_ACCOUNT**: The workspace belongs to the current account; **CROSS_ACCOUNT**: The workspace is accessible across different accounts.
  workspace_agency_list.[N].agency_version
    string    Agency version.
  workspace_agency_list.[N].domain_id
    string    ID of the delegation account.
  workspace_agency_list.[N].domain_name
    string    Name of the delegation account.
  workspace_agency_list.[N].iam_agency_id
    string    IAM agency ID.
  workspace_agency_list.[N].iam_agency_name
    string    IAM agency name.
  workspace_agency_list.[N].resource_spec_code.[N]
    array<string>    Resource specification code.
  workspace_agency_list.[N].selected
    boolean    Whether the workspace is selected for an agency view.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": "2024-07-02T09:25:17Z+0800",
  "creator_id": "b4*****************************46a",
  "creator_name": "l0******",
  "description": "description of workspace",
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
