# ListConnections

This API is used to query the operation connection list.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/assetcredentials`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    **Definition**
    Workspace ID.
    **Range**
    N/A
  --component_name
    optional    string    query    Plug-in name.
  --create_end_time
    optional    string    query    Creation end time.
  --create_start_time
    optional    string    query    Creation start time.
  --creator_name
    optional    string    query    Creator.
  --description
    optional    string    query    Description.
  --is_defense_type
    optional    boolean    query    Whether the operation connection is used for emergency policies.
  --limit
    optional    integer    query    **Definition**
    Data volume.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --modifier_name
    optional    string    query    User who performed the modification.
  --name
    optional    string    query    Connection name.
  --offset
    optional    integer    query    **Definition**
    Offset.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --update_end_time
    optional    string    query    Modification end time.
  --update_start_time
    optional    string    query    Modification start time.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster ListConnections/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ListConnections/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "component_name": "value",
    "create_end_time": "value",
    "create_start_time": "value",
    "creator_name": "value",
    "description": "value",
    "is_defense_type": true,
    "limit": 1,
    "modifier_name": "value",
    "name": "value",
    "offset": 1,
    "update_end_time": "value",
    "update_start_time": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster ListConnections/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    Error code.
  message
    string    Error message.
  total
    integer    Total data volume.
  asset.[N].id
    string    Operation connection ID.
  asset.[N].project_id
    string    Project ID.
  asset.[N].workspace_id
    string    Workspace ID.
  asset.[N].name
    string    Operation connection name.
  asset.[N].component_id
    string    ID of the plugin to which the operation connection belongs.
  asset.[N].component_name
    string    Name of the plugin ID to which the operation connection belongs.
  asset.[N].component_version_id
    string    Plugin version ID.
  asset.[N].type
    string    Operation connection type.
  asset.[N].status
    string    Operation connection status (**SUCCESS** or **FAILED**)
  asset.[N].config
    string    Configuration string of the operation connection. Configure the field value based on the plugin operation connection schema.
  asset.[N].description
    string    Operation connection description.
  asset.[N].enabled
    boolean    Whether to enable this feature.
  asset.[N].create_time
    string    Creation time.
  asset.[N].creator_id
    string    Creator ID.
  asset.[N].creator_name
    string    Creator name.
  asset.[N].update_time
    string    Update time.
  asset.[N].modifier_id
    string    Updater ID.
  asset.[N].modifier_name
    string    Updater name.
  asset.[N].defense_type
    string    Defense layer for the emergency policy.
  asset.[N].target_project_id
    string    IAM project ID for the emergency policy.
  asset.[N].target_project_name
    string    IAM project name for the emergency policy.
  asset.[N].target_enterprise_id
    string    Enterprise project ID for the emergency policy.
  asset.[N].target_enterprise_name
    string    Enterprise project name for the emergency policy.
  asset.[N].region_id
    string    Region ID for the emergency policy.
  asset.[N].region_name
    string    Region name for the emergency policy.
  asset.[N].can_be_deleted
    boolean    Whether the connection can be deleted. If the connection is used by a workflow, **false** is returned.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "asset": [
    {
      "can_be_deleted": true,
      "component_id": "ad93ecc6-1723-4c2c-9976-9eb0182c2d18",
      "component_name": "KafkaPlugIn",
      "component_version_id": "33fd1b37-1f39-4230-86c6-2d119e9f4fac",
      "config": "{\"password\":\"******\",\"kafkaAddr\":\"aaa\",\"keyStorePassword\":\"******\",\"userName\":\"bbb\"}",
      "create_time": "2022-06-16T10:37:50Z+0800",
      "creator_id": "demo_user",
      "creator_name": "demo_user",
      "defense_type": "CFW",
      "description": "demo_description",
      "enabled": true,
      "id": "38173e29-ba56-404e-84d7-71ca33d0e416",
      "modifier_id": "demo_user,",
      "modifier_name": "demo_user",
      "name": "demo_create",
      "project_id": "4185bbd2-9d18-4362-92cb-46df0b24fe4e",
      "region_id": "demo_region",
      "region_name": "demo_region",
      "status": "success",
      "target_enterprise_id": "0,",
      "target_enterprise_name": "default",
      "target_project_id": "0996e7468d80f2672fa5c01432f1550b",
      "target_project_name": "demo_project",
      "type": "datasource",
      "update_time": "2022-06-16T10:37:50Z+0800",
      "workspace_id": "ce7bed87-a3eb-4ff9-8bd0-b23ab3ef7b19"
    }
  ],
  "code": "00000000",
  "message": "",
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
