# DeleteComponentTemplate

This API is used to delete a plugin configuration template during workflow configuration.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/components/template/{{template_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --template_id
    required    string    path    ID of the plugin configuration template.
  --workspace_id
    required    string    path    **Definition**
    Workspace ID.
    **Range**
    N/A
```

## Examples

```bash
hcloud SecMaster DeleteComponentTemplate/v1 --cli-profile=profileName --project_id=value --template_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    **Definition**
    Response code.
    **Constraints**
    N/A
  message
    string    **Definition**
    Error message in the response.
    **Constraints**
    N/A
  success
    boolean    **Definition**
    Whether the response is successful.
    **Constraints**
    N/A
  request_id
    string    **Definition**
    Request ID.
    **Constraints**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "00000000",
  "message": "message",
  "request_id": "xxxxxx",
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
