# ListWorkspaces

This API is used to query the workspace list. You can filter workspaces by workspace name, workspace description, and creation time.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    required    integer    query    Number of records displayed on each page.
  --offset
    required    integer    query    Offset.
    An offset specifies the start position of the record to be returned. The value must be a number no less than 0.
  --create_time_end
    optional    string    query    Creation end time, for example, 2024-04-2T16:08:09Z+0800.
  --create_time_start
    optional    string    query    Creation start time, for example, 2024-04-26T16:08:09Z+0800.
  --description
    optional    string    query    Search by description.
  --enterprise_project_id
    optional    string    query    Enterprise project ID.
  --ids
    optional    string    query    Workspace ID array. IDs are separated by commas (,).
  --is_view
    optional    boolean    query    Whether to query the view. The value can be true or false.
  --name
    optional    string    query    Search by name.
  --normal_project_id
    optional    string    query    General project ID.
  --region_id
    optional    string    query    Region ID.
  --view_bind_id
    optional    string    query    ID of the workspace associated with the view.
  --view_bind_name
    optional    string    query    Name of the workspace associated with the view.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster ListWorkspaces/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ListWorkspaces/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "create_time_end": "value",
    "create_time_start": "value",
    "description": "value",
    "enterprise_project_id": "value",
    "ids": "value",
    "is_view": true,
    "limit": 1,
    "name": "value",
    "normal_project_id": "value",
    "offset": 1,
    "region_id": "value",
    "view_bind_id": "value",
    "view_bind_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster ListWorkspaces/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  workspaces.[N].id
    string    Workspace ID.
  workspaces.[N].create_time
    string    Creation time.
  workspaces.[N].update_time
    string    Update time.
  workspaces.[N].name
    string    Workspace name.
  workspaces.[N].description
    string    Workspace description.
  workspaces.[N].creator_id
    string    Creator ID.
  workspaces.[N].creator_name
    string    Creator name.
  workspaces.[N].modifier_id
    string    Modifier ID.
  workspaces.[N].modifier_name
    string    Modifier name.
  workspaces.[N].project_id
    string    Project ID.
  workspaces.[N].project_name
    string    Project name.
  workspaces.[N].domain_id
    string    Tenant ID.
  workspaces.[N].domain_name
    string    Tenant name.
  workspaces.[N].enterprise_project_id
    string    Enterprise project ID.
  workspaces.[N].enterprise_project_name
    string    Enterprise project name.
  workspaces.[N].is_view
    boolean    Whether the workspace is a workspace view.
  workspaces.[N].region_id
    string    Region ID.
  workspaces.[N].view_bind_id
    string    ID of the workspace associated with the view.
  workspaces.[N].view_bind_name
    string    Name of the workspace associated with the view.
  workspaces.[N].workspace_agency_list.[N].project_id
    string    ID of the project the workspace agency belongs to.
  workspaces.[N].workspace_agency_list.[N].id
    string    Workspace agency ID.
  workspaces.[N].workspace_agency_list.[N].name
    string    Workspace agency name.
  workspaces.[N].workspace_agency_list.[N].region_id
    string    ID of the region the workspace agency belongs to.
  workspaces.[N].workspace_agency_list.[N].workspace_attribution
    string    **THIS_ACCOUNT**: The workspace belongs to the current account; **CROSS_ACCOUNT**: The workspace is accessible across different accounts.
  workspaces.[N].workspace_agency_list.[N].agency_version
    string    Agency version.
  workspaces.[N].workspace_agency_list.[N].domain_id
    string    ID of the delegation account.
  workspaces.[N].workspace_agency_list.[N].domain_name
    string    Name of the delegation account.
  workspaces.[N].workspace_agency_list.[N].iam_agency_id
    string    IAM agency ID.
  workspaces.[N].workspace_agency_list.[N].iam_agency_name
    string    IAM agency name.
  workspaces.[N].workspace_agency_list.[N].resource_spec_code.[N]
    array<string>    Resource specification code.
  workspaces.[N].workspace_agency_list.[N].selected
    boolean    Whether the workspace is selected for an agency view.
  count
    number    Total data volume.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "workspaces": [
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
  ]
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
