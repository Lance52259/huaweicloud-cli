# DeleteDataobjectRelation

This API is used to cancel association with a data object.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/{{dataclass_type}}/{{data_object_id}}/{{related_dataclass_type}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --data_object_id
    required    string    path    ID of the associated data object.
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
  --ids.[N]
    optional    array<string>    body    UUID.
```

## Examples

1. Run `hcloud SecMaster DeleteDataobjectRelation/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster DeleteDataobjectRelation/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "ids": [
      {}
    ]
  },
  "path": {
    "data_object_id": "value",
    "dataclass_type": "value",
    "project_id": "value",
    "related_dataclass_type": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SecMaster DeleteDataobjectRelation/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    Error code.
  message
    string    Error message.
  request_id
    string    Request ID.
  success
    boolean    Whether the operation was successful.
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
      "909494e3-558e-46b6-a9eb-07a8e18ca62f"
    ],
    "success_ids": [
      "909494e3-558e-46b6-a9eb-07a8e18ca62f"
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
