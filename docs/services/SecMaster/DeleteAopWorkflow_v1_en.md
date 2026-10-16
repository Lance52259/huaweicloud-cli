# DeleteAopWorkflow

This API is used to delete a workflow.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/workflows/{{workflow_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
```

## Examples

```bash
hcloud SecMaster DeleteAopWorkflow/v1 --cli-profile=profileName --project_id=value --workflow_id=value --workspace_id=value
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
    "create_time": "2025-07-18T11:28:27.000Z+0800",
    "creator_id": "5857617f6b8b4981baef587c08ab8b68",
    "creator_name": "XXX",
    "current_approval_version_id": "",
    "current_rejected_version_id": "",
    "dataclass_id": "e410ae50-43fa-343e-807a-a2a9edb8018e",
    "dataclass_name": "",
    "description": "desc",
    "edit_role": "",
    "enabled": false,
    "engine_type": "public_engine",
    "id": "89262e34-4e5f-4cb2-9308-0b30e3d6e778",
    "labels": "IP",
    "modifier_id": "5857617f6b8b4981baef587c08ab8b68",
    "modifier_name": "XXX",
    "name": "test001",
    "owner_id": "",
    "project_id": "f69081793d9e4ea8a2f479dcef961989",
    "update_time": "2025-07-18T14:49:08.603Z+0800",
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
