# UpdateAopWorkflow

This API is used to update a workflow.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/workflows/{{workflow_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workflow_id
    required    string    path    **Definition**
    Workflow ID.
    **Range**
    N/A
  --workspace_id
    required    string    path    **Definition**
    Workspace ID.
    **Range**
    N/A
  --description
    optional    string    body    **Definition**
    Workflow description.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --enabled
    optional    boolean    body    **Definition**
    Whether to enable or disable a workflow.
    **Constraints**
    N/A
    **Range**
    - **true**: The workflow will be enabled.
    - **false**: The workflow will be disabled.
    
    **Default Value**
    N/A
  --labels
    optional    string    body    **Definition**
    Workflow entity type.
    - **IP**: IP address
    - **ACCOUNT**: account
    - **DOMAIN**: domain name
    
    **Constraints**
    N/A
    **Range**
    - **IP**
    - **ACCOUNT**
    - **DOMAIN**
    
    **Default Value**
    N/A
  --name
    optional    string    body    **Definition**
    Workflow name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --version_id
    optional    string    body    **Definition**
    Workflow version ID.
    **Constraints**
    ID of the activated workflow version in the current workflow. This parameter is mandatory when the workflow is enabled.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster UpdateAopWorkflow/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster UpdateAopWorkflow/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "string",
    "enabled": true,
    "labels": "string",
    "name": "string",
    "version_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f"
  },
  "path": {
    "project_id": "value",
    "workflow_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster UpdateAopWorkflow/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    **Definition**
    Error code.
    **Range**
    N/A
  message
    string    **Definition**
    Error description.
    **Range**
    N/A
  success
    boolean    **Definition**
    Whether the request is successful.
    **Range**
    - **true**: successful
    - **false**: failed
  request_id
    string    **Definition**
    Request ID.
    **Constraints**
    N/A
  data.id
    string    **Definition**
    Workflow ID.
    **Range**
    N/A
  data.name
    string    **Definition**
    Workflow name.
    **Range**
    N/A
  data.description
    string    **Definition**
    Workflow description.
    **Range**
    N/A
  data.project_id
    string    **Definition**
    Tenant ID.
    **Range**
    N/A
  data.owner_id
    string    **Definition**
    Owner ID.
    **Range**
    N/A
  data.creator_id
    string    **Definition**
    Creator ID.
    **Range**
    N/A
  data.creator_name
    string    **Definition**
    Name of the creator.
    **Range**
    N/A
  data.create_time
    string    **Definition**
    Creation time.
    **Range**
    N/A
  data.modifier_id
    string    **Definition**
    ID of the updater.
    **Range**
    N/A
  data.modifier_name
    string    **Definition**
    Name of the updater.
    **Range**
    N/A
  data.update_time
    string    **Definition**
    Update time.
    **Range**
    N/A
  data.edit_role
    string    **Definition**
    Editing a Role
    **Range**
    N/A
  data.use_role
    string    **Definition**
    User role.
    **Range**
    N/A
  data.approve_role
    string    **Definition**
    Review role.
    **Range**
    N/A
  data.enabled
    boolean    **Definition**
    Whether it is enabled.
    **Range**
    - **true**: enabled
    - **false**: disabled
  data.workspace_id
    string    **Definition**
    Workspace ID.
    **Range**
    N/A
  data.version_id
    string    **Definition**
    ID of the activated workflow version.
    **Range**
    N/A
  data.current_approval_version_id
    string    **Definition**
    ID of the version to be reviewed.
    **Range**
    N/A
  data.current_rejected_version_id
    string    **Definition**
    ID of the rejected version.
    **Range**
    N/A
  data.aop_type
    string    **Definition**
    Workflow type.
    - **NORMAL**: general
    - **SURVEY**: investigation
    - **HEMOSTASIS**: prevention
    - **EASE**: mitigation
    
    **Range**
    - NORMAL
    - SURVEY
    - HEMOSTASIS
    - EASE
  data.engine_type
    string    **Definition**
    Engine type.
    - **public_engine**: shared version
    
    **Range**
    - **public_engine**
  data.dataclass_id
    string    **Definition**
    Data class ID.
    **Range**
    N/A
  data.dataclass_name
    string    **Definition**
    Data class name.
    **Range**
    N/A
  data.labels
    string    **Definition**
    Workflow entity type.
    - **IP**: IP address
    - **ACCOUNT**: account
    - **DOMAIN**: domain name
    
    **Range**
    - **IP**
    - **ACCOUNT**
    - **DOMAIN**
  data.version
    string    **Definition**
    Version of the activated workflow.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "00000000",
  "data": {
    "aop_type": "NORMAL",
    "approve_role": "",
    "create_time": "2025-07-18T14:44:47.000Z+0800",
    "creator_id": "5857617f6b8b4981baef587c08ab8b68",
    "creator_name": "XXX",
    "current_approval_version_id": "",
    "current_rejected_version_id": "",
    "dataclass_id": "e410ae50-43fa-343e-807a-a2a9edb8018e",
    "dataclass_name": "",
    "description": "Aop workflow description Test",
    "edit_role": "",
    "enabled": false,
    "engine_type": "public_engine",
    "id": "c19470f3-5eaf-4572-82e8-2ff094495919",
    "labels": "IP",
    "modifier_id": "5857617f6b8b4981baef587c08ab8b68",
    "modifier_name": "XXX",
    "name": "Test_aop",
    "owner_id": "",
    "project_id": "f69081793d9e4ea8a2f479dcef961989",
    "update_time": "2025-07-18T14:47:16.939Z+0800",
    "use_role": "",
    "version": "",
    "version_id": "",
    "workspace_id": "f44065f5-557b-4376-ae02-8c65ef1960f4"
  },
  "message": "",
  "request_id": "",
  "success": true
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
