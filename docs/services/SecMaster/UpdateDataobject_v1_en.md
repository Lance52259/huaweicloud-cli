# UpdateDataobject

This API is used to update a data object.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/{{dataclass_name}}/{{data_object_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --data_object_id
    required    string    path    ID of the associated data object.
  --dataclass_name
    required    string    path    Name of the data class the association subject data object belongs to. The value must be plural and written in lowercase, for example, "alerts" and "incidents".
  --workspace_id
    required    string    path    **Definition**
    Workspace ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --batch_ids.[N]
    optional    array<string>    body    Unique ID.
  --data_object
    optional    object    body    Data objects.
  --trigger_flag
    optional    boolean    body    Trigger flag.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster UpdateDataobject/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster UpdateDataobject/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "batch_ids": [
      {}
    ],
    "data_object": {
      "id": "28f61af50fc9452aa0ed5ea25c3cc3d3",
      "title": "Example title."
    },
    "trigger_flag": false
  },
  "path": {
    "data_object_id": "value",
    "dataclass_name": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster UpdateDataobject/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    Error code.
  message
    string    Error message.
  success
    boolean    Successful or not.
  data.create_time
    string    Recording time, in the ISO 8601 format of "YYYY-MM-DDTHH:mm:ss.ms+Time zone". Time zone refers to where the incident occurred. If this parameter cannot be parsed, the default time zone GMT+8 is used.
  data.data_object
    object    Data object.
  data.dataclass_ref.id
    string    Unique identifier of a data class. The value is in UUID format and can contain a maximum of 36 characters.
  data.dataclass_ref.name
    string    Data class name.
  data.format_version
    integer    Format version.
  data.id
    string    Unique identifier of an incident. The value is in UUID format and can contain a maximum of 36 characters.
  data.project_id
    string    ID of the current project.
  data.update_time
    string    Update time, in the ISO 8601 format of "YYYY-MM-DDTHH:mm:ss.ms+Time zone". Time zone refers to where the incident occurred. If this parameter cannot be parsed, the default time zone GMT+8 is used.
  data.version
    integer    Version.
  data.workspace_id
    string    ID of the current workspace.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "00000000",
  "data": {
    "create_time": "2026-01-09T14:33:41.507Z+0800",
    "data_object": {
      "create_by": "demo_user",
      "create_time": "2026-01-09T14:33:41.507Z+0800",
      "id": "c17d411f-a0c0-4645-a90e-7f133aaee10c",
      "name": "demo_new_name",
      "order_weight": 0,
      "parent_id": "0",
      "project_id": "81fee81ab75a48a7b38e6586868688e7",
      "update_time": "2026-01-09T14:33:41.798Z+0800",
      "workspace_id": "0b254664-3ba5-43d3-bf08-bec2df4b6d3c"
    },
    "dataclass_ref": {
      "id": "11c07979-ed8e-3701-92dc-6377696b844e",
      "name": "Department"
    },
    "format_version": 0,
    "id": "c17d411f-a0c0-4645-a90e-7f133aaee10c",
    "project_id": "",
    "update_time": "2026-01-09T14:33:41.798Z+0800",
    "version": 0,
    "workspace_id": ""
  },
  "message": "message",
  "success": false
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
