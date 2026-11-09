# UpdateConnection

This API is used to update an operation connection.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/assetcredentials/{{asset_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --asset_id
    required    string    path    Operation connection ID.
  --workspace_id
    required    string    path    **Definition**
    Workspace ID.
    **Range**
    N/A
  --component_id
    required    string    body    ID of the plugin to which the operation connection belongs.
  --component_version_id
    required    string    body    ID of the plugin version to which the operation connection belongs.
  --config
    required    string    body    Configuration string of the operation connection. Configure the field value based on the plugin operation connection schema.
  --name
    required    string    body    Operation connection name.
  --description
    optional    string    body    Description of the operation connection.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster UpdateConnection/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster UpdateConnection/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "component_id": "ad93ecc6-1723-4c2c-9976-9eb0182c2d18",
    "component_version_id": "33fd1b37-1f39-4230-86c6-2d119e9f4fac",
    "config": "{\"password\":\"******\",\"kafkaAddr\":\"aaa\",\"keyStorePassword\":\"******\",\"userName\":\"bbb\"}",
    "description": "demo_description",
    "name": "demo_create"
  },
  "path": {
    "asset_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster UpdateConnection/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    Error code.
  message
    string    Error message.
  asset.id
    string    Operation connection ID.
  asset.project_id
    string    Project ID.
  asset.workspace_id
    string    Workspace ID.
  asset.name
    string    Operation connection name.
  asset.component_id
    string    ID of the plugin to which the operation connection belongs.
  asset.component_name
    string    Name of the plugin ID to which the operation connection belongs.
  asset.component_version_id
    string    Plugin version ID.
  asset.type
    string    Operation connection type.
  asset.status
    string    Operation connection status (**SUCCESS** or **FAILED**)
  asset.config
    string    Configuration string of the operation connection. Configure the field value based on the plugin operation connection schema.
  asset.description
    string    Operation connection description.
  asset.enabled
    boolean    Whether to enable this feature.
  asset.create_time
    string    Creation time.
  asset.creator_id
    string    Creator ID.
  asset.creator_name
    string    Creator name.
  asset.update_time
    string    Update time.
  asset.modifier_id
    string    Updater ID.
  asset.modifier_name
    string    Updater name.
  asset.defense_type
    string    Defense layer for the emergency policy.
  asset.target_project_id
    string    IAM project ID for the emergency policy.
  asset.target_project_name
    string    IAM project name for the emergency policy.
  asset.target_enterprise_id
    string    Enterprise project ID for the emergency policy.
  asset.target_enterprise_name
    string    Enterprise project name for the emergency policy.
  asset.region_id
    string    Region ID for the emergency policy.
  asset.region_name
    string    Region name for the emergency policy.
  asset.can_be_deleted
    boolean    Whether the connection can be deleted. If the connection is used by a workflow, **false** is returned.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "asset": {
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
  },
  "code": "00000000",
  "message": ""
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
