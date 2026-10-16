# EnableDataclassType

This API is used to disable or enable a data class type.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/dataclasses/{{dataclass_id}}/types/enable`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --dataclass_id
    required    string    path    Unique ID of a data class.
  --workspace_id
    required    string    path    **Definition**
    Workspace ID.
    **Range**
    N/A
  --enable
    required    boolean    body    Whether to enable. **true**: enable; **false**: disable.
  --ids.[N]
    required    array<string>    body    Type IDs.
```

## Examples

1. Run `hcloud SecMaster EnableDataclassType/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster EnableDataclassType/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "enable": true,
    "ids": [
      {}
    ]
  },
  "path": {
    "dataclass_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SecMaster EnableDataclassType/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    Success response code.
  message
    string    Success message.
  data
    string    Success ID.
  success
    boolean    Response ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "00000000",
  "data": "OK",
  "message": "",
  "success": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
