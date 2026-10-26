# ListServerGroups

Queries server groups.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `GET /v1/{{project_id}}/app-server-groups`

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
  --enterprise_project_id
    optional    string    query    Enterprise project ID. (If this parameter is left blank or set to **0**, the default enterprise project is used.)
  --is_secondary_server_group
    optional    string    query    Whether the server group is a standby one. If this parameter is not specified, all server groups are queried by default.
    **true**: standby server group
    **false**: primary server group (default value)
  --limit
    optional    integer    query    Number of records to be queried. The value ranges from 1 to 100. The default value is **10**.
  --offset
    optional    integer    query    Query offset. The default value is **0**.
  --server_group_id
    optional    string    query    Unique ID of a server group.
  --server_group_name
    optional    string    query    Server group name.
  --tags
    optional    string    query    Queries server groups whose tag field contains this value.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WorkspaceApp ListServerGroups --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp ListServerGroups --skeleton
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
    "enterprise_project_id": "value",
    "is_secondary_server_group": "value",
    "limit": 1,
    "offset": 1,
    "server_group_id": "value",
    "server_group_name": "value",
    "tags": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WorkspaceApp ListServerGroups --cli-profile=profileName --cli-jsonInput=request.json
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
  "count": 1,
  "items": [
    {
      "app_group_count": 0,
      "app_server_count": 0,
      "app_server_flavor_count": 0,
      "app_type": "COMMON_APP",
      "create_time": "2023-06-06T14:14:36.416Z",
      "description": "",
      "id": "bc05da52-89df-45ba-8146-13fe3ce7c45a",
      "image_id": "6579b42e-f345-4452-ae3a-fa0687564943",
      "image_name": "ApiExplore_Image_01",
      "is_vdi": false,
      "name": "ApiExpirezSr5_1HgOfh56",
      "os_type": "Windows",
      "ou_name": "",
      "product_id": "workspace.appstream.general.xlarge.2",
      "product_info": {
        "architecture": "x86",
        "charge_mode": "0",
        "cloud_service_type": "hws.service.type.vdi",
        "cond_operation_az": "cn-north-7c(abandon),cn-north-7b(abandon),cn-north-7a(normal)",
        "contain_data_disk": false,
        "cpu": "2",
        "descriptions": "s2.large.2 Cloud Application General-Purpose | 2 vCPUs | 4 GB memory",
        "domain_ids": [],
        "flavor_id": "s2.large.2",
        "is_gpu": false,
        "memory": "4096",
        "product_id": "workspace.appstream.general.xlarge.2",
        "resource_type": "hws.resource.type.workspace.appstream",
        "sessions": 1,
        "status": "abandon",
        "system_disk_size": "80",
        "system_disk_type": "SAS",
        "type": "BASE",
        "volume_product_type": "workspace"
      },
      "subnet_id": "a5842cb4-5718-4b0a-8b27-3a3e9c74f977",
      "subnet_name": "subnet-config",
      "system_disk_size": 60,
      "system_disk_type": "SATA",
      "update_time": "2023-06-06T14:14:38.127Z"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
