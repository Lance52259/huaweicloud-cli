# BatchCreateDataobjectRelations

This API is used to batch associate data objects.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/{{dataclass_type}}/{{related_dataclass_type}}/batch-create`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --dataclass_type
    required    string    path    Data class the association subject data object belongs to. The value must be plural and written in lowercase, for example, "alerts" and "incidents".
  --related_dataclass_type
    required    string    path    Data class the associated data object belongs to. The value must be plural and written in lowercase, for example, "alerts" and "incidents".
  --workspace_id
    required    string    path    **Definition**
    Workspace ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --dataobject_ids.[N]
    optional    array<string>    body    UUID.
  --related_dataobject_ids.[N]
    optional    array<string>    body    ID list of associated data objects.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster BatchCreateDataobjectRelations/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster BatchCreateDataobjectRelations/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "dataobject_ids": [
      {}
    ],
    "related_dataobject_ids": [
      {}
    ]
  },
  "path": {
    "dataclass_type": "value",
    "project_id": "value",
    "related_dataclass_type": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster BatchCreateDataobjectRelations/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    Error code.
  message
    string    Error message.
  request_id
    string    The request ID.
  success
    boolean    Successful or not.
  data.error_ids.[N]
    array<string>    UUID.
  data.success_ids.[N]
    array<string>    UUID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "00000000",
  "data": {
    "error_ids": [
      "909494e3-558e-46b6-a9eb-07a8e18ca622"
    ],
    "success_ids": [
      "909494e3-558e-46b6-a9eb-07a8e18ca621"
    ]
  },
  "message": "message",
  "request_id": "xxx",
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
