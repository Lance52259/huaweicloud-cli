# UpdateAopWorkflowVersion

This API is used to update the workflow version information.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/workflows/versions/{{version_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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
  --aop_type
    optional    string    body    **Definition**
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
  --description
    optional    string    body    **Definition**
    Workflow description.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --input
    optional    string    body    **Definition**
    Workflow input.
    **Constraints**
    N/A
    **Range**
    N/A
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
  --output
    optional    string    body    **Definition**
    Workflow output.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --status
    optional    string    body    **Definition**
    Updating a workflow action
    - **pending_submit**: updating the basic information about the workflow
    - **pending_approval**: submitting the workflow for review
    - **not_activated**: canceling activation
    - **activated**: activating the workflow
    
    **Constraints**
    N/A
    **Range**
    - **pending_submit**
    - **pending_approval**
    - **not_activated**
    - **activated**
    
    **Default Value**
    - **pending_submit**
  --taskconfig
    optional    string    body    **Definition**
    Parameters of the workflow topology.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --taskflow
    optional    string    body    **Definition**
    Base64 code of the workflow topology.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --taskflow_type
    optional    string    body    **Definition**
    Workflow type.
    **Constraints**
    N/A
    **Range**
    - JSON
    
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster UpdateAopWorkflowVersion/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster UpdateAopWorkflowVersion/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "aop_type": "string",
    "description": "string",
    "input": "string",
    "name": "string",
    "output": "string",
    "status": "string",
    "taskconfig": "string",
    "taskflow": "string",
    "taskflow_type": "string"
  },
  "path": {
    "project_id": "value",
    "version_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster UpdateAopWorkflowVersion/v1 --cli-profile=profileName --cli-jsonInput=request.json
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
    "aopworkflow_id": "c19470f3-5eaf-4572-82e8-2ff094495919",
    "create_time": "2025-07-18T14:55:47.000Z+0800",
    "creator_id": "5857617f6b8b4981baef587c08ab8b68",
    "creator_name": "XXX",
    "dataclass_id": "e410ae50-43fa-343e-807a-a2a9edb8018e",
    "dataclass_name": "",
    "description": "Aop workflow description Test001",
    "id": "f0739f7d-bbc4-46ca-ba79-c29158e0ab8c",
    "input": "",
    "modifier_id": "5857617f6b8b4981baef587c08ab8b68",
    "modifier_name": "XXX",
    "name": "Test_aop",
    "output": "",
    "owner_id": "",
    "project_id": "f69081793d9e4ea8a2f479dcef961989",
    "status": "pending_submit",
    "taskconfig": "{\"trigger\":{\"advanced\":{\"retry_times\":0,\"retry_interval\":\"30\",\"log_level\":\"Info\"}},\"node_info\":{},\"usertask_info\":{}}",
    "taskflow": "eyJlbGVtZW50VHlwZSI6Int9Iiwid29ya2Zsb3ciOnsiZWxlbWVudHMiOlt7InR5cGUiOiJlbGVtZW50IiwibmFtZSI6ImJwbW4yOmRlZmluaXRpb25zIiwiYXR0cmlidXRlcyI6eyJ4bWxuczp4c2kiOiJodHRwOi8vd3d3LnczLm9yZy8yMDAxL1hNTFNjaGVtYS1pbnN0YW5jZSIsInhtbG5zOmJwbW4yIjoiaHR0cDovL3d3dy5vbWcub3JnL3NwZWMvQlBNTi8yMDEwMDUyNC9NT0RFTCIsInhtbG5zOmJwbW5kaSI6Imh0dHA6Ly93d3cub21nLm9yZy9zcGVjL0JQTU4vMjAxMDA1MjQvREkiLCJ4bWxuczpkYyI6Imh0dHA6Ly93d3cub21nLm9yZy9zcGVjL0RELzIwMTAwNTI0L0RDIiwieG1sbnM6ZGkiOiJodHRwOi8vd3d3Lm9tZy5vcmcvc3BlYy9ERC8yMDEwMDUyNC9ESSIsInhtbG5zOnNvYXIiOiJodHRwczovL3NvYy5jbG91ZHNyZS5jb20vc29hci92MiIsImlkIjoiZGlhZ3JhbV9Qcm9jZXNzXzE3NTI4MjEwODY3OTgiLCJ0YXJnZXROYW1lc3BhY2UiOiJodHRwOi8vZmxvd2FibGUub3JnL2JwbW4iLCJ4c2k6c2NoZW1hTG9jYXRpb24iOiJodHRwOi8vd3d3Lm9tZy5vcmcvc3BlYy9CUE1OLzIwMTAwNTI0L01PREVMIEJQTU4yMC54c2QifSwiZWxlbWVudHMiOlt7InR5cGUiOiJlbGVtZW50IiwibmFtZSI6ImJwbW4yOnByb2Nlc3MiLCJhdHRyaWJ1dGVzIjp7ImlkIjoiUHJvY2Vzc18xNzUyODIxMDg2Nzk4IiwibmFtZSI6IlNlcnZpY2VfUHJvY2VzczE3NTI4MjEwODY3OTgiLCJpc0V4ZWN1dGFibGUiOiJ0cnVlIn0sImVsZW1lbnRzIjpbeyJ0eXBlIjoiZWxlbWVudCIsIm5hbWUiOiJicG1uMjpzdGFydEV2ZW50IiwiYXR0cmlidXRlcyI6eyJpZCI6IkV2ZW50XzA2anZhbjUifSwiZWxlbWVudHMiOlt7InR5cGUiOiJlbGVtZW50IiwibmFtZSI6ImJwbW4yOm91dGdvaW5nIiwiZWxlbWVudHMiOlt7InR5cGUiOiJ0ZXh0IiwidGV4dCI6IkZsb3dfMTRrbm1nbiJ9XX1dfSx7InR5cGUiOiJlbGVtZW50IiwibmFtZSI6ImJwbW4yOmVuZEV2ZW50IiwiYXR0cmlidXRlcyI6eyJpZCI6IkV2ZW50XzFvZGE3dGcifSwiZWxlbWVudHMiOlt7InR5cGUiOiJlbGVtZW50IiwibmFtZSI6ImJwbW4yOmluY29taW5nIiwiZWxlbWVudHMiOlt7InR5cGUiOiJ0ZXh0IiwidGV4dCI6IkZsb3dfMTRrbm1nbiJ9XX1dfSx7InR5cGUiOiJlbGVtZW50IiwibmFtZSI6ImJwbW4yOnNlcXVlbmNlRmxvdyIsImF0dHJpYnV0ZXMiOnsiaWQiOiJGbG93XzE0a25tZ24iLCJzb3VyY2VSZWYiOiJFdmVudF8wNmp2YW41IiwidGFyZ2V0UmVmIjoiRXZlbnRfMW9kYTd0ZyJ9fV19LHsidHlwZSI6ImVsZW1lbnQiLCJuYW1lIjoiYnBtbmRpOkJQTU5EaWFncmFtIiwiYXR0cmlidXRlcyI6eyJpZCI6IkJQTU5EaWFncmFtXzEifSwiZWxlbWVudHMiOlt7InR5cGUiOiJlbGVtZW50IiwibmFtZSI6ImJwbW5kaTpCUE1OUGxhbmUiLCJhdHRyaWJ1dGVzIjp7ImlkIjoiQlBNTlBsYW5lXzEiLCJicG1uRWxlbWVudCI6IlByb2Nlc3NfMTc1MjgyMTA4Njc5OCJ9LCJlbGVtZW50cyI6W3sidHlwZSI6ImVsZW1lbnQiLCJuYW1lIjoiYnBtbmRpOkJQTU5TaGFwZSIsImF0dHJpYnV0ZXMiOnsiaWQiOiJFdmVudF8wNmp2YW41X2RpIiwiYnBtbkVsZW1lbnQiOiJFdmVudF8wNmp2YW41In0sImVsZW1lbnRzIjpbeyJ0eXBlIjoiZWxlbWVudCIsIm5hbWUiOiJkYzpCb3VuZHMiLCJhdHRyaWJ1dGVzIjp7IngiOiItMzM4IiwieSI6Ii05OCIsIndpZHRoIjoiMzYiLCJoZWlnaHQiOiIzNiJ9fV19LHsidHlwZSI6ImVsZW1lbnQiLCJuYW1lIjoiYnBtbmRpOkJQTU5TaGFwZSIsImF0dHJpYnV0ZXMiOnsiaWQiOiJFdmVudF8xb2RhN3RnX2RpIiwiYnBtbkVsZW1lbnQiOiJFdmVudF8xb2RhN3RnIn0sImVsZW1lbnRzIjpbeyJ0eXBlIjoiZWxlbWVudCIsIm5hbWUiOiJkYzpCb3VuZHMiLCJhdHRyaWJ1dGVzIjp7IngiOiI0MiIsInkiOiItOTgiLCJ3aWR0aCI6IjM2IiwiaGVpZ2h0IjoiMzYifX1dfSx7InR5cGUiOiJlbGVtZW50IiwibmFtZSI6ImJwbW5kaTpCUE1ORWRnZSIsImF0dHJpYnV0ZXMiOnsiaWQiOiJGbG93XzE0a25tZ25fZGkiLCJicG1uRWxlbWVudCI6IkZsb3dfMTRrbm1nbiJ9LCJlbGVtZW50cyI6W3sidHlwZSI6ImVsZW1lbnQiLCJuYW1lIjoiZGk6d2F5cG9pbnQiLCJhdHRyaWJ1dGVzIjp7IngiOiItMzAyIiwieSI6Ii04MCJ9fSx7InR5cGUiOiJlbGVtZW50IiwibmFtZSI6ImRpOndheXBvaW50IiwiYXR0cmlidXRlcyI6eyJ4IjoiNDIiLCJ5IjoiLTgwIn19XX1dfV19XX1dfX0=",
    "taskflow_type": "JSON",
    "update_time": "2025-07-18T14:59:28.704Z+0800",
    "version": "",
    "version_id": "f0739f7d-bbc4-46ca-ba79-c29158e0ab8c",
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
