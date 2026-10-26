# ListTenantServerGroups

Queries basic information about a tenant server group (used to bind server groups when creating an application group).

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `GET /v1/{{project_id}}/app-server-groups/actions/list`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_type
    optional    string    query    Application group type:
    **SESSION_DESKTOP_APP**: session desktop application
    **COMMON_APP**: common application
  --is_secondary_server_group
    optional    string    query    Whether the server group is a standby one. If this parameter is not specified, all server groups are queried by default.
    **true**: standby server group
    **false**: primary server group (default value)
  --limit
    optional    integer    query    Number of records to be queried. The value ranges from 1 to 100. The default value is **10**.
  --offset
    optional    integer    query    Query offset. The default value is **0**.
  --sever_group_name
    optional    string    query    Server group name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WorkspaceApp ListTenantServerGroups --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp ListTenantServerGroups --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_type": "value",
    "is_secondary_server_group": "value",
    "limit": 1,
    "offset": 1,
    "sever_group_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WorkspaceApp ListTenantServerGroups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total
  items.[N]
    array<string>    Querying Group Information in Pagination Mode.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 0,
  "items": [
    {
      "app_group_count": "1",
      "app_type": "SESSION_DESKTOP_APP",
      "create_time": "2022-03-07T10:40:43.858Z",
      "description": "Software Development Application Server Team of XXX Company",
      "enterprise_project_id": "0",
      "extra_session_size": 1,
      "extra_session_type": "CPU",
      "id": "1",
      "image_id": "a6ea73e0-9f4b-11ec-b909-0242ac120002",
      "is_vdi": false,
      "name": "Server group for process development application",
      "os_type": "windows",
      "primary_server_group_ids": [
        "string"
      ],
      "product_id": "workspace.x86.general.xlarge2",
      "secondary_server_group_ids": [
        "string"
      ],
      "server_group_status": false,
      "site_id": "ae985216-83fa-46b6-ab03-a36dcb3dd05a",
      "site_type": "CENTER",
      "storage_mount_policy": "ANY",
      "subnet_id": "0ddf778f-c0fe-4717-9251-001caee7c95e",
      "system_disk_size": 10,
      "system_disk_type": "SSD",
      "update_time": "2022-03-07T10:40:43.858Z"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
