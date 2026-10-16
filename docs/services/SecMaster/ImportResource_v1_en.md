# ImportResource

This API is used to import resources. You need to fill in the downloaded template based on the data object types and descriptions specified for resources. Mandatory fields cannot be left empty. The backend will verify all fields during import.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/sa/resources/import`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    required    string    header    **Definition**
    Language. Reference value: **zh-cn** or **en-us**.
    **Constraints**
    N/A
    **Range**
    **zh-cn**: Chinese environment
    **en-us**: English environment
    **Default Value**
    N/A
  --workspace_id
    required    string    path    **Definition**
    Workspace ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --provider
    required    string    query    Resource provider.
  --type
    required    string    query    Resource type.
  --uploadFile
    required    file    formData    Resource import file.
```

## Examples

1. Run `hcloud SecMaster ImportResource/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ImportResource/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "formData": {
    "uploadFile": "path/to/file"
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "provider": "value",
    "type": "value"
  }
}
```

```bash
hcloud SecMaster ImportResource/v1 --cli-profile=profileName --cli-jsonInput=request.json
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
  data.batch_ids.[N]
    array<string>    IDs of the imported alerts.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "000000",
  "data": {
    "batch_ids": [
      "batch001",
      "batch002",
      "batch003"
    ]
  },
  "message": ""
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
