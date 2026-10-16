# DeleteAopWorkflowVersion

This API is used to delete a workflow version.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/workflows/versions/{{version_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --version_id
    required    string    path    **Definition**
    Workflow version ID.
    **Range**
    N/A
  --workspace_id
    required    string    path    **Definition**
    Workspace ID.
    **Range**
    N/A
```

## Examples

```bash
hcloud SecMaster DeleteAopWorkflowVersion/v1 --cli-profile=profileName --project_id=value --version_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
    Workflow version ID.
    **Constraints**
    N/A
  data.version_id
    string    **Definition**
    Workflow version ID.
    **Constraints**
    N/A
  data.name
    string    **Definition**
    Workflow version name.
    **Constraints**
    N/A
  data.aopworkflow_id
    string    **Definition**
    Workflow ID.
    **Constraints**
    N/A
  data.description
    string    **Definition**
    Workflow version description.
    **Range**
    N/A
  data.project_id
    string    **Definition**
    Tenant project ID.
    **Constraints**
    N/A
  data.owner_id
    string    **Definition**
    Owner ID.
    **Constraints**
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
  data.enabled
    boolean    **Definition**
    Enabled or not.
    **Constraints**
    N/A
    **Range**
    - **true**: enabled
    - **false**: disabled
    
    **Default Value**
    false
  data.status
    string    **Definition**
    Workflow status.
    - **pending_submit**: draft
    - **pending_approval**: pending review
    - **publishing**: being published
    - **publish_failed**: publishing failed
    - **not_activated**: not activated
    - **activated**: activated
    - **rejected**: rejected
    
    **Range**
    - **pending_submit**
    - **pending_approval**
    - **publishing**
    - **publish_failed**
    - **not_activated**
    - **activated**
    - **rejected**
  data.version
    string    **Definition**
    Version of the current workflow.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  data.taskconfig
    string    **Definition**
    Parameters of the workflow topology.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  data.taskflow
    string    **Definition**
    Base64 code of the workflow topology.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  data.taskflow_type
    string    **Definition**
    Workflow type.
    **Constraints**
    N/A
    **Range**
    - JSON
    
    **Default Value**
    N/A
  data.aop_type
    string    **Definition**
    Workflow type.
    - **NORMAL**: general
    - **SURVEY**: investigation
    - **HEMOSTASIS**: prevention
    - **EASE**: mitigation
    
    **Constraints**
    N/A
    **Range**
    - NORMAL
    - SURVEY
    - HEMOSTASIS
    - EASE
    
    **Default Value**
    N/A
  data.input
    string    **Definition**
    Workflow input.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  data.output
    string    **Definition**
    Workflow output.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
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
  data.workspace_id
    string    **Definition**
    Workspace ID.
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
    "create_time": "2025-07-18T14:44:47.000Z+0800",
    "creator_id": "5857617f6b8b4981baef587c08ab8b68",
    "creator_name": "XXX",
    "dataclass_id": "e410ae50-43fa-343e-807a-a2a9edb8018e",
    "dataclass_name": "Alert",
    "description": "Aop workflow description Test",
    "enabled": false,
    "engine_type": "public_engine",
    "id": "c19470f3-5eaf-4572-82e8-2ff094495919",
    "modifier_id": "5857617f6b8b4981baef587c08ab8b68",
    "modifier_name": "XXX",
    "name": "Test_aop",
    "owner_id": "",
    "project_id": "f69081793d9e4ea8a2f479dcef961989",
    "update_time": "2025-07-18T14:55:32.000Z+0800",
    "version": "v1",
    "version_id": "1a7677d4-0638-4cde-a2af-fe1460a883d4",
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
