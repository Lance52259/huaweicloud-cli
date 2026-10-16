# ListPlaybooks

This API is used to query the playbook list.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/playbooks`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    Workspace ID.
  --limit
    required    integer    query    The maximum number of records can be returned on each page for a pagination query. The value starts from 1.
  --offset
    required    integer    query    Pagination query parameter. This parameter specifies the start position of the query result. The value starts from **0**.
  --dataclass_name
    optional    string    query    Data class name.
  --description
    optional    string    query    Playbook description.
  --enabled
    optional    boolean    query    Whether to enable this feature.
  --name
    optional    string    query    Playbook name.
  --search_txt
    optional    string    query    Search keyword.
```

## Examples

1. Run `hcloud SecMaster ListPlaybooks/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ListPlaybooks/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "dataclass_name": "value",
    "description": "value",
    "enabled": true,
    "limit": 1,
    "name": "value",
    "offset": 1,
    "search_txt": "value"
  }
}
```

```bash
hcloud SecMaster ListPlaybooks/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    Error code.
  message
    string    Response message information.
  total
    integer    Total records.
  size
    integer    Records on each page.
  page
    integer    Current page number.
  data.[N].id
    string    Playbook ID.
  data.[N].name
    string    Playbook name.
  data.[N].description
    string    Description.
  data.[N].create_time
    string    Time the playbook was created.
  data.[N].update_time
    string    Time the playbook was updated.
  data.[N].project_id
    string    Project ID.
  data.[N].version_id
    string    Playbook version ID.
  data.[N].enabled
    boolean    Whether to enable this feature.
  data.[N].workspace_id
    string    Workspace ID.
  data.[N].approve_role
    string    Reviewer role.
  data.[N].user_role
    string    User role.
  data.[N].edit_role
    string    Role of the editor.
  data.[N].owner_id
    string    Owner ID.
  data.[N].version
    string    Version No.
  data.[N].dataclass_name
    string    Data class name.
  data.[N].dataclass_id
    string    Data class ID.
  data.[N].unaudited_version_id
    string    ID of the playbook version to be reviewed.
  data.[N].reject_version_id
    string    ID of the rejected playbook version.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": 0,
  "data": [
    {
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
    }
  ],
  "page": 10,
  "total": 41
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
